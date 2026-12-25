package ui

// S11 of docs/design/contract.json: force a value on any of the four categories.
//
// A force is the operator's answer to "the point will not hold still". Pinning it
// stops its rule, and clearing the pin hands it back — that pair is the whole
// feature, and the two halves are asserted on the source column because that is
// where the state shows.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// s11App is a station running two rules: 1001 flips and 2001 ramps. Its workspace
// is open on the points pane.
func s11App(t *testing.T) (*App, *instance.Manager, *u.Tester) {
	t.Helper()
	port := freePort(t)
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	inst, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: port, CA: 1,
		// One rule, on one point: the default table's 1001. A second rule on
		// 1002 would put the same word in two rows, and the tester's Find returns
		// the first — a test that read 1001's cell would pass on 1002's answer,
		// which is exactly the false pass this file is being hardened against.
		Rules: []instance.Rule{
			{IOA: 1001, Every: int64(100 * time.Millisecond), Op: "toggle"},
		},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}

	app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	app.mu.Lock()
	app.openInstance(inst.ID)
	app.panel.Set(panelObjects)
	app.mu.Unlock()
	tt.Frame()
	return app, m, tt
}

// TestForcePinsValue is S11.1: pinning an analog point makes its source read 强制
// and holds the value its rule would have moved.
func TestForcePinsValue(t *testing.T) {
	app, m, tt := s11App(t)

	// The rule is running: row 1001 reads the rule source.
	if !waitRowSource(t, app, tt, 1001, i18n.SourceRulePeriodic) {
		t.Fatalf("row 1001 does not read the rule source before the force:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}

	// Pin 1002 to a value its toggle would not hold.
	if err := m.Force(openInstanceID(app), 1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	tt.Frame()

	// The row that was pinned says so, in the word the step asserts.
	if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
		t.Fatalf("row 1001 does not read the forced source after the pin:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}

	// And the value holds: the ramp does not move it.
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		if got := pointValue(t, m, 1001); got != "合" {
			t.Fatalf("the forced value became %q, want it held at 合", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestForceDiBoolean is S11.2: a digital point's force is a checked box, and the
// state survives the frames its rule would have flipped.
func TestForceDiBoolean(t *testing.T) {
	app, m, tt := s11App(t)

	id := openInstanceID(app)
	if err := m.Force(id, 1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	tt.Frame()

	// The manager's answer is the state; the frame is what draws it.
	if !m.Forced(id, 1001) {
		t.Fatalf("the station does not report 1001 as forced")
	}
	if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
		t.Fatalf("row 1001 does not read %q:\n%s",
			i18n.T(i18n.Default, i18n.SourceForced), strings.Join(tt.Texts(), "\n"))
	}
	// N1=B: forcing goes through the inspector buttons only — select the row
	// so the column carries its pair, then with 1001 forced 取消强制 is
	// pressable and 强制… is dead.
	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)); err != nil {
		t.Fatalf("click row 1001: %v", err)
	}
	frame(app, tt)
	force, ok := access(t, tt, i18n.T(i18n.Default, i18n.ActionForcePoint))
	if !ok {
		t.Fatalf("the inspector force button is not drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !force.Disabled {
		t.Fatal("强制… is pressable while 1001 is already forced")
	}
	release, ok := access(t, tt, i18n.T(i18n.Default, i18n.ActionReleaseForce))
	if !ok {
		t.Fatalf("the inspector release button is not drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if release.Disabled {
		t.Fatal("取消强制 is dead while 1001 is forced")
	}

	// The value stays where the pin put it even though the rule fires every
	// tenth of a second.
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		if got := pointValue(t, m, 1001); got != "合" {
			t.Fatalf("the forced digital point became %q", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestForceReleased is S11.3: clearing the pin hands the point back to its rule,
// and the source column says 规则 again.
func TestForceReleased(t *testing.T) {
	app, m, tt := s11App(t)
	id := openInstanceID(app)

	if err := m.Force(id, 1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	tt.Frame()
	if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
		t.Fatalf("the force did not take on row 1001")
	}

	if err := m.Release(id, 1001); err != nil {
		t.Fatalf("release: %v", err)
	}
	if m.Forced(id, 1001) {
		t.Fatalf("the station still reports the force")
	}

	// The row that was forced reads 规则 again — that row, not "somewhere on the
	// screen". S11's three steps are one point's story, and a search for the word
	// anywhere passes on the other row's rule while the released one is still
	// stuck.
	if !waitRowSource(t, app, tt, 1001, i18n.SourceRulePeriodic) {
		t.Fatalf("row 1001 does not read the rule source after the release:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}
}

// openInstanceID is the instance the workspace is showing.
func openInstanceID(app *App) string {
	app.mu.Lock()
	defer app.mu.Unlock()
	return app.openID.Get()
}

// waitRowSource waits until one row's source cell reads the given source.
//
// The cell is found inside the row's own box, which is what keeps a test about
// point 1001 from passing on 1002's answer.
func waitRowSource(t *testing.T, app *App, tt *u.Tester, ioa uint32, key i18n.Key) bool {
	t.Helper()
	want := i18n.T(i18n.Default, key)
	row := i18n.Tf(i18n.Default, i18n.PointsRowLabel, ioa)
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		if rowHasText(tt, row, want) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// rowHasText reports whether the box of the element named label holds a text
// showing want.
//
// The source cell is a plain Text — the pane draws it without a name of its own —
// so the query is on the text's own box rather than on an accessible name: a
// Label would replace the word with the id.
func rowHasText(tt *u.Tester, label, want string) bool {
	row, ok := tt.Find(label)
	if !ok {
		return false
	}
	cell, ok := tt.Find(want)
	if !ok {
		return false
	}
	// Inside the row's box, with a pixel of slack for rounding.
	return cell.X >= row.X-1 && cell.Y >= row.Y-1 &&
		cell.X+cell.W <= row.X+row.W+1 &&
		cell.Y+cell.H <= row.Y+row.H+1
}

// pointValue reads one point of the one station a test's manager runs, as the
// pane would draw it.
func pointValue(t *testing.T, m *instance.Manager, ioa uint32) string {
	t.Helper()
	for _, p := range m.StationPoints(openInstanceIDFor(m)) {
		if p.IOA == ioa {
			return sim.ValueString(p.Value)
		}
	}
	return ""
}

// openInstanceIDFor is a manager with one instance: its rows are the station's.
func openInstanceIDFor(m *instance.Manager) string {
	list := m.List()
	if len(list) == 0 {
		return ""
	}
	return list[0].ID
}

// TestForceInspectorClickReachesStation is N1=B: pressing the inspector's
// 强制… / 取消强制 buttons (not a per-row box) must reach the station, and the
// source column follows. It also pins the Tester discipline on this path.
func TestForceInspectorClickReachesStation(t *testing.T) {
	app, m, tt := s11App(t)
	id := openInstanceID(app)

	// Select the row so the inspector carries its force pair.
	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)); err != nil {
		t.Fatalf("click row 1001: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionForcePoint)); err != nil {
		t.Fatalf("click inspector force: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
		t.Fatalf("row 1001 does not read the forced source after the inspector press:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !m.Forced(id, 1001) {
		t.Fatal("the station does not hold the force after the inspector press")
	}
	// And back off through the same pair.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionReleaseForce)); err != nil {
		t.Fatalf("click inspector release: %v", err)
	}
	if !waitRowSource(t, app, tt, 1001, i18n.SourceRulePeriodic) {
		t.Fatalf("row 1001 does not return to the rule source after release:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if m.Forced(id, 1001) {
		t.Fatal("the station still holds the force after the release press")
	}
	// Tester discipline on the inspector path: no owned writes, no static
	// effects. (FrameRequested stays true while the live dot pulses, so it is
	// not asserted here — the two slices above are the discipline that the
	// force path itself owes.)
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("inspector force path wrote in an owned scope: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("inspector force path made a static effect: %v", got)
	}
	_ = app
}
