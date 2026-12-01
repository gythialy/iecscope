// F4.9–F4.11: the hex builder, user-defined types and the reverse direction.
// Every wire assertion here compares the bytes the preview showed with the bytes
// the ledger recorded, which is the acceptance the breakdown states.
package session_test

import (
	"bytes"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// singleASDU is one valid information frame payload the builder tests send: a
// spontaneous single point, encoded by the library rather than by hand.
func singleASDU(t *testing.T) []byte {
	t.Helper()
	a := &iec.ASDU{
		Type:    iec.MSPNA1,
		Cause:   iec.Cause{Reason: iec.COTSpontaneous},
		CA:      testCA,
		Objects: []iec.Object{&iec.SinglePoint{IOA: ioaSwitch, Val: true}},
	}
	b, err := a.Encode(fields())
	if err != nil {
		t.Fatalf("encode M_SP_NA_1: %v", err)
	}
	return b
}

// TestParseHex pins the acceptance for invalid input: nothing is built without a
// reason, and the reason names where the input failed.
func TestParseHex(t *testing.T) {
	want := singleASDU(t)

	f, err := session.ParseHex(spaced(want), fields())
	if err != nil {
		t.Fatalf("parse the library's own encoding: %v", err)
	}
	if !bytes.Equal(f.Bytes, want) {
		t.Fatalf("preview % X, want % X", f.Bytes, want)
	}
	if f.Type != iec.MSPNA1 || f.CA != testCA || f.Objects != 1 || len(f.IOAs) != 1 || f.IOAs[0] != ioaSwitch {
		t.Fatalf("parsed frame reads back as %+v", f)
	}
	if f.Cause.Reason != iec.COTSpontaneous {
		t.Fatalf("cause = %s, want spontaneous", f.Cause)
	}
	if !strings.Contains(f.Summary, "合") {
		t.Fatalf("summary %q does not name the value", f.Summary)
	}

	// Lower case, 0x prefixes and stray separators are what people paste.
	messy := "0x" + strings.ReplaceAll(strings.ToLower(spaced(want)), " ", ":")
	if got, err := session.ParseHex(messy, fields()); err != nil || !bytes.Equal(got.Bytes, want) {
		t.Fatalf("parse %q = % X, %v", messy, got.Bytes, err)
	}

	// A whole 104 frame is unwrapped: what the station reads is the ASDU, and the
	// APCI is stamped by the link when the frame is written.
	frame, err := apci.IFrame(3, 5, want).Encode()
	if err != nil {
		t.Fatalf("encode the whole frame: %v", err)
	}
	got, err := session.ParseHex(spaced(frame), fields())
	if err != nil {
		t.Fatalf("parse a whole frame: %v", err)
	}
	if !bytes.Equal(got.Bytes, want) {
		t.Fatalf("a whole frame unwrapped to % X, want the ASDU % X", got.Bytes, want)
	}
	if len(got.Notes) == 0 {
		t.Fatal("unwrapping a whole frame should say so in the preview")
	}

	// A U frame cannot travel through the builder: the link owns those.
	u, err := apci.UFrame(apci.TestFRAct).Encode()
	if err != nil {
		t.Fatalf("encode a U frame: %v", err)
	}
	if _, err := session.ParseHex(spaced(u), fields()); err == nil || !strings.Contains(err.Error(), "U 帧") {
		t.Fatalf("U frame = %v, want a refusal naming the frame format", err)
	}

	bad := []struct {
		text string
		want string
	}{
		{"", "还没有输入"},
		{"01 02 0", "奇数位"},
		{"01 0z 03", "不是十六进制"},
		{"01 02", "ASDU 解析失败"},
	}
	for _, c := range bad {
		_, err := session.ParseHex(c.text, fields())
		if err == nil {
			t.Fatalf("%q was accepted, want a refusal", c.text)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q = %v, want %q in the reason", c.text, err, c.want)
		}
	}
}

// TestLoopbackBuilder is the acceptance for F4.11: the bytes the ledger records
// are the bytes the preview showed, and an input that does not parse sends
// nothing at all.
func TestLoopbackBuilder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	remote := startStation(t, ctx, counterPoints())
	h := newHarness()
	dial(t, ctx, h, remote.addr)
	remote.wait(t)

	want := singleASDU(t)
	preview, err := h.sess.ComposeHex(spaced(want))
	if err != nil {
		t.Fatalf("preview: %v", err)
	}

	// Invalid input is refused and never reaches the wire.
	sent := txRows(h)
	for _, text := range []string{"", "68 03 0", "zz", "01 02"} {
		if _, err := h.sess.SendHex(ctx, text); err == nil {
			t.Fatalf("%q was sent", text)
		}
	}
	if got := txRows(h); got != sent {
		t.Fatalf("refused inputs sent %d frames", got-sent)
	}
	if r := lastResult(h.sess.Results(), "构造发送"); r.Out != session.Refused || r.Detail == "" {
		t.Fatalf("refusal recorded as %+v, want a refusal with a reason", r)
	}

	// Sending the preview puts exactly those bytes in the ledger, after the six
	// APCI octets the link stamped.
	if _, err := h.sess.SendHex(ctx, spaced(want)); err != nil {
		t.Fatalf("send the preview: %v\n%s", err, h.report())
	}
	h.waitFor(t, "the built frame to land in the ledger", func() bool {
		for _, r := range h.rows.Snapshot() {
			if r.Dir == ledger.Tx && bytes.Equal(r.Raw[6:], want) {
				return true
			}
		}
		return false
	})

	var row ledger.Row
	for _, r := range h.rows.Snapshot() {
		if r.Dir == ledger.Tx && bytes.Equal(r.Raw[6:], preview.Bytes) {
			row = r
		}
	}
	if row.Type != iec.MSPNA1.String() {
		t.Fatalf("ledger row is %q, want %q", row.Type, iec.MSPNA1.String())
	}
	if row.Length != 6+len(preview.Bytes) {
		t.Fatalf("ledger row is %d bytes, want %d", row.Length, 6+len(preview.Bytes))
	}

	// The status line the results table shows names the type and the address.
	if r := lastResult(h.sess.Results(), "构造发送"); r.Out != session.Succeeded || !strings.Contains(r.Target, "M_SP_NA_1") {
		t.Fatalf("sent frame recorded as %+v, want a success naming the type", r)
	}
}

// TestDescriptors is the acceptance for F4.10: a user-defined type registered
// through iec.RegisterDescriptor decodes everywhere the process decodes, and the
// two refusals the breakdown names hold.
func TestDescriptors(t *testing.T) {
	const userType iec.TypeID = 200
	d := iec.Descriptor{
		Type: userType,
		Elements: []iec.Element{
			{Name: "kind", Kind: iec.ElementU8},
			{Name: "reading", Kind: iec.ElementU16},
			{Name: "blob", Kind: iec.ElementBytes, Size: 2},
		},
	}

	// Round trip through the JSON the pane edits.
	text, err := session.DescriptorJSON(d)
	if err != nil {
		t.Fatalf("render the descriptor: %v", err)
	}
	back, err := session.ParseDescriptor(text)
	if err != nil {
		t.Fatalf("parse the rendered descriptor: %v", err)
	}
	if back.Type != d.Type || len(back.Elements) != len(d.Elements) {
		t.Fatalf("descriptor round trip = %+v, want %+v", back, d)
	}

	if err := session.RegisterDescriptor(d); err != nil {
		t.Fatalf("register %s: %v", userType, err)
	}
	var found bool
	for _, have := range session.Descriptors() {
		if have.Type == userType {
			found = true
		}
	}
	if !found {
		t.Fatalf("registered descriptor is missing from the list: %+v", session.Descriptors())
	}

	// The registered codec is what an unknown type identifier needs to be shown:
	// the frame encodes, decodes back with its elements, and the builder's preview
	// prints them.
	a := &iec.ASDU{
		Type:  userType,
		Cause: iec.Cause{Reason: iec.COTSpontaneous},
		CA:    testCA,
		Objects: []iec.Object{&iec.DescriptorObject{
			IOA:    900,
			Values: []iec.DescriptorValue{{U: 7}, {U: 300}, {B: []byte{0xaa, 0xbb}}},
		}},
	}
	b, err := a.Encode(fields())
	if err != nil {
		t.Fatalf("encode %s: %v", userType, err)
	}
	f, err := session.ParseHex(spaced(b), fields())
	if err != nil {
		t.Fatalf("the builder does not read a registered type: %v", err)
	}
	if f.Type != userType || f.Objects != 1 || len(f.IOAs) != 1 || f.IOAs[0] != 900 {
		t.Fatalf("registered frame reads back as %+v", f)
	}
	if !strings.Contains(f.Summary, "900 [7, 300, AA BB]") {
		t.Fatalf("preview %q does not print the decoded elements", f.Summary)
	}

	// The refusals: an assigned standard type and a second registration.
	if err := session.RegisterDescriptor(iec.Descriptor{
		Type:     iec.MSPNA1,
		Elements: []iec.Element{{Name: "x", Kind: iec.ElementU8}},
	}); err == nil {
		t.Fatal("redefining M_SP_NA_1 was accepted")
	}
	if err := session.RegisterDescriptor(d); err == nil {
		t.Fatal("registering the same type twice was accepted")
	}
	for _, bad := range []string{"", "{", `{"type":200,"elements":[]}`, `{"type":201,"elements":[{"name":"","kind":"u8"}]}`} {
		if _, err := session.ParseDescriptor(bad); err == nil {
			t.Fatalf("%q was accepted as a definition", bad)
		}
	}
}

// TestLoopbackReverseMonitoring is the acceptance for F4.9: the app emits a
// monitoring telegram, the frame lands in the ledger, and the station counts it as
// received even though it does not answer one.
func TestLoopbackReverseMonitoring(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	remote := startStation(t, ctx, counterPoints())
	h := newHarness()
	dial(t, ctx, h, remote.addr)
	remote.wait(t)

	before := remote.station(t).Stats().Unhandled
	f, err := h.sess.SendMonitoring(ctx, session.MonitoringSpec{
		Type: iec.MSPTA1, IOA: 700, Value: "合",
	})
	if err != nil {
		t.Fatalf("send M_SP_TA_1: %v\n%s", err, h.report())
	}

	// The composed frame carries the fields one by one, which is how the detail
	// panel checks a reversal.
	sent, err := iec.Decode(f.Bytes, fields())
	if err != nil {
		t.Fatalf("the sent frame does not decode: %v", err)
	}
	if sent.Type != iec.MSPTA1 || sent.CA != testCA || sent.Cause.Reason != iec.COTSpontaneous {
		t.Fatalf("sent ASDU reads back as %+v", sent)
	}
	point, ok := sent.Objects[0].(*iec.SinglePoint)
	if !ok || point.IOA != 700 || !point.Val || point.T == nil {
		t.Fatalf("sent object = %+v, want a tagged closed single point at 700", sent.Objects[0])
	}

	h.waitFor(t, "the monitoring telegram to land in the ledger", func() bool {
		for _, r := range h.rows.Snapshot() {
			if r.Dir == ledger.Tx && bytes.Equal(r.Raw[6:], f.Bytes) {
				return true
			}
		}
		return false
	})
	h.waitFor(t, "the station to count the telegram", func() bool {
		return remote.station(t).Stats().Unhandled > before
	})

	// A type that cannot travel in this direction is refused, and so is a value the
	// type cannot carry: neither costs a frame.
	frames := txRows(h)
	if _, err := h.sess.SendMonitoring(ctx, session.MonitoringSpec{
		Type: iec.CSCNA1, IOA: 700, Value: "合",
	}); err == nil || !strings.Contains(err.Error(), "命令类型") {
		t.Fatalf("a command type = %v, want a refusal naming the direction", err)
	}
	if _, err := h.sess.SendMonitoring(ctx, session.MonitoringSpec{
		Type: iec.MSPNA1, IOA: 700, Value: "也许",
	}); err == nil {
		t.Fatal("a single point accepted a value that is not 合 or 分")
	}
	if got := txRows(h); got != frames {
		t.Fatalf("refused monitoring frames sent %d", got-frames)
	}
}

// TestLoopbackReverseListener proves the other half of the reversal: this app
// listens as the receiving end, a second session dials in and emits a monitoring
// telegram, and the frame arrives in the listener's own ledger.
func TestLoopbackReverseListener(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	recv := newHarness()
	l, err := recv.sess.ListenReverse(ctx, session.ReverseOptions{
		Addr: net.JoinHostPort(loopbackHost, "0"),
		CA:   testCA,
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = l.Close() })

	host, port, err := net.SplitHostPort(l.Addr())
	if err != nil || host != loopbackHost || port == "0" || port == wellKnownPort {
		t.Fatalf("listening on %q: %v", l.Addr(), err)
	}

	send := newHarness()
	dial(t, ctx, send, l.Addr())

	f, err := send.sess.SendMonitoring(ctx, session.MonitoringSpec{Type: iec.MSPTB1, IOA: 710, Value: "合"})
	if err != nil {
		t.Fatalf("send M_SP_TB_1 into the listener: %v\n%s", err, send.report())
	}

	recv.waitFor(t, "the monitoring telegram to reach the receiving end", func() bool {
		for _, fr := range recv.snapshot(t) {
			if fr.row.Dir == ledger.Rx && fr.asdu != nil && fr.asdu.Type == iec.MSPTB1 {
				return true
			}
		}
		return false
	})

	// The receiving end folded the object into its own table, so the window's
	// information object pane shows what the other station said.
	recv.waitFor(t, "the received object to be folded", func() bool {
		for _, o := range recv.sess.Objects().Snapshot() {
			if o.IOA == 710 && o.Type == iec.MSPTB1 && o.Value == "合" {
				return true
			}
		}
		return false
	})
	if got := l.Sessions(); got != 1 {
		t.Fatalf("the listener serves %d sessions, want 1", got)
	}
	// The object is folded when its frame is parsed, one step before the listener
	// counts it: waiting for the count keeps the assertion about the receiving end
	// rather than about how far the two counters have drifted apart on this run.
	recv.waitFor(t, "the listener to count the telegram", func() bool {
		stats := l.Stats()
		return stats.Recv > 0 && stats.Unhandled > 0
	})

	// Every row the listener recorded is a readable frame, including the handshake.
	walk := recv.snapshot(t)
	var sawASDU bool
	for _, fr := range walk {
		if fr.asdu != nil && bytes.Equal(fr.row.Raw[6:], f.Bytes) {
			sawASDU = true
		}
	}
	if !sawASDU {
		t.Fatalf("the telegram's own bytes are not in the receiving ledger\n%s", recv.report())
	}
}
