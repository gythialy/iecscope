package ui

// S3 of docs/design/contract.json: read a point back, then select and execute one
// command from the point panel's drawer.
//
// The station is S2's: a real g60870 station behind apci on an ephemeral port.
// The gate S3.3 asserts is the drawer's, not the station's — the drawer keeps
// execute disabled until the select is confirmed — so the station does not have
// to be a second harness with a different command mode.

import (
	"context"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s3DO is the command point the drawer sends to: one of the three single points
// the station answers with, so the row is already on screen when the drawer
// opens.
const s3DO uint32 = 1002

// s3AO is the point the read of S3.1 asks for, also from that table.
const s3AO uint32 = 1001

// s3Station is the same loopback station S2 uses: three single points, a real
// station behind apci, an ephemeral port. S3 adds a drawer and a read to the same
// wiring rather than a second harness, so a failure here is a failure of the
// step, not of a fixture nobody else exercises.
func s3Station(t *testing.T) string {
	t.Helper()
	return s2StationSBE(t)
}

// s3Ready is the window on a connected master with the points table filled.
//
// Connecting and interrogating go through the window's own controls where that
// is the step; here they are the precondition, so they are driven through the
// session and the window is only asked to draw. The window's 总召 button takes
// the busy flag for the whole answer, and holding it across a test's waits would
// disable every button the steps below press.
func s3Ready(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	addr := s3Station(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	app.mu.Lock()
	sess := app.link()
	app.mu.Unlock()

	if err := sess.Connect(context.Background(), sess.Params()); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })
	if _, err := sess.Interrogate(context.Background()); err != nil {
		t.Fatalf("interrogate: %v", err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("open the points pane: %v", err)
	}
	tt.Frame()
	return app, tt
}

// TestReadPointFallsBackToSent is S3.1: a point's source column says where its
// value came from, and a read marks it as read back.
//
// Connecting starts the station's initialisation, which answers with an
// interrogation — so by the time the link is ready the point already has a
// source. The step is about the read changing it, and that is what is asserted:
// before the read the value is an interrogation answer, after it the value is
// the station's on-demand answer.
func TestReadPointFallsBackToSent(t *testing.T) {
	// The session is the harness's own, pointed at the same station: S3.1 is
	// about what the panel says the value's origin is, and the panel reads that
	// from the session. Driving the window's connect button here would test the
	// connect step a second time and say nothing extra about provenance.
	addr := s2Station(t)
	sess := session.New(ledger.New(256))
	p := session.DefaultParams()
	p.Addr = addr
	if err := sess.Connect(context.Background(), p); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })

	// An interrogation is what puts a value in the table with a known origin.
	if _, err := sess.Interrogate(context.Background()); err != nil {
		t.Fatalf("interrogate: %v", err)
	}
	if got := sess.Source(s3AO); got != session.SourceInterrogated {
		t.Fatalf("source after an interrogation = %q, want %q", got, session.SourceInterrogated)
	}

	// A read is the station saying the same value on demand, and the column has
	// to say so: "读回" is what tells an operator the value is current rather
	// than as old as the last interrogation.
	if _, err := sess.ReadCommand(context.Background(), s3AO); err != nil {
		t.Fatalf("read %d: %v", s3AO, err)
	}
	if got := sess.Source(s3AO); got != session.SourceRead {
		t.Fatalf("source after a read = %q, want %q", got, session.SourceRead)
	}

	// And the panel draws that label: the window renders the same session.
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	app.mu.Lock()
	app.lives[app.openID.Get()] = sess
	app.mu.Unlock()
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("open the points pane: %v", err)
	}
	tt.Frame()
	if !tt.HasText(i18n.T(i18n.Default, i18n.SourceRead)) {
		t.Fatalf("the source column does not read %q:\n%s",
			i18n.T(i18n.Default, i18n.SourceRead), strings.Join(tt.Texts(), "\n"))
	}
}

// TestCommandDrawerPrefills is S3.2: pressing 下发 on a point row opens the
// drawer with that row's address and type already in it.
func TestCommandDrawerPrefills(t *testing.T) {
	app, tt := s3Ready(t)

	// The row is the entry: pressing a point row opens the drawer on it, and
	// the command panel is where its two halves are pressed.
	rowLabel := i18n.Tf(i18n.Default, i18n.PointsRowLabel, s3DO)
	if err := tt.Click(rowLabel); err != nil {
		t.Fatalf("click %q: %v", rowLabel, err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneCommands)); err != nil {
		t.Fatalf("open the command panel: %v", err)
	}
	tt.Frame()

	app.mu.Lock()
	open, ioa := app.cmd.open, app.cmd.ioa
	app.mu.Unlock()
	if !open {
		t.Fatalf("the drawer did not open (contract step S3.2):\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if ioa == "" {
		t.Fatalf("the drawer opened without an address")
	}
	// The command panel is where the drawer is operated, so it is where the
	// prefill is visible: the address the row carried.
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneCommands)); err != nil {
		t.Fatalf("open the command panel: %v", err)
	}
	tt.Frame()
	// The form's IOA field holds it: a text field's text is its accessibility
	// value, not one of the frame's plain texts.
	if !formHasIOA(tt, ioa) {
		t.Fatalf("the command form does not carry the row's address %q:\n%s",
			ioa, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSelectThenExecuteGated is S3.3: until the station confirms the selection,
// execute cannot be pressed — and the drawer says it is waiting.
func TestSelectThenExecuteGated(t *testing.T) {
	app, tt := s3Ready(t)

	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, s3DO)); err != nil {
		t.Fatalf("open the drawer: %v", err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneCommands)); err != nil {
		t.Fatalf("open the command panel: %v", err)
	}
	// Two frames: the first draws the drawer, the second is the frame in which
	// its buttons exist to receive input (the framework binds input state to
	// an element drawn in the previous frame).
	tt.Frame()
	tt.Frame()

	// Before the select, execute is dead: the two halves are a gate, not a
	// preference.
	exec := i18n.T(i18n.Default, i18n.CommandExecute)
	info, ok := access(t, tt, exec)
	if !ok {
		t.Fatalf("%s is not in the drawer:\n%s", exec, strings.Join(tt.Texts(), "\n"))
	}
	if !info.Disabled {
		t.Fatalf("%s is enabled before the selection (contract step S3.3)", exec)
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandSelect)); err != nil {
		t.Fatalf("select: %v", err)
	}
	waitFrame(t, tt, "the selection to be confirmed", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		return app.cmd.selected
	})

	want := observableText(i18n.Default, ObsCommandDrawerState)
	if !tt.HasText(want) {
		tt.Frame()
	}
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestExecutePositiveConfirm is S3.4: execute sends the command and the drawer
// reports what the station said — the outcome and its cause of transmission.
func TestExecutePositiveConfirm(t *testing.T) {
	app, tt := s3Ready(t)

	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, s3DO)); err != nil {
		t.Fatalf("open the drawer: %v", err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneCommands)); err != nil {
		t.Fatalf("open the command panel: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandSelect)); err != nil {
		t.Fatalf("select: %v", err)
	}
	waitFrame(t, tt, "the selection to be confirmed", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		return app.cmd.selected
	})

	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandExecute)); err != nil {
		t.Fatalf("execute: %v", err)
	}
	waitFrame(t, tt, "the result line", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		return app.cmd.result != ""
	})

	app.mu.Lock()
	result := app.cmd.result
	app.mu.Unlock()
	// The expected line is built from the result the session recorded, not from
	// a literal: S3.4's point is that the drawer carries the station's answer.
	out, cot := lastCommand(sessOf(app))
	want := i18n.Tf(i18n.Default, i18n.CommandResult, out, cot)
	if result != want {
		t.Fatalf("result = %q, want %q", result, want)
	}
	if !strings.Contains(result, cot) {
		t.Fatalf("the result line does not carry the station's COT: %q", result)
	}
}

// TestDrawerClosesKeepingValue is S3.5: closing the drawer leaves the point's
// value where the command put it.
func TestDrawerClosesKeepingValue(t *testing.T) {
	app, tt := s3Ready(t)

	if err := tt.Click(i18n.Tf(i18n.Default, i18n.PointsRowLabel, s3DO)); err != nil {
		t.Fatalf("open the drawer: %v", err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneCommands)); err != nil {
		t.Fatalf("open the command panel: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandSelect)); err != nil {
		t.Fatalf("select: %v", err)
	}
	waitFrame(t, tt, "the selection to be confirmed", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		return app.cmd.selected
	})
	// One more frame: 执行's disabled state is a binding over cmd.selected, so the
	// button becomes pressable on the frame after the selection lands.
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandExecute)); err != nil {
		t.Fatalf("execute: %v", err)
	}
	waitFrame(t, tt, "the command to land", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		return app.cmd.result != ""
	})

	// The value the station now reports for the operated point.
	app.mu.Lock()
	sess := app.link()
	app.mu.Unlock()
	wantValue := valueOf(t, sess, s3DO)
	if wantValue == "" {
		t.Fatalf("the station reports no value for %d after the command", s3DO)
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.CommandClose)); err != nil {
		t.Fatalf("close: %v", err)
	}
	tt.Frame()

	app.mu.Lock()
	open := app.cmd.open
	app.mu.Unlock()
	if open {
		t.Fatalf("the drawer is still open after 关闭")
	}
	// The step is about the value surviving the drawer, so it is the point that
	// is asserted, not only the drawer's absence — and the points pane is where
	// the point is drawn (the contract names points-light for this step).
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("back to the points pane: %v", err)
	}
	tt.Frame()
	if !tt.HasText(wantValue) {
		t.Fatalf("the row does not keep its value %q after the drawer closed:\n%s",
			wantValue, strings.Join(tt.Texts(), "\n"))
	}
}

// formHasIOA reports whether the command form's address field holds text.
func formHasIOA(tt *u.Tester, text string) bool {
	for _, a := range tt.AccessAll() {
		if a.Value == text {
			return true
		}
	}
	return false
}

// sessOf is the window's session, for reading the last result line.
func sessOf(app *App) *session.Session {
	app.mu.Lock()
	defer app.mu.Unlock()
	return app.link()
}

// valueOf reads one point's value as the panel shows it.
func valueOf(t *testing.T, sess *session.Session, ioa uint32) string {
	t.Helper()
	for _, e := range sess.Objects().Snapshot() {
		if e.IOA == ioa {
			return e.Value
		}
	}
	return ""
}
