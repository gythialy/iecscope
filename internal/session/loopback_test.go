// Package session_test holds the in-process loopback harness of issue #4: a real
// g60870 outstation inside the test process, on an ephemeral loopback port,
// driven by the app's own session. Everything is asserted on the wire — the
// ledger rows the app produced and the counters of the far end — so the test
// needs no window, no display and no mygo import.
package session_test

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

const (
	// loopbackHost is the only interface the harness binds: a loopback test that
	// listens on every interface is a test that accepts traffic from the network.
	loopbackHost = "127.0.0.1"
	// testCA is the common address both ends answer.
	testCA uint16 = 1
	// settleTimeout bounds every wait in this file. A loopback session answers in
	// microseconds, so the bound only exists to turn a stuck condition into a
	// diagnosis with the ledger dump attached.
	settleTimeout = 10 * time.Second
	// settlePoll re-checks a condition that no frame event announces, such as the
	// far end finishing a frame the recorder already handed to the ledger. It is a
	// poll grain inside a deadline-bounded loop, never a wait of its own.
	settlePoll = 2 * time.Millisecond
	// ioaSwitch is the single point the command drives.
	ioaSwitch uint32 = 100
	// wellKnownPort is the IEC 60870-5-104 default. The harness asks the kernel
	// for port 0 and reads the answer back, so this port must never appear.
	wellKnownPort = "2404"
)

// fields is the ASDU header width both ends speak. main.go builds the session
// from profile.IEC104, so the harness uses the same profile instead of inventing
// a private one.
func fields() iec.FieldLengths { return profile.IEC104.Fields() }

// quiet discards protocol chatter. The test asserts on the wire, and the default
// logger would otherwise write into the test output from another goroutine.
func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

// pointSpec is one configured point plus the wire shape it must come back as.
type pointSpec struct {
	IOA   uint32
	Kind  station.ValueKind
	Value iec.Object
	Group int
	Type  iec.TypeID
}

// pointTable is the small point table the outstation answers with: one point of
// each monitor kind, at addresses that are not consecutive so the station puts
// every point in its own frame and the ledger keeps one row per point, in answer
// order. The switch starts open, which is what lets the command below prove the
// point really moved.
func pointTable() []pointSpec {
	return []pointSpec{
		{IOA: ioaSwitch, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaSwitch}, Group: 1, Type: iec.MSPNA1},
		{IOA: 200, Kind: station.KindDouble, Value: &iec.DoublePoint{IOA: 200, Val: 2}, Group: 1, Type: iec.MDPNA1},
		{IOA: 300, Kind: station.KindFloat, Value: &iec.Float{IOA: 300, Val: 21.5}, Group: 9, Type: iec.MMENC1},
		{IOA: 400, Kind: station.KindScaled, Value: &iec.Scaled{IOA: 400, Val: -7}, Group: 9, Type: iec.MMENB1},
	}
}

// outstation is an in-process controlled station. It binds 127.0.0.1:0 and the
// address it reports is the one the kernel picked, so parallel CI jobs and local
// runs cannot collide and nothing assumes the well-known port.
type outstation struct {
	addr string

	// ready carries the result of configuring the accepted session, once.
	ready chan error

	mu   sync.Mutex
	st   *sdk.Outstation
	conn *apci.Conn

	wg sync.WaitGroup
}

// startOutstation brings an outstation up on an ephemeral loopback port. The
// listener address is read back before anything dials it, which is the whole
// point of binding port 0.
func startOutstation(t *testing.T, ctx context.Context) *outstation {
	t.Helper()
	o := &outstation{ready: make(chan error, 1)}

	specs := pointTable()
	points := make([]station.Point, 0, len(specs))
	for _, s := range specs {
		points = append(points, station.Point{IOA: s.IOA, Kind: s.Kind, Value: s.Value, Group: s.Group})
	}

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

// serve wires one accepted session to an outstation and reports the result once.
// It runs on a listener goroutine, so it reports through ready instead of
// failing the test from here.
func (o *outstation) serve(ctx context.Context, c *apci.Conn, points []station.Point) {
	st, err := sdk.NewOutstation(c, sdk.OutstationOptions{
		CA:      testCA,
		Profile: profile.IEC104,
		Fields:  fields(),
		Logger:  quiet(),
		Points:  points,
		// One execute is one command: the test asks for exactly one change
		// event, not for a select and then an execute.
		Command: station.CommandOptions{Mode: station.DirectExecute},
	})
	if err != nil {
		_ = c.Close()
		o.report(fmt.Errorf("outstation: %w", err))
		return
	}

	o.mu.Lock()
	o.st, o.conn = st, c
	o.mu.Unlock()

	if err := st.Start(ctx); err != nil {
		_ = c.Close()
		o.report(fmt.Errorf("outstation start: %w", err))
		return
	}
	o.report(nil)

	<-ctx.Done()
	_ = st.Close()
}

// report hands the outcome of one accepted session to the test. It never blocks:
// the test asks for exactly one session, and a second one must not wedge the
// listener's goroutine.
func (o *outstation) report(err error) {
	select {
	case o.ready <- err:
	default:
	}
}

// wait blocks until the accepted session finished configuring its outstation.
func (o *outstation) wait(t *testing.T) {
	t.Helper()
	select {
	case err := <-o.ready:
		if err != nil {
			t.Fatalf("serving %s: %v", o.addr, err)
		}
	case <-time.After(settleTimeout):
		t.Fatalf("no session was served on %s within %s", o.addr, settleTimeout)
	}
}

// station returns the served controlled station.
func (o *outstation) station(t *testing.T) *sdk.Outstation {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.st == nil {
		t.Fatalf("the outstation on %s serves no session", o.addr)
	}
	return o.st
}

// point reads one entry of the outstation point table.
func (o *outstation) point(t *testing.T, ioa uint32) (station.Point, bool) {
	t.Helper()
	return o.station(t).Store().Get(ioa)
}

// counters reads the far end of the link: frames its link read and wrote, and
// ASDUs its station decoded and sent.
func (o *outstation) counters(t *testing.T) (read, written, decoded, encoded int) {
	t.Helper()
	o.mu.Lock()
	conn := o.conn
	o.mu.Unlock()
	if conn == nil {
		t.Fatalf("the outstation on %s has no link", o.addr)
	}
	st := o.station(t).Stats()
	s := conn.Stats()
	return int(s.RecvFrames.Load()), int(s.SentFrames.Load()), int(st.Recv), int(st.Sent)
}

// harness is the app under test: one ledger, one session, and the wakeup the
// session's frame hook pokes whenever a row lands.
type harness struct {
	sess *session.Session
	rows *ledger.Buffer
	wake chan struct{}
}

// newHarness returns an idle session writing into a ledger, exactly as main.go
// wires them.
func newHarness() *harness {
	h := &harness{rows: ledger.New(ledger.DefaultCapacity), wake: make(chan struct{}, 1)}
	h.sess = session.New(h.rows)
	// The hook runs on the recorder goroutine for every row, so it must not
	// block: a dropped wakeup costs one poll interval, nothing else.
	h.sess.OnFrame(h.poke)
	return h
}

// poke signals a new ledger row without ever blocking the recorder.
func (h *harness) poke() {
	select {
	case h.wake <- struct{}{}:
	default:
	}
}

// waitFor blocks until cond reports true. It is woken by new ledger rows and
// re-checked on a short poll, because a condition can become true without a row
// arriving: the recorder hands a row to the ledger before the far end has
// finished parsing the frame it describes. Both paths are deadline bounded, so a
// stuck condition fails with the ledger dump instead of hanging the suite.
func (h *harness) waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.NewTimer(settleTimeout)
	defer deadline.Stop()
	poll := time.NewTicker(settlePoll)
	defer poll.Stop()
	for !cond() {
		select {
		case <-h.wake:
		case <-poll.C:
		case <-deadline.C:
			t.Fatalf("timed out after %s waiting for %s\n%s", settleTimeout, what, h.report())
		case <-t.Context().Done():
			t.Fatalf("test context ended while waiting for %s\n%s", what, h.report())
		}
	}
}

// drain waits until the frame tap has stopped appending. A command returns once
// its confirmation is in, while the recorder may still be handing the last frame
// to the ledger; a count taken in that window is one row short, and the row then
// lands during the next call and looks like a frame that call sent.
func (h *harness) drain() {
	last, stable := -1, 0
	deadline := time.Now().Add(settleTimeout)
	for time.Now().Before(deadline) {
		n := len(h.rows.Snapshot())
		if n == last {
			stable++
			if stable >= 5 { // ~10ms without a new row
				return
			}
		} else {
			last, stable = n, 0
		}
		time.Sleep(settlePoll)
	}
}

// report renders what the ledger holds, so a timeout explains itself.
func (h *harness) report() string {
	rows := h.rows.Snapshot()
	tx, rx := 0, 0
	for _, r := range rows {
		switch r.Dir {
		case ledger.Tx:
			tx++
		case ledger.Rx:
			rx++
		}
	}
	return fmt.Sprintf("ledger: %d rows (%d TX, %d RX), %d dropped",
		len(rows), tx, rx, h.rows.Dropped())
}

// frame is one ledger row read back as the frame the app recorded. asdu is nil
// for the acknowledgement and supervisory frames, which carry none.
type frame struct {
	row    ledger.Row
	format apci.Format
	asdu   *iec.ASDU
}

// snapshot copies the ledger and reads every row back with the framing and the
// decoding g60870 already owns. A row it cannot read back is a defect in the
// ledger, not a transient state, so it fails the test.
func (h *harness) snapshot(t *testing.T) []frame {
	t.Helper()
	rows := h.rows.Snapshot()
	out := make([]frame, 0, len(rows))
	for i, r := range rows {
		if r.Length != len(r.Raw) {
			t.Fatalf("row %d: length column %d, raw %d bytes", i, r.Length, len(r.Raw))
		}
		f, n, err := apci.Parse(r.Raw)
		if err != nil {
			t.Fatalf("row %d: the ledger holds bytes that are not a frame: %v", i, err)
		}
		if n != len(r.Raw) {
			t.Fatalf("row %d: the frame ends at byte %d of %d", i, n, len(r.Raw))
		}
		got := frame{row: r, format: f.Format}
		if f.Format == apci.FormatI {
			a, err := iec.Decode(f.ASDU, fields())
			if err != nil {
				t.Fatalf("row %d: an %s frame does not decode: %v", i, f.Format, err)
			}
			got.asdu = a
		}
		out = append(out, got)
	}
	return out
}

// interrogationAnswers splits the ledger into station interrogation answers: the
// data frames of one answer, in the order they landed, closed by its activation
// termination. A partial answer is never returned, so a caller can poll for a
// complete one instead of racing the recorder goroutine.
func interrogationAnswers(frames []frame) [][]frame {
	var answers [][]frame
	var current []frame
	for _, f := range frames {
		if f.row.Dir != ledger.Rx || f.asdu == nil {
			continue
		}
		switch {
		case f.asdu.Type == iec.CICNA1 && f.asdu.Cause.Reason == iec.COTActivationTerminated:
			if len(current) > 0 {
				answers = append(answers, current)
				current = nil
			}
		case f.asdu.Cause.Reason == iec.COT(station.QOIStation):
			current = append(current, f)
		}
	}
	return answers
}

// spontaneousChanges returns the change frames the outstation emitted, in the
// order they reached the app.
func spontaneousChanges(frames []frame) []frame {
	var out []frame
	for _, f := range frames {
		if f.row.Dir == ledger.Rx && f.asdu != nil && f.asdu.Cause.Reason == iec.COTSpontaneous {
			out = append(out, f)
		}
	}
	return out
}

// countFormat counts the frames of one APCI format in one direction.
func countFormat(frames []frame, dir ledger.Dir, format apci.Format) int {
	n := 0
	for _, f := range frames {
		if f.row.Dir == dir && f.format == format {
			n++
		}
	}
	return n
}

// counts is one observation of the session from both ends. The ledger holds one
// row per frame the app recorded; the outstation counts what its link read and
// wrote, and what its station decoded and sent. A complete session makes every
// pair agree.
type counts struct {
	tx, rx           int // ledger rows, the frames the app sent and received
	txASDU, rxASDU   int // rows that carried an information frame
	read, written    int // frames the outstation's link read and wrote
	decoded, encoded int // ASDUs the outstation decoded and sent
}

// total is the row count of the ledger and the frame count of the far end: the
// number this acceptance asks to match.
func (c counts) total() (rows, frames int) { return c.tx + c.rx, c.read + c.written }

// agree reports whether both ends saw the same session.
func (c counts) agree() bool {
	return c.tx == c.read && c.rx == c.written && c.txASDU == c.decoded && c.rxASDU == c.encoded
}

// String renders both ends, so a mismatch names every number involved.
func (c counts) String() string {
	return fmt.Sprintf("ledger %d TX / %d RX (%d and %d carrying an ASDU), "+
		"outstation link read %d / wrote %d, station decoded %d / sent %d",
		c.tx, c.rx, c.txASDU, c.rxASDU, c.read, c.written, c.decoded, c.encoded)
}

// countsOf observes the ledger and the far end in one go.
func countsOf(t *testing.T, h *harness, o *outstation) counts {
	t.Helper()
	var c counts
	for _, f := range h.snapshot(t) {
		switch f.row.Dir {
		case ledger.Tx:
			c.tx++
			if f.asdu != nil {
				c.txASDU++
			}
		case ledger.Rx:
			c.rx++
			if f.asdu != nil {
				c.rxASDU++
			}
		default:
			t.Fatalf("ledger row carries direction %s", f.row.Dir)
		}
	}
	c.read, c.written, c.decoded, c.encoded = o.counters(t)
	return c
}

// TestLoopbackInProcessOutstation is the acceptance source for the session row of
// the feature breakdown: one outstation inside this process, the app's own
// session on the other end, and the ledger as the only witness. Nothing here
// sleeps to see whether a frame arrived — every wait is a channel wakeup or a
// deadline-bounded poll for a named condition.
func TestLoopbackInProcessOutstation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	remote := startOutstation(t, ctx)
	h := newHarness()

	// The app connects exactly as main.go does, to the address the kernel handed
	// the outstation rather than to a default.
	params := session.DefaultParams()
	params.Addr = remote.addr
	params.CA = testCA
	params.Profile = profile.IEC104
	h.sess.SetParams(params)
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect to %s: %v\n%s", remote.addr, err, h.report())
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.WithoutCancel(ctx)) })
	remote.wait(t)

	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state after connect = %s (%q), want %s", state, reason, session.Ready)
	}
	if got := h.sess.Params().Addr; got != remote.addr {
		t.Fatalf("session dialled %q, want the bound address %q", got, remote.addr)
	}

	// The far end holds the configured table ordered by address, so the answer
	// below is asserted against the device model rather than against a literal: a
	// point the outstation refused would show up as a missing answer frame.
	table := remote.station(t).Store().Snapshot()
	if len(table) != len(pointTable()) {
		t.Fatalf("the outstation holds %d points, want %d", len(table), len(pointTable()))
	}
	for i, spec := range pointTable() {
		if table[i].IOA != spec.IOA || !reflect.DeepEqual(table[i].Value, spec.Value) {
			t.Fatalf("outstation point %d is %+v, want IOA %d %+v", i, table[i], spec.IOA, spec.Value)
		}
	}

	// 1. Station interrogation: every configured point, in point-table order.
	//
	// The count of complete answers is read before the request, so the wait below
	// cannot be satisfied by the interrogation the initialisation sequence already
	// performed.
	answered := len(interrogationAnswers(h.snapshot(t)))
	elapsed, err := h.sess.Interrogate(ctx)
	if err != nil {
		t.Fatalf("station interrogation: %v", err)
	}
	if elapsed <= 0 {
		t.Fatalf("station interrogation reported %s for an answer over loopback", elapsed)
	}
	h.waitFor(t, "the interrogation answer to reach the ledger", func() bool {
		return len(interrogationAnswers(h.snapshot(t))) > answered
	})
	answers := interrogationAnswers(h.snapshot(t))
	answer := answers[len(answers)-1]
	want := pointTable()
	if len(answer) != len(want) {
		t.Fatalf("interrogation answered with %d data frames, want %d (one per point)\n%s",
			len(answer), len(want), h.report())
	}
	for i, spec := range want {
		got := answer[i]
		if got.asdu.Type != spec.Type {
			t.Fatalf("point %d of the answer is %s, want %s", i, got.asdu.Type, spec.Type)
		}
		if n := len(got.asdu.Objects); n != 1 {
			t.Fatalf("point %d of the answer carries %d objects, want 1", i, n)
		}
		obj := got.asdu.Objects[0]
		if obj.Addr() != spec.IOA {
			t.Fatalf("point %d of the answer is IOA %d, want %d", i, obj.Addr(), spec.IOA)
		}
		if !reflect.DeepEqual(obj, spec.Value) {
			t.Fatalf("point %d of the answer = %+v, want %+v", i, obj, spec.Value)
		}
	}

	// 2. One command: the point moves on the far end and is announced as a
	// spontaneous change, which is the only proof the switch really closed.
	opened, ok := remote.point(t, ioaSwitch)
	if !ok {
		t.Fatalf("the outstation point table has no point %d", ioaSwitch)
	}
	if v, single := opened.Value.(*iec.SinglePoint); !single || v.Val {
		t.Fatalf("point %d starts as %+v, want an open single point", ioaSwitch, opened.Value)
	}
	announced := len(spontaneousChanges(h.snapshot(t)))
	if err := h.sess.Master().Execute(ctx, &iec.SingleCommand{IOA: ioaSwitch, On: true}); err != nil {
		t.Fatalf("execute C_SC_NA_1 on point %d: %v", ioaSwitch, err)
	}
	h.waitFor(t, "the outstation to apply the command", func() bool {
		p, ok := remote.point(t, ioaSwitch)
		v, single := p.Value.(*iec.SinglePoint)
		return ok && single && v.Val
	})
	h.waitFor(t, "the spontaneous change frame", func() bool {
		return len(spontaneousChanges(h.snapshot(t))) > announced
	})
	if got := remote.station(t).Stats().Changes; got != 1 {
		t.Fatalf("the outstation emitted %d change events, want 1", got)
	}
	changes := spontaneousChanges(h.snapshot(t))
	last := changes[len(changes)-1]
	if last.asdu.Type != iec.MSPNA1 {
		t.Fatalf("the change frame is %s, want %s", last.asdu.Type, iec.MSPNA1)
	}
	if n := len(last.asdu.Objects); n != 1 {
		t.Fatalf("the change frame carries %d objects, want 1", n)
	}
	closed := &iec.SinglePoint{IOA: ioaSwitch, Val: true}
	if !reflect.DeepEqual(last.asdu.Objects[0], closed) {
		t.Fatalf("the change frame carries %+v, want %+v", last.asdu.Objects[0], closed)
	}

	// 3. Every frame, both directions: the ledger keeps one row per frame and its
	// row count matches the frames the outstation saw.
	h.waitFor(t, "the ledger and the outstation to agree on the frame count", func() bool {
		return countsOf(t, h, remote).agree()
	})
	both := countsOf(t, h, remote)
	if rows, frames := both.total(); rows != frames {
		t.Fatalf("the ledger holds %d rows, the outstation saw %d frames\n%s", rows, frames, both)
	}
	if both.tx != both.read {
		t.Fatalf("the app sent %d frames, the outstation read %d\n%s", both.tx, both.read, both)
	}
	if both.rx != both.written {
		t.Fatalf("the app received %d frames, the outstation wrote %d\n%s", both.rx, both.written, both)
	}
	if both.txASDU != both.decoded {
		t.Fatalf("the app sent %d information frames, the outstation decoded %d\n%s",
			both.txASDU, both.decoded, both)
	}
	if both.rxASDU != both.encoded {
		t.Fatalf("the app received %d information frames, the outstation sent %d\n%s",
			both.rxASDU, both.encoded, both)
	}
	if both.tx == 0 || both.rx == 0 {
		t.Fatalf("the ledger is missing a direction\n%s", both)
	}
	// The handshake is a U frame each way: the ledger must hold the supervisory
	// frames as well as the data, or "every frame" would be a claim about
	// information frames only.
	walk := h.snapshot(t)
	if n := countFormat(walk, ledger.Tx, apci.FormatU); n == 0 {
		t.Fatalf("the ledger holds no U frame the app sent: STARTDT is missing\n%s", both)
	}
	if n := countFormat(walk, ledger.Rx, apci.FormatU); n == 0 {
		t.Fatalf("the ledger holds no U frame the app received: the STARTDT confirmation is missing\n%s", both)
	}
	if n := countFormat(walk, ledger.Rx, apci.FormatI); n == 0 {
		t.Fatalf("the ledger holds no information frame the app received\n%s", both)
	}
	// Every information frame must be named. Classifying APCI on the low two bits
	// instead of bit 0 leaves a blank row for every N(S) ≡ 2 (mod 4), so this is
	// the assertion that catches it: an empty Type here is a frame the view would
	// draw as an empty line.
	for i, f := range walk {
		if f.format == apci.FormatI && f.row.Type == "" {
			t.Fatalf("row %d is an information frame the session did not name (N(S) ≡ 2 mod 4 regression)\n%s", i, both)
		}
	}
	// The columns a named row filled must describe the frame it holds: the common
	// address, the cause and the object address are what the view reads out, and
	// they come from the session's own decode rather than from this test's.
	for i, f := range walk {
		if f.format != apci.FormatI || f.row.Type == "" {
			continue
		}
		if f.row.Cause == "" {
			t.Fatalf("row %d names %s but no cause", i, f.asdu.Type)
		}
		if want := strconv.FormatUint(uint64(f.asdu.CA), 10); f.row.CA != want {
			t.Fatalf("row %d names %s with CA %q, the frame carries %s", i, f.asdu.Type, f.row.CA, want)
		}
		if n := len(f.asdu.Objects); n > 0 {
			if want := strconv.FormatUint(uint64(f.asdu.Objects[0].Addr()), 10); f.row.IOA != want {
				t.Fatalf("row %d names %s with IOA %q, the frame carries %s", i, f.asdu.Type, f.row.IOA, want)
			}
		}
	}

	// 4. Disconnecting freezes the ledger: it keeps every row it already had and
	// drops nothing, so a later screen can still show the session.
	kept := h.rows.Len()
	if err := h.sess.Disconnect(ctx); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
	if state, reason := h.sess.State(); state != session.Closed {
		t.Fatalf("state after disconnect = %s (%q), want %s", state, reason, session.Closed)
	}
	if got := h.rows.Len(); got < kept {
		t.Fatalf("the ledger lost rows on disconnect: %d, was %d", got, kept)
	}
	if got := h.rows.Dropped(); got != 0 {
		t.Fatalf("the ledger dropped %d rows, want 0", got)
	}
	if got := len(h.snapshot(t)); got < kept {
		t.Fatalf("only %d of %d rows are still readable frames after disconnect", got, kept)
	}
}

// TestLoopbackBindsEphemeralPort pins the property CI depends on: the outstation
// asks the kernel for a port, so two harnesses never share one and nothing is
// pinned to the IEC 104 default.
func TestLoopbackBindsEphemeralPort(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	first := startOutstation(t, ctx)
	second := startOutstation(t, ctx)
	for _, o := range []*outstation{first, second} {
		host, port, err := net.SplitHostPort(o.addr)
		if err != nil {
			t.Fatalf("bound address %q: %v", o.addr, err)
		}
		if host != loopbackHost {
			t.Fatalf("bound %q, want host %q", o.addr, loopbackHost)
		}
		if port == "0" || port == wellKnownPort {
			t.Fatalf("bound port %q, want one the kernel picked", port)
		}
	}
	if first.addr == second.addr {
		t.Fatalf("both outstations bound %q: the port is not ephemeral", first.addr)
	}
}
