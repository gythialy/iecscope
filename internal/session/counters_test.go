// Package session_test: F4.7 counter interrogation against an in-process
// outstation. The harness is the one issue #4 established — a real g60870
// outstation on an ephemeral loopback port, the app's own session on the other
// end, and assertions on the wire. The three helpers at the top are shared with
// params_test.go and builder_test.go.
package session_test

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// startStation brings an outstation with an explicit point table up on an
// ephemeral loopback port. loopback_test.go's startOutstation answers with the
// four monitor kinds of the point table; the counter and parameter tests need their
// own table, and a second listener keeps the two tests independent.
func startStation(t *testing.T, ctx context.Context, points []station.Point) *outstation {
	t.Helper()
	o := &outstation{ready: make(chan error, 1)}
	serveCtx, cancel := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort(loopbackHost, "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  fields(),
		Logger:  quiet(),
	}, func(c *apci.Conn) {
		o.wg.Add(1)
		defer o.wg.Done()
		o.serve(serveCtx, c, points)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on %s port 0: %v", loopbackHost, err)
	}
	o.addr = ln.Addr().String()
	t.Cleanup(func() {
		cancel()
		_ = ln.Close()
		o.wg.Wait()
	})
	return o
}

// dial connects a harness to addr exactly as main.go connects, and disconnects it
// when the test ends.
func dial(t *testing.T, ctx context.Context, h *harness, addr string) {
	t.Helper()
	params := session.DefaultParams()
	params.Addr = addr
	params.CA = testCA
	params.Profile = profile.IEC104
	h.sess.SetParams(params)
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect to %s: %v\n%s", addr, err, h.report())
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.WithoutCancel(ctx)) })
}

// txRows counts the frames the app sent, so a refused send can be told apart from
// a send that happened.
func txRows(h *harness) int {
	n := 0
	for _, r := range h.rows.Snapshot() {
		if r.Dir == ledger.Tx {
			n++
		}
	}
	return n
}

// spaced writes the bytes the way the builder's input field shows them.
func spaced(b []byte) string {
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(parts, " ")
}

// counterPoints is the point table of the counter test: two counters in two
// groups, one of them holding a frozen reading with a sequence number, plus one
// single point to prove a non-counter is not folded.
func counterPoints() []station.Point {
	return []station.Point{
		{
			IOA: 501, Kind: station.KindCounter, Group: 1,
			Value: &iec.Counter{IOA: 501, Count: 4321, Seq: 5, Adjusted: true},
		},
		{
			IOA: 502, Kind: station.KindCounter, Group: 2,
			Value: &iec.Counter{IOA: 502, Count: 77},
		},
		{
			IOA: 100, Kind: station.KindSingle, Group: 1,
			Value: &iec.SinglePoint{IOA: 100},
		},
	}
}

// TestCounterQCC pins the qualifier arithmetic: the group lives in the low five
// bits and the treatment in the top two, which is what keeps a freeze request
// from being silently dropped.
func TestCounterQCC(t *testing.T) {
	cases := []struct {
		group         int
		freeze, reset bool
		want          uint8
		wantText      string
		wantFrozen    bool
		wantReset     bool
	}{
		{1, false, false, 0x01, "组 1", false, false},
		{5, false, false, 0x05, "总请求", false, false},
		{2, true, false, 0x42, "组 2 · 冻结", true, false},
		{3, true, true, 0x83, "组 3 · 冻结并复位", true, true},
		{4, false, true, 0xc4, "组 4 · 复位", false, true},
	}
	for _, c := range cases {
		q, err := session.NewCounterQCC(c.group, c.freeze, c.reset)
		if err != nil {
			t.Fatalf("group %d freeze %v reset %v: %v", c.group, c.freeze, c.reset, err)
		}
		if uint8(q) != c.want {
			t.Errorf("group %d freeze %v reset %v = 0x%02x, want 0x%02x",
				c.group, c.freeze, c.reset, uint8(q), c.want)
		}
		if got := q.String(); got != c.wantText {
			t.Errorf("0x%02x names itself %q, want %q", uint8(q), got, c.wantText)
		}
		if q.Freeze() != c.wantFrozen || q.Reset() != c.wantReset {
			t.Errorf("0x%02x: freeze %v reset %v, want %v %v",
				uint8(q), q.Freeze(), q.Reset(), c.wantFrozen, c.wantReset)
		}
		if !q.Valid() {
			t.Errorf("0x%02x should be a valid qualifier", uint8(q))
		}
	}

	for _, group := range []int{0, 6, 31} {
		if _, err := session.NewCounterQCC(group, false, false); err == nil {
			t.Errorf("group %d was accepted, want a refusal", group)
		}
	}
	// Bit 6 is reserved: a qualifier that sets it is refused before it is sent.
	reserved := session.CounterQCC(0x25)
	if reserved.Valid() {
		t.Error("QCC 0x25 sets the reserved bit and must not be valid")
	}
}

// TestLoopbackCounters is the acceptance for F4.7: a counter interrogation with a
// request qualifier, the answer folded per address, and a frozen counter read back
// with the value it was frozen at.
func TestLoopbackCounters(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	remote := startStation(t, ctx, counterPoints())
	h := newHarness()
	dial(t, ctx, h, remote.addr)
	remote.wait(t)

	// A qualifier the standard reserves never reaches the wire at all. This runs
	// before any other request: an answer still in flight would otherwise land
	// between the two counts.
	frames := txRows(h)
	if err := h.sess.CounterInterrogateCommand(ctx, 0x25); err == nil ||
		!strings.Contains(err.Error(), "限定词") {
		t.Fatalf("reserved qualifier = %v, want a refusal naming the qualifier", err)
	}
	if got := txRows(h); got != frames {
		t.Fatalf("a reserved qualifier sent %d frames", got-frames)
	}

	// A group 1 request: the outstation answers with its counter points, one frame
	// each, closed by the activation termination.
	if err := h.sess.CounterInterrogateCommand(ctx, uint8(mustQCC(t, 1, false, false))); err != nil {
		t.Fatalf("counter interrogation: %v\n%s", err, h.report())
	}

	// Group 1 holds 501 only; 502 sits in group 2 and must not answer this
	// request. The general request below picks up both.
	want := map[uint32]int32{501: 4321}
	counters := h.sess.Counters()
	if len(counters) != len(want) {
		t.Fatalf("folded %d counters, want %d: %+v", len(counters), len(want), counters)
	}
	for _, c := range counters {
		if c.Count != want[c.IOA] {
			t.Errorf("counter %d = %d, want %d", c.IOA, c.Count, want[c.IOA])
		}
		if c.Type != iec.MITNA1 {
			t.Errorf("counter %d arrived as %s, want %s", c.IOA, c.Type, iec.MITNA1)
		}
		if c.COT.Reason != iec.COTRequestCounter {
			t.Errorf("counter %d carries cause %s, want the requested-counter cause", c.IOA, c.COT)
		}
		if c.Frozen {
			t.Errorf("counter %d is marked frozen but arrived as an untagged type", c.IOA)
		}
	}
	frozen, ok := h.sess.Counter(501)
	if !ok {
		t.Fatal("counter 501 is missing from the fold")
	}
	if frozen.Seq != 5 || !frozen.Adjusted {
		t.Errorf("counter 501 folded as %+v, want the sequence and adjusted bits of the frame", frozen)
	}
	if _, ok := h.sess.Counter(100); ok {
		t.Error("the single point at 100 was folded as a counter")
	}
	// One result line per counter plus the closing line naming the qualifier: the
	// acceptance asks for a summary per address. Only the successful lines are
	// counted — the reserved-qualifier refusal above is also a counter line.
	if got := countSucceeded(h.sess.Results(), "计数"); got != len(want)+1 {
		t.Fatalf("recorded %d counter result lines, want %d:\n%v", got, len(want)+1, h.sess.Results())
	}

	// The frozen counter reads back its frozen value: a C_RD_NA_1 on the same
	// address returns the same count, and the frame carries the frozen bits.
	read, err := h.sess.ReadCommand(ctx, 501)
	if err != nil {
		t.Fatalf("read counter 501: %v\n%s", err, h.report())
	}
	if read != "4321" {
		t.Fatalf("read counter 501 = %q, want the frozen value 4321", read)
	}
	var last *iec.Counter
	for _, f := range h.snapshot(t) {
		if f.row.Dir != ledger.Rx || f.asdu == nil || !isCounter(f.asdu.Type) {
			continue
		}
		for _, o := range f.asdu.Objects {
			if c, ok := o.(*iec.Counter); ok && c.IOA == 501 {
				last = c
			}
		}
	}
	if last == nil {
		t.Fatalf("no counter frame for IOA 501 reached the ledger\n%s", h.report())
	}
	if last.Count != 4321 || last.Seq != 5 || !last.Adjusted {
		t.Fatalf("read-back counter = %+v, want 4321 with sequence 5 and the adjusted bit", last)
	}

	// The general request selects every counter, which also proves the group
	// filter above was not a coincidence.
	if err := h.sess.CounterInterrogateCommand(ctx, uint8(mustQCC(t, 5, false, false))); err != nil {
		t.Fatalf("general counter interrogation: %v\n%s", err, h.report())
	}
	if got := len(h.sess.Counters()); got != 2 {
		t.Fatalf("general request folded %d counters, want 2", got)
	}

	// A freeze is a request the station answers: one confirmation, no readings,
	// and the snapshot is what a read of the same address returns afterwards.
	if err := h.sess.CounterInterrogateCommand(ctx, uint8(mustQCC(t, 1, true, false))); err != nil {
		t.Fatalf("freeze: %v\n%s", err, h.report())
	}
	if got := lastResult(h.sess.Results(), "计数"); got.Out != session.Succeeded {
		t.Fatalf("freeze recorded as %+v, want success", got)
	}

	// A reset zeroes the running counter and drops the snapshot, so the read
	// that follows returns zero rather than the value the freeze captured.
	if err := h.sess.CounterInterrogateCommand(ctx, uint8(mustQCC(t, 1, false, true))); err != nil {
		t.Fatalf("reset: %v\n%s", err, h.report())
	}
	afterReset, err := h.sess.ReadCommand(ctx, 501)
	if err != nil {
		t.Fatalf("read counter 501 after reset: %v\n%s", err, h.report())
	}
	if afterReset != "0" {
		t.Fatalf("counter 501 after reset = %q, want 0", afterReset)
	}
}

func mustQCC(t *testing.T, group int, freeze, reset bool) session.CounterQCC {
	t.Helper()
	q, err := session.NewCounterQCC(group, freeze, reset)
	if err != nil {
		t.Fatalf("NewCounterQCC(%d, %v, %v): %v", group, freeze, reset, err)
	}
	return q
}

func isCounter(t iec.TypeID) bool {
	return t == iec.MITNA1 || t == iec.MITTA1 || t == iec.MITTBB1
}

// countSucceeded counts the result lines of one kind that reached the station.
func countSucceeded(rows []session.Result, kind string) int {
	n := 0
	for _, r := range rows {
		if r.Kind == kind && r.Out == session.Succeeded {
			n++
		}
	}
	return n
}

// countResults counts the result lines of one command kind.
func countResults(rows []session.Result, kind string) int {
	n := 0
	for _, r := range rows {
		if r.Kind == kind {
			n++
		}
	}
	return n
}

// lastResult returns the newest result line of one command kind.
func lastResult(rows []session.Result, kind string) session.Result {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Kind == kind {
			return rows[i]
		}
	}
	return session.Result{}
}
