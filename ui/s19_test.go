package ui

// S1.7 and S19 of docs/design/contract.json: a copied instance starts with an
// empty ledger, and the ledger's own five steps.
//
// Every test drives the control an operator drives and reads the observable the
// step names: the expected text is built from the catalogue through
// observableText/observableKey, so a changed message changes the assertion with
// the frame instead of passing on a string nobody draws any more.

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// ledgerApp is a window whose session and table share one ledger, as the real
// app's do (main.go makes the session over the buffer the window draws). The
// capacity is the test's, because the ceiling step needs a small one.
func ledgerApp(t *testing.T, capacity int) (*App, *u.Tester) {
	t.Helper()
	rows := ledger.New(capacity)
	sess := session.New(rows)
	sess.SetParams(session.DefaultParams())
	a := New(rows, sess, nil, testManager())
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	a.panel.Set(panelLedger)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt
}

// sendFrame puts one decodable C_SC_NA_1 frame through the session's own tap,
// which is the path a frame off the wire takes.
func sendFrame(a *App, seq uint64, at time.Time, ioa uint32) {
	a.Sess.Ingest(capture.Entry{
		Seq: seq, Time: at, Dir: capture.DirIn, PDU: cscna1(ioa),
	})
}

// accessByDescription finds the element that announced id as its description.
// The observable ids ride descriptions (or labels), not the visible words, so
// this is how a step asks for one.
func accessByDescription(t *testing.T, tt *u.Tester, id string) (u.AccessInfo, bool) {
	t.Helper()
	for _, ai := range tt.AccessAll() {
		// A node's description is its lines joined: a row that carries two
		// ids (Files.Entry.1 and Files.Entry.New on a one-entry listing)
		// reads as both, one per line.
		for _, line := range strings.Split(ai.Description, "\n") {
			if line == id {
				return ai, true
			}
		}
	}
	return u.AccessInfo{}, false
}

// TestDuplicateInstanceStartsWithEmptyLedger is S1.7: 复制为新实例 makes a row
// with the same parameters and dataset, a port of its own, no frames of RTU-2's,
// and starting it puts listening in its state cell.
func TestDuplicateInstanceStartsWithEmptyLedger(t *testing.T) {
	a, id := s14App(t)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	src, err := a.instances.Get(id)
	if err != nil {
		t.Fatalf("the source instance: %v", err)
	}

	// One frame in the window's ledger before the copy: the copy must add none.
	a.Rows.Append(ledger.Row{
		Seq: 1, At: time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC),
		Dir: ledger.Rx, Type: "M_SP_NA_1", CA: "1", IOA: "1001", Length: 16, Summary: "合",
	})
	tt.Frame()
	held := a.Rows.Len()

	if err := tt.RightClick(src.Spec.Name); err != nil {
		t.Fatalf("right click %s: %v", src.Spec.Name, err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDuplicateInst)); err != nil {
		t.Fatalf("复制为新实例: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	var cp *instance.Instance
	for _, inst := range a.instances.List() {
		if inst.ID != id {
			cp = inst
		}
	}
	if cp == nil {
		t.Fatal("the duplicate made no second row")
	}
	if cp.Spec.Name == src.Spec.Name {
		t.Fatalf("the copy reused the name %q", cp.Spec.Name)
	}
	if cp.Spec.Port == src.Spec.Port {
		t.Fatalf("the copy kept port %d; a station's copy must be able to run beside it", cp.Spec.Port)
	}
	if cp.Spec.CA != src.Spec.CA || cp.Spec.Role != src.Spec.Role || cp.Spec.Proto != src.Spec.Proto {
		t.Fatalf("the copy changed the parameters: %+v -> %+v", src.Spec, cp.Spec)
	}
	if len(cp.Spec.Blocks) != len(src.Spec.Blocks) || !reflect.DeepEqual(cp.Spec.Rules, src.Spec.Rules) {
		t.Fatalf("the copy did not keep the point table and its rules: %d/%d blocks",
			len(cp.Spec.Blocks), len(src.Spec.Blocks))
	}
	for i := range src.Spec.Blocks {
		if !reflect.DeepEqual(cp.Spec.Blocks[i], src.Spec.Blocks[i]) {
			t.Fatalf("block %d changed: %+v -> %+v", i, src.Spec.Blocks[i], cp.Spec.Blocks[i])
		}
	}
	// The ledger it starts with is its own and empty: the window's buffer did
	// not grow, and its data directory holds nothing RTU-2 recorded.
	if got := a.Rows.Len(); got != held {
		t.Fatalf("the copy added %d frame(s) to the ledger", got-held)
	}
	entries, err := os.ReadDir(cp.DataDir)
	if err != nil {
		t.Fatalf("read the copy's data directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("the copy's data directory is not empty: %d entries", len(entries))
	}

	// Start it from its sidebar row, as an operator would.
	hoverable(t, tt, cp.Spec.Name)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStartInstance)); err != nil {
		t.Fatalf("启动 the copy: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the copy to listen", func() bool {
		tt.Frame()
		cur, err := a.instances.Get(cp.ID)
		return err == nil && cur.State == instance.Listening
	})

	// The observable: the copy's state cell on the list screen says listening.
	// The contract names the row RTU2copy; the manager names it after the source,
	// so the cell's id is derived and the two ids have to resolve alike.
	actual := instanceRowID(cp.Spec.Name, rowFieldState)
	if got, want := observableText(i18n.Default, actual), observableText(i18n.Default, ObsInstanceRowRTU2copyState); got != want {
		t.Fatalf("%s reads %q, %s reads %q", actual, got, ObsInstanceRowRTU2copyState, want)
	}
	a.screen.Set(screenInstances)
	tt.Frame()
	info, ok := accessByDescription(t, tt, actual)
	if !ok {
		t.Fatalf("no state cell announced %s:\n%s", actual, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", actual, info.Bounds)
	}
	if !tt.HasText(string(instance.Listening)) {
		t.Fatalf("the copy's row does not say %q:\n%s", instance.Listening, strings.Join(tt.Texts(), "\n"))
	}
}

// TestLedgerAppendsRows is S19.1: a frame that arrives is a row on screen, and a
// frame that does not decode keeps its bytes instead of disappearing.
func TestLedgerAppendsRows(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	at := time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC)

	if _, ok := accessByDescription(t, tt, ObsLedgerRow1); ok {
		t.Fatal("Ledger.Row.1 is on screen before any frame arrived")
	}
	sendFrame(a, 1, at, 5001)
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsLedgerRow1)
	if !ok {
		t.Fatalf("no row announced %s:\n%s", ObsLedgerRow1, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsLedgerRow1, info.Bounds)
	}
	if !tt.HasText("10:24:31.000") {
		t.Fatalf("the row's time is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// The failure branch: a frame the decoder cannot read still leaves a row,
	// with its type and the first eight bytes as hex.
	bad := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09}
	a.Sess.Ingest(capture.Entry{Seq: 2, Time: at.Add(time.Second), Dir: capture.DirIn, PDU: bad})
	tt.Frame()
	for _, want := range []string{"非 104 帧", "01 02 03 04 05 06 07 08"} {
		if !tt.HasText(want) {
			t.Fatalf("the undecodable row does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestPauseCountsThenInserts is S19.2: while paused the table stays where it
// was and the counter says how many frames are waiting; resuming inserts exactly
// those.
func TestPauseCountsThenInserts(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	base := time.Date(2026, 12, 1, 10, 24, 30, 0, time.UTC)
	sendFrame(a, 1, base, 5001)
	sendFrame(a, 2, base.Add(time.Second), 5002)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionPause)); err != nil {
		t.Fatalf("暂停: %v", err)
	}
	tt.Frame()

	for i := 3; i <= 5; i++ {
		sendFrame(a, uint64(i), base.Add(time.Duration(i)*time.Second), uint32(5000+i))
	}
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsLedgerPausedCounter)
	if !ok {
		t.Fatalf("no counter announced %s:\n%s", ObsLedgerPausedCounter, strings.Join(tt.Texts(), "\n"))
	}
	if got := strings.TrimSpace(info.Name); got != "3" {
		t.Fatalf("%s reads %q, want 3", ObsLedgerPausedCounter, got)
	}
	// The table did not move: the three frames are held, not drawn.
	if tt.HasText("10:24:33.000") {
		t.Fatal("a paused ledger drew a frame that arrived after the pause")
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionResume)); err != nil {
		t.Fatalf("继续: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"10:24:33.000", "10:24:34.000", "10:24:35.000"} {
		if !tt.HasText(want) {
			t.Fatalf("the resumed ledger does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	if _, ok := accessByDescription(t, tt, ObsLedgerPausedCounter); ok {
		t.Fatal("the counter is still drawn after resuming")
	}
}

// TestCopySelectedRowsAsHex is S19.3: three chosen rows copy as hex, byte by
// byte, and the line under the action is what was taken.
func TestCopySelectedRowsAsHex(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	base := time.Date(2026, 12, 1, 10, 24, 30, 0, time.UTC)
	ioas := []uint32{5001, 5002, 5003}
	for i, ioa := range ioas {
		sendFrame(a, uint64(i+1), base.Add(time.Duration(i)*time.Second), ioa)
	}
	tt.Frame()

	// The first row takes the focus, Cmd+A chooses the three.
	if err := tt.Click("10:24:30.000"); err != nil {
		t.Fatalf("focus the ledger: %v", err)
	}
	tt.Frame()
	tt.Key(u.Cmd, u.KeyA)
	tt.Frame()
	if got := a.ledgerPicked.PeekLen(); got != 3 {
		t.Fatalf("the table holds %d chosen rows, want 3", got)
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCopyHex)); err != nil {
		t.Fatalf("复制 hex: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	want := strings.Join([]string{
		spacedHex(cscna1(5001)), spacedHex(cscna1(5002)), spacedHex(cscna1(5003)),
	}, " ")
	info, ok := accessByDescription(t, tt, ObsLedgerCopy)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsLedgerCopy, strings.Join(tt.Texts(), "\n"))
	}
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsLedgerCopy, info.Name, want)
	}
	if got := tt.Clipboard(); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}
}

// TestFilterByCaAndIoa is S19.4: CA and IOA narrow the list, the hit count says
// how many passed, and a field that is not a number is refused instead of
// half-applied.
func TestFilterByCaAndIoa(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	at := time.Date(2026, 12, 1, 10, 24, 30, 0, time.UTC)
	for i := 1; i <= 10; i++ {
		// Rows 8-10 carry a different IOA in the frame itself: the filter reads
		// the decoded Raw, not the row's display strings.
		ca, ioa := "1", uint32(5001)
		if i > 7 {
			ca, ioa = "2", 5002
		}
		a.Rows.Append(ledger.Row{
			Seq: uint64(i), At: at.Add(time.Duration(i) * time.Second),
			Dir: ledger.Rx, Type: "M_SP_NA_1", CA: ca, IOA: fmt.Sprint(ioa),
			Length: 16, Summary: "合", Raw: cscna1(ioa),
		})
	}
	tt.Frame()

	// The bar's fields are the app's query, and Apply is the path a submitted
	// field takes: the typed text is the same value, and the observable below
	// is the screen's.
	edit(a, func() {
		a.filter.CA, a.filter.IOA = "1", "5001"
	})
	a.applyFilter()
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsFilterHitCount)
	if !ok {
		t.Fatalf("no hit count announced %s:\n%s", ObsFilterHitCount, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.Default, i18n.FilterHits, 7, 10)
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsFilterHitCount, info.Name, want)
	}

	// A field that does not parse keeps the filter in force and says why.
	edit(a, func() { a.filter.IOA = "abc" })
	a.applyFilter()
	tt.Frame()
	if got := a.Rows.Visible(); got != 7 {
		t.Fatalf("a refused filter changed the list: visible = %d, want 7", got)
	}
	if !tt.HasText(`IOA "abc" 不是 1–16777215 的整数`) {
		t.Fatalf("the refusal is not on screen:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// cscna1COT is cscna1 with the cause of transmission the caller asks for. The
// shared helper's frame is an activation (6); the quick pick's 7 is a
// confirmation, which is the byte the COT filter reads off the frame.
func cscna1COT(ioa uint32, cot iec.COT) []byte {
	pdu := cscna1(ioa)
	pdu[8] = byte(cot)
	return pdu
}

// TestCotQuickPickFiltersTheLedger is S19.7: the COT quick pick on the filter
// bar is the same criterion the advanced dialog edits — one filter.COT, one
// hit count — so a press on "7" narrows the ledger to the confirmations and
// the count says how many passed, and "全部" puts the whole ledger back.
func TestCotQuickPickFiltersTheLedger(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	at := time.Date(2026, 12, 1, 10, 24, 30, 0, time.UTC)
	for i := 1; i <= 10; i++ {
		// Three of the ten answer a confirmation (COT 7), the other seven are
		// activations (COT 6): the pick has to tell them apart.
		cot := iec.COTActivation
		if i <= 3 {
			cot = iec.COTActivationConfirm
		}
		a.Rows.Append(ledger.Row{
			Seq: uint64(i), At: at.Add(time.Duration(i) * time.Second),
			Dir: ledger.Rx, Type: "C_SC_NA_1", CA: "1", IOA: "5001",
			Length: 16, Summary: "合", Raw: cscna1COT(5001, cot),
		})
	}
	tt.Frame()
	if got := a.Rows.Visible(); got != 10 {
		t.Fatalf("the ledger shows %d rows before the pick, want 10", got)
	}

	// The quick pick's own button, by the word it shows.
	if err := tt.Click("7"); err != nil {
		t.Fatalf("click the COT quick pick 7: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	info, ok := accessByDescription(t, tt, ObsFilterHitCount)
	if !ok {
		t.Fatalf("no hit count announced %s:\n%s", ObsFilterHitCount, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.Tf(i18n.Default, i18n.FilterHits, 3, 10); info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsFilterHitCount, info.Name, want)
	}

	// 「全部」 is the resting pick: the same field, cleared, puts every row back.
	if err := tt.Click(i18n.T(i18n.Default, i18n.FilterAny)); err != nil {
		t.Fatalf("click the COT quick pick 全部: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	info, ok = accessByDescription(t, tt, ObsFilterHitCount)
	if !ok {
		t.Fatalf("no hit count announced %s after 全部:\n%s", ObsFilterHitCount, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.Tf(i18n.Default, i18n.FilterHits, 10, 10); info.Name != want {
		t.Fatalf("%s reads %q after 全部, want %q", ObsFilterHitCount, info.Name, want)
	}
}

// TestLedgerCeilingDropsOldest is S19.5: past the ceiling the oldest frames go,
// the newest stay, and the dropped count is the difference.
func TestLedgerCeilingDropsOldest(t *testing.T) {
	const capacity = 512
	a, tt := ledgerApp(t, capacity)
	base := time.Date(2026, 12, 1, 10, 24, 30, 0, time.UTC)
	for i := 1; i <= 2*capacity; i++ {
		sendFrame(a, uint64(i), base.Add(time.Duration(i)*time.Millisecond), 5001)
	}
	tt.Frame()

	if got := a.Rows.Len(); got != capacity {
		t.Fatalf("the ledger holds %d, want the ceiling %d", got, capacity)
	}
	if got := a.Rows.Dropped(); got != capacity {
		t.Fatalf("dropped = %d, want %d", got, capacity)
	}
	rows := a.Rows.Snapshot()
	if first, last := rows[0].Seq, rows[len(rows)-1].Seq; first != capacity+1 || last != 2*capacity {
		t.Fatalf("the ledger kept %d..%d, want %d..%d", first, last, capacity+1, 2*capacity)
	}

	info, ok := accessByDescription(t, tt, ObsLedgerDropped)
	if !ok {
		t.Fatalf("no drop count announced %s:\n%s", ObsLedgerDropped, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.Default, i18n.StatusDropped, uint64(capacity))
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsLedgerDropped, info.Name, want)
	}
}

// TestLedgerClearAsksForConfirmation is S19.5's failure branch (and S19.2's
// same sentence): clearing the ledger asks first. The press opens the dialog
// and the rows stay; cancelling keeps them; confirming empties the ledger.
func TestLedgerClearAsksForConfirmation(t *testing.T) {
	a, tt := ledgerApp(t, 256)
	at := time.Date(2026, 12, 11, 10, 24, 31, 0, time.UTC)
	for seq := uint64(1); seq <= 3; seq++ {
		sendFrame(a, seq, at, 1001)
	}
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClear)); err != nil {
		t.Fatalf("click clear: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	// The ask is up and nothing was cleared yet.
	if !tt.HasText(i18n.T(i18n.Default, i18n.LedgerClearTitle)) {
		t.Fatalf("no clear confirmation after the clear press:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if got := a.Rows.Len(); got != 3 {
		t.Fatalf("the ledger holds %d rows after the ask, want the 3 it held", got)
	}
	// Cancel: dialog gone, rows kept.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("click cancel: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	if tt.HasText(i18n.T(i18n.Default, i18n.LedgerClearTitle)) {
		t.Fatalf("the clear confirmation is still up after cancel:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if got := a.Rows.Len(); got != 3 {
		t.Fatalf("the ledger holds %d rows after cancel, want 3", got)
	}
	// Ask again and confirm: the ledger empties.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClear)); err != nil {
		t.Fatalf("click clear again: %v", err)
	}
	tt.Frame()
	// The dialog's own 清空 is the same word as the bar's; the press lands on
	// the first match, which is the dialog's confirm here because the ask is
	// modal and last in the tree. If it clicks the bar instead, the ask simply
	// reopens and the rows assertion below catches it.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClear)); err != nil {
		t.Fatalf("click confirm clear: %v", err)
	}
	tt.Frame()
	if got := a.Rows.Len(); got != 0 {
		t.Fatalf("the ledger holds %d rows after confirm, want 0", got)
	}
}

// TestPointsSourceIDsCarryProvenance is P5's regression guard: every
// Points.Source.* id the contract names is carried by the matching source
// cell, so a step can find the cell by id rather than by the word it draws.
func TestPointsSourceIDsCarryProvenance(t *testing.T) {
	// Master-written provenance needs a station; the table here is a
	// station's own, forced and ruled through the manager.
	app, m, tt := s11App(t)
	_ = m
	tt.Frame()
	// Rule source: waitRowSource drives frames until the toggle lands; the
	// cell must then carry its provenance id — Description on a plain text
	// does not reach the access tree, so the id is asserted where the
	// contract's step reads it: on the cell inside the row.
	if !waitRowSource(t, app, tt, 1001, i18n.SourceRulePeriodic) {
		t.Fatalf("row 1001 never read the rule source:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if got := app.pointsSourceID(i18n.Default, openInstanceID(app), 1001, nil); got != ObsPointsSourceRule {
		t.Fatalf("pointsSourceID(1001) = %q, want %s", got, ObsPointsSourceRule)
	}
	if err := m.Force(openInstanceID(app), 1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
		t.Fatalf("row 1001 never read the forced source:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if got := app.pointsSourceID(i18n.Default, openInstanceID(app), 1001, nil); got != ObsPointsSourceForce {
		t.Fatalf("pointsSourceID(1001) after pin = %q, want %s", got, ObsPointsSourceForce)
	}
	// Masters cell carries InstanceRow.Masters on the instances screen: the
	// s11 window's manager holds the station, reuse its list screen.
	app.screen.Set(screenInstances)
	tt2 := settle(t, app, app.View)
	// The masters cell is a text binding: its Description joins the access
	// tree through the same Description path the row button uses.
	if !shown(tt2, ObsInstanceRowMasters) {
		t.Fatalf("the instances list carries no %s:\n%s", ObsInstanceRowMasters, strings.Join(tt2.Texts(), "\n"))
	}
	_ = tt
}

// TestCommandsNarrowKeepsFormUsable is the <1280 commands layout: the
// resident 388 column gives way to a bottom strip, so the form keeps its
// width and the table is one expand away — same breakpoint as the ledger.
func TestCommandsNarrowKeepsFormUsable(t *testing.T) {
	app, tt := ledgerApp(t, 64)
	app.panel.Set(panelCommands)
	narrow := u.NewTester(app.View, 1024, 640)
	narrow.Frame()
	// The form is drawn at full narrow width.
	if !narrow.HasText(i18n.T(i18n.Default, i18n.CommandsTitle)) {
		t.Fatalf("the command form is missing at 1024:\\n%s", strings.Join(narrow.Texts(), "\n"))
	}
	// The strip title is the resident table's heading.
	if !narrow.HasText(i18n.T(i18n.Default, i18n.PaneTelegrams)) {
		t.Fatalf("the resident strip title is missing at 1024:\\n%s", strings.Join(narrow.Texts(), "\n"))
	}
	_ = tt
}

// TestTelegramsNarrowExpandsVertically is N4=A: below 1280 the expanded strip
// is one vertical card column — frame content first on screen — with no
// sideways scroll box.
func TestTelegramsNarrowExpandsVertically(t *testing.T) {
	app, tt := ledgerApp(t, 64)
	app.Rows.Append(ledger.Row{Seq: 1, At: time.Now(), Dir: ledger.Rx, Type: "M_SP_NA_1", Cause: "总召 · 20", CA: "1", IOA: "1001", Length: 16, Summary: "合", Raw: []byte{0x68, 1}})
	app.panel.Set(panelLedger)
	narrow := u.NewTester(app.View, 1180, 900)
	narrow.Frame()
	if err := narrow.Click("▸"); err != nil {
		t.Fatalf("expand the narrow strip: %v\n%s", err, strings.Join(narrow.Texts(), "\\n"))
	}
	narrow.Frame()
	if !narrow.HasText(i18n.T(i18n.Default, i18n.InspectorSelected)) {
		t.Fatalf("expanded strip has no frame-content card:\\n%s", strings.Join(narrow.Texts(), "\\n"))
	}
	frameInfo, ok := access(t, narrow, i18n.T(i18n.Default, i18n.InspectorSelected))
	if !ok {
		t.Fatalf("frame-content heading not in access tree:\\n%s", strings.Join(narrow.Texts(), "\\n"))
	}
	if frameInfo.Bounds.W <= 0 || frameInfo.Bounds.H <= 0 {
		t.Fatalf("frame-content heading has no shape: %+v", frameInfo.Bounds)
	}
	// Vertical order: frame content sits above the results card.
	if res, ok := access(t, narrow, i18n.T(i18n.Default, i18n.InspectorResults)); ok {
		if !(frameInfo.Bounds.Y < res.Bounds.Y) {
			t.Fatalf("cards not vertical: frame Y=%v results Y=%v", frameInfo.Bounds.Y, res.Bounds.Y)
		}
	}
	_ = tt
}
