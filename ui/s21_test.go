package ui

// S21 (F4.7/F4.8/F4.9/F4.11): the command surface beyond the process commands —
// a counter interrogation that folds every answer per address, a parameter
// threshold written and read back, its activation, one monitoring telegram
// sent backwards, and one pasted frame sent byte-exact.
//
// The far end is the same in-process g60870 station the session tests use, on
// an ephemeral loopback port. The counter station has two counters in two
// groups; the general qualifier (5) answers with both, one frame each, so
// S21.1's count of 3 is the two counter frames plus the activation termination
// the closing result line counts. The parameters live in the station's own
// parameter store, which a write creates and a read returns.

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// s21Points is the station's table for this flow: a single point the reverse
// and hex sends can name, and two counters in different groups.
func s21Points() []station.Point {
	return []station.Point{
		{IOA: 1001, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 1001, Val: true}, Group: 1},
		{IOA: 501, Kind: station.KindCounter, Group: 1, Value: &iec.Counter{IOA: 501, Count: 4321, Seq: 5, Adjusted: true}},
		{IOA: 502, Kind: station.KindCounter, Group: 2, Value: &iec.Counter{IOA: 502, Count: 77}},
	}
}

// s21Station starts a g60870 station for this flow and returns its address.
func s21Station(t *testing.T) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())

	serveCtx, stopServe := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		Logger:  discard(),
	}, func(c *apci.Conn) {
		st, stErr := sdk.NewOutstation(c, sdk.OutstationOptions{
			CA:      1,
			Profile: profile.IEC104,
			Fields:  profile.IEC104.Fields(),
			Logger:  discard(),
			Points:  s21Points(),
			Command: station.CommandOptions{Mode: station.DirectExecute},
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		if stErr := st.Start(serveCtx); stErr != nil {
			_ = c.Close()
			return
		}
		<-serveCtx.Done()
		_ = st.Close()
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on loopback: %v", err)
	}
	t.Cleanup(func() {
		stopServe()
		_ = ln.Close()
		cancel()
	})
	return ln.Addr().String()
}

// s21App starts the flow's station, connects the window's session to it, and
// puts the window on its workspace with the command pane open. The session is
// connected on this thread; the sends run on their goroutines as they do live.
func s21App(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	addr := s21Station(t)

	rows := ledger.New(256)
	sess := session.New(rows)
	p := session.DefaultParams()
	p.Addr = addr
	sess.SetParams(p)

	connectCtx, connectCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := sess.Connect(connectCtx, p); err != nil {
		connectCancel()
		t.Fatalf("connect to the station: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })
	t.Cleanup(connectCancel)

	app := New(rows, sess, nil, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	app.panel.Set(panelCommands)
	// The counter/parameter cards start folded (batch B7a); these flows
	// exercise them, so unfold here.
	app.cmdFolded = u.NewSignal(false)

	// Tall enough that the parameter section at the foot of the scrolling
	// command column is inside the window: at 900px its send button sits
	// under the scroll bar and a click cannot reach it.
	tt := u.NewTester(app.View, 1440, 1600)
	tt.Frame()
	if st, _ := sess.State(); st != session.Ready {
		t.Fatalf("the session is %v, want Ready after connect", st)
	}
	return app, tt
}

// s21Result is the newest result line of kind on the session.
func s21Result(sess *session.Session, kind string) (session.Result, bool) {
	rows := sess.Results()
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Kind == kind {
			return rows[i], true
		}
	}
	return session.Result{}, false
}

// waitPaneIdle waits for the busy flag a send sets, so the assertions read the
// state the send's goroutine settled.
func waitPaneIdle(t *testing.T, app *App) {
	t.Helper()
	waitUntil(t, "the command send to finish", func() bool { return !app.busyNow() })
}

// TestCounterInterrogationSums is S21.1: the general counter request answers
// with both counters, one frame each, and the summary counts the answer's
// frames — the two readings plus the activation termination that closes it.
func TestCounterInterrogationSums(t *testing.T) {
	app, tt := s21App(t)

	// The general qualifier (5) is the one under which both groups answer.
	edit(app, func() { app.cmd.counterGroup = 5 })
	tt.Frame()

	send := i18n.T(i18n.Default, i18n.ActionSendCounter)
	if err := tt.Click(send); err != nil {
		t.Fatalf("click %s: %v\n%s", send, err, strings.Join(tt.Texts(), "\n"))
	}
	waitPaneIdle(t, app)
	tt.Frame()

	sess := app.link()
	want := map[uint32]int32{501: 4321, 502: 77}
	counters := sess.Counters()
	if len(counters) != len(want) {
		t.Fatalf("the fold holds %d counters, want %d: %+v", len(counters), len(want), counters)
	}
	for _, c := range counters {
		if c.Count != want[c.IOA] {
			t.Errorf("counter %d = %d, want %d", c.IOA, c.Count, want[c.IOA])
		}
	}

	// Counters.Summary is drawn from the same fold the rows are, so the count
	// in the text and the rows cannot disagree.
	info, ok := accessByDescription(t, tt, ObsCountersSummary)
	if !ok {
		t.Fatalf("no summary announced %s:\n%s", ObsCountersSummary, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsCountersSummary, info.Bounds)
	}
	if wantText := i18n.Tf(i18n.Default, i18n.NoticeCounters, "总请求", len(counters)); info.Name != wantText {
		t.Fatalf("%s reads %q, want %q", ObsCountersSummary, info.Name, wantText)
	}

	// The session's closing line matches it: the touched addresses plus the
	// activation termination, which is the comparator's count of 3.
	last, ok := s21Result(sess, session.KindCounter)
	if !ok || last.Out != session.Succeeded {
		t.Fatalf("the counter interrogation recorded no success: %+v", sess.Results())
	}
	if count := fmt.Sprintf("%d 个计数 · %d 帧", len(counters), len(counters)+1); last.Detail != count {
		t.Fatalf("the closing line is %q, want %q", last.Detail, count)
	}
	// One result line per address, each carrying that counter's own reading.
	for ioa, count := range want {
		r, ok := sess.Counter(ioa)
		if !ok {
			t.Fatalf("the fold has no counter %d", ioa)
		}
		if !strings.Contains(r.String(), fmt.Sprint(count)) {
			t.Errorf("counter %d reads %q, want its count %d in it", ioa, r.String(), count)
		}
	}
}

// TestParameterWriteReadBack is S21.2: a float threshold written to the
// station reads back with the same value, and the pane's read-back line names
// it.
func TestParameterWriteReadBack(t *testing.T) {
	app, tt := s21App(t)

	edit(app, func() {
		app.cmd.paramOpCell.Set(int(session.ParameterSet))
		app.cmd.paramKindCell.Set(int(iec.KindFloat))
		app.cmd.paramIOA = "1000"
		app.cmd.paramText = "12.5"
	})
	tt.Frame()

	send := i18n.T(i18n.Default, i18n.ActionSendParam)
	if err := tt.Click(send); err != nil {
		t.Fatalf("click %s: %v\n%s", send, err, strings.Join(tt.Texts(), "\n"))
	}
	waitPaneIdle(t, app)
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsParamsReadback)
	if !ok {
		t.Fatalf("no read-back announced %s:\n%s", ObsParamsReadback, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsParamsReadback, info.Bounds)
	}
	want := observableText(i18n.Default, ObsParamsReadback, "1000", "12.5")
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsParamsReadback, info.Name, want)
	}

	// The value read back through the pane is the value the station now holds:
	// select read and send again, and the line must not move.
	edit(app, func() { app.cmd.paramOpCell.Set(int(session.ParameterRead)) })
	tt.Frame()
	if err := tt.Click(send); err != nil {
		t.Fatalf("click the read-back send: %v", err)
	}
	waitPaneIdle(t, app)
	tt.Frame()

	info, ok = accessByDescription(t, tt, ObsParamsReadback)
	if !ok || info.Name != want {
		t.Fatalf("the read-back moved: %q, want %q", info.Name, want)
	}
}

// TestParameterActivation is S21.3: activating a parameter the station knows
// leaves the confirmation on the pane, and the send is over — never locked.
func TestParameterActivation(t *testing.T) {
	app, tt := s21App(t)

	// The station creates the parameter on write, so write it first: an
	// activation of a parameter it never saw is refused, which S21.3's failure
	// branch names.
	edit(app, func() {
		app.cmd.paramOpCell.Set(int(session.ParameterSet))
		app.cmd.paramKindCell.Set(int(iec.KindFloat))
		app.cmd.paramIOA = "1000"
		app.cmd.paramText = "21.5"
	})
	tt.Frame()
	send := i18n.T(i18n.Default, i18n.ActionSendParam)
	if err := tt.Click(send); err != nil {
		t.Fatalf("click the write send: %v", err)
	}
	waitPaneIdle(t, app)
	tt.Frame()

	edit(app, func() { app.cmd.paramOpCell.Set(int(session.ParameterActivate)) })
	tt.Frame()
	if err := tt.Click(send); err != nil {
		t.Fatalf("click the activation send: %v", err)
	}
	waitUntil(t, "the activation to settle", func() bool {
		return !app.busyNow() && state(app, func() bool { return app.cmd.paramLineID == ObsParamsActivateResult })
	})
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsParamsActivateResult)
	if !ok {
		t.Fatalf("no confirmation announced %s:\n%s", ObsParamsActivateResult, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsParamsActivateResult, info.Bounds)
	}
	want := i18n.Tf(i18n.Default, i18n.NoticeParam, "1000", observableText(i18n.Default, ObsParamsActivateResult))
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsParamsActivateResult, info.Name, want)
	}
	if !strings.Contains(info.Name, observableText(i18n.Default, ObsParamsActivateResult)) {
		t.Fatalf("the confirmation %q does not carry the observable's word", info.Name)
	}
}

// TestReverseMonitoringSend is S21.4: one monitoring telegram sent backwards,
// read field by field on the builder pane — type, address, cause and value.
func TestReverseMonitoringSend(t *testing.T) {
	app, tt := s21App(t)

	// The builder pane is drawn on its own, as the window draws it on its
	// panel; the frame under test keeps the window's session.
	p := paletteFor(false)
	btt := u.NewTester(paneFrame(app, func() { app.BuilderPane(p) }), 1440, 900)
	btt.Frame()

	f := app.builder()
	// M_SP_TA_1 is not in the pane's palette (it offers the time-tagged
	// MSPTB1), so the type is set on the form the same way the select writes
	// it: by its name.
	f.monType.Set(session.MonitoringTypeName(iec.MSPTA1))
	f.monCA.Set("1")
	f.monIOA.Set("1001")
	f.monValue.Set("1")
	edit(app, func() { app.bump() })
	btt.Frame()

	send := i18n.T(i18n.Default, i18n.ActionSendMonitor)
	if err := btt.Click(send); err != nil {
		t.Fatalf("click %s: %v\n%s", send, err, strings.Join(btt.Texts(), "\n"))
	}
	waitPaneIdle(t, app)
	btt.Frame()

	info, ok := accessByDescription(t, btt, ObsReverseSendDetail)
	if !ok {
		t.Fatalf("no detail announced %s:\n%s", ObsReverseSendDetail, strings.Join(btt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsReverseSendDetail, info.Bounds)
	}
	// The detail is the send line plus the cause and the typed value: type,
	// address, spontaneous cause, value 1 — every field of the telegram.
	want := fmt.Sprintf("%s · %s · %s 1",
		i18n.Tf(i18n.Default, i18n.NoticeSentIOA, iec.MSPTA1, 1001),
		iec.Cause{Reason: iec.COTSpontaneous},
		i18n.T(i18n.Default, i18n.ColValue))
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsReverseSendDetail, info.Name, want)
	}
	for _, part := range []string{"M_SP_TA_1", "1001", "COT(3)", "1"} {
		if !strings.Contains(info.Name, part) {
			t.Fatalf("the detail %q does not name %q", info.Name, part)
		}
	}

	// The wire agrees with the line: the sent frame is in the ledger as M_SP_TA_1
	// at IOA 1001, spontaneous.
	sess := app.link()
	var asdu *iec.ASDU
	for _, row := range app.Rows.Snapshot() {
		if row.Dir != ledger.Tx || row.Type != iec.MSPTA1.String() {
			continue
		}
		decoded, err := iec.Decode(row.Raw[6:], sess.Fields())
		if err != nil {
			t.Fatalf("the sent row does not decode: %v", err)
		}
		asdu = decoded
	}
	if asdu == nil {
		t.Fatal("no M_SP_TA_1 frame crossed the wire")
	}
	if asdu.Cause.Reason != iec.COTSpontaneous || len(asdu.Objects) != 1 || asdu.Objects[0].Addr() != 1001 {
		t.Fatalf("the sent telegram reads %+v", asdu)
	}
	_ = tt
}

// TestManualHexByteExact is S21.5: a pasted hex frame goes out byte-exact, and
// the ledger's newest row is that frame — type, cause and address included.
func TestManualHexByteExact(t *testing.T) {
	app, _ := s21App(t)
	sess := app.link()

	// The frame, encoded by the library rather than by hand: one spontaneous
	// single point, closed, at IOA 1001.
	want := &iec.ASDU{
		Type:    iec.MSPNA1,
		Cause:   iec.Cause{Reason: iec.COTSpontaneous},
		CA:      1,
		Objects: []iec.Object{&iec.SinglePoint{IOA: 1001, Val: true}},
	}
	asduBytes, err := want.Encode(sess.Fields())
	if err != nil {
		t.Fatalf("encode the pasted frame: %v", err)
	}
	text := spacedHex(asduBytes)

	preview, err := sess.ComposeHex(text)
	if err != nil {
		t.Fatalf("preview the pasted frame: %v", err)
	}
	if preview.Hex() != text {
		t.Fatalf("the preview %q is not the pasted frame %q", preview.Hex(), text)
	}

	p := paletteFor(false)
	btt := u.NewTester(paneFrame(app, func() { app.BuilderPane(p) }), 1440, 900)
	btt.Frame()

	f := app.builder()
	f.hex.Set(text)
	edit(app, func() { app.bump() })
	btt.Frame()

	send := i18n.T(i18n.Default, i18n.ActionSendBytes)
	if err := btt.Click(send); err != nil {
		t.Fatalf("click %s: %v\n%s", send, err, strings.Join(btt.Texts(), "\n"))
	}
	waitPaneIdle(t, app)
	btt.Frame()

	// The ledger's newest row carries the observable, and its summary is the
	// frame's own reading.
	snapshot := app.Rows.Snapshot()
	if len(snapshot) == 0 {
		t.Fatal("the ledger is empty after sending")
	}
	last := snapshot[len(snapshot)-1]
	if last.Dir != ledger.Tx || last.Type != iec.MSPNA1.String() {
		t.Fatalf("the newest row is %+v, want the sent M_SP_NA_1", last)
	}
	// The row's own cells name the address and the value; the summary carries
	// the value alone, as every single-point row's does.
	if last.IOA != "1001" || !strings.Contains(last.Summary, "合") {
		t.Fatalf("the newest row is IOA %q summary %q, want 1001 closed", last.IOA, last.Summary)
	}

	// Byte-exact: the bytes after the six APCI octets are the pasted ASDU.
	if got := spacedHex(last.Raw[6:]); got != text {
		t.Fatalf("the wire carries %q, want the pasted %q", got, text)
	}

	// And the row that carries Ledger.LastRow is that row: the ledger panel
	// draws the last-row id, while the command panel's resident log does not.
	edit(app, func() { app.panel.Set(panelLedger) })
	tt := u.NewTester(app.View, 1440, 1600)
	tt.Frame()
	info, ok := accessByDescription(t, tt, ObsLedgerLastRow)
	if !ok {
		t.Fatalf("no row announced %s:\n%s", ObsLedgerLastRow, strings.Join(tt.Texts(), "\n"))
	}
	if info.Name != last.Summary {
		t.Fatalf("%s reads %q, want the newest row's summary %q", ObsLedgerLastRow, info.Name, last.Summary)
	}

	// The failure branch: an invalid frame is refused in place, naming the
	// failing offset, and nothing more goes out.
	before := app.Rows.Len()
	f.hex.Set("68 03 0")
	edit(app, func() { app.bump() })
	btt.Frame()
	if err := btt.Click(send); err != nil {
		t.Fatalf("click the invalid send: %v", err)
	}
	btt.Frame()
	if state(app, func() string { return app.builder().err }) == "" {
		t.Fatal("sending invalid hex left no refusal behind")
	}
	if got := app.Rows.Len(); got != before {
		t.Fatalf("the invalid frame reached the wire: %d rows, want %d", got, before)
	}
}

// s21SimPoints-unused keeps sim importable for the flow's sister tests without
// a second station helper: the points above are the station's own.
var (
	_ = sim.DefaultAddr
	_ = sort.Strings
)
