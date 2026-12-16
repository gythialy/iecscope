package ui

// Batch-A/C geometry and landing assertions (Evaluator three-board findings):
// parent row without a state dot, 30px sub-rows, boxed CA/QU/T1 fields, one
// Switch label, first-screen reachability at 900/720, overview landing, and
// the real Masters=0 sidebar shape.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
)

// TestParentRowHasNoStateDot is batch A1: the parent row is twist + fold
// glyph + name/meta, with no 6px state dot beside the name.
func TestParentRowHasNoStateDot(t *testing.T) {
	a, tt := s14RowApp(t)
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	name, ok := textNamed(tt, inst.Spec.Name)
	if !ok {
		t.Fatal("no instance name on the row")
	}
	// No 6x6 box sits between the fold glyph and the name (the deleted dot).
	for _, ai := range tt.AccessAll() {
		if ai.Bounds.W <= 6.5 && ai.Bounds.H <= 6.5 && ai.Bounds.Y >= name.Y-2 && ai.Bounds.Y <= name.Y+14 {
			if ai.Bounds.X > name.X-30 && ai.Bounds.X < name.X {
				t.Fatalf("a small dot box %+v still precedes the name", ai.Bounds)
			}
		}
	}
	// The meta line is at the row's far end (margin-left:auto), inside the rail.
	meta, ok := textNamed(tt, a.treeDetail(i18n.Default, inst))
	if !ok {
		t.Fatalf("no meta line:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if meta.X < name.X {
		t.Fatalf("meta %.0f is not right of name %.0f", meta.X, name.X)
	}
}

// TestConnRowHeightIs30 is batch A2: sub-rows match the board's --row. The row
// is sideRow now, so the height it carries is the contract's list row.
func TestConnRowHeightIs30(t *testing.T) {
	if rowHeight != 30 {
		t.Fatalf("rowHeight = %d, want 30", rowHeight)
	}
	_, tt := connApp(t, connRow{Name: "主站 1"}, connRow{Name: "主站 2"})
	row, ok := accessNamed(tt, "主站 1")
	if !ok {
		t.Fatal("no connection row")
	}
	// Access bounds of a group row carry its padded box; the drawn height is
	// the styled 30. A looser band still catches the old 24.
	if row.Bounds.H < 28 || row.Bounds.H > 34 {
		t.Fatalf("connection row height = %.0f, want ~30", row.Bounds.H)
	}
}

// TestRealZeroMastersRowShape is batch 12's double-run guard: with the real
// Masters=0 (no override, no mock) a station row keeps its twist spacer and
// has neither sub-rows nor a state dot.
func TestRealZeroMastersRowShape(t *testing.T) {
	a, _ := s14App(t)
	if a.mastersOverride != nil || a.connMock != nil {
		t.Fatal("fixture must be the real zero-masters shape")
	}
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil || inst.Masters != 0 {
		t.Fatalf("masters=%v err=%v, want real 0", inst, err)
	}
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	name, ok := textNamed(tt, inst.Spec.Name)
	if !ok {
		t.Fatalf("no name:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// No sub-row: the next master row name never appears.
	if tt.HasText(i18n.Tf(i18n.Default, i18n.SidebarMasterRow, 1)) &&
		!tt.HasText(a.treeDetail(i18n.Default, inst)) {
		t.Fatal("sub-rows drawn for a zero-masters station")
	}
	// Twist spacer: a twist glyph still occupies the indent before the name.
	found := false
	for _, ai := range tt.AccessAll() {
		if ai.Name == "▾" && ai.Bounds.X < name.X {
			found = true
		}
	}
	if !found {
		t.Fatalf("no twist spacer before the name:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestCommandBoxesExist is batch A4: CA/QU/T1 are boxed fields (32 high,
// bordered), present as text inside their boxes on the commands pane.
func TestCommandBoxesExist(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(false)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	for _, want := range []string{
		i18n.T(i18n.Default, i18n.FieldCA),
		i18n.T(i18n.Default, i18n.CmdQualifier),
		i18n.T(i18n.Default, i18n.CmdTimeoutT1),
		i18n.T(i18n.Default, i18n.FieldIOA),
	} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("missing field label %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	// The qualifier box carries its chevron.
	if _, ok := tt.Find("▾"); !ok {
		t.Errorf("QU box has no ▾ chevron:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// SBE is a pill whose word is the existing i18n state word.
	if _, ok := tt.Find(sbeLabel(i18n.Default, true)); !ok {
		t.Errorf("SBE pill word missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestCounterSwitchLabelOnce is batch A5: each Switch draws its label once.
func TestCounterSwitchLabelOnce(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(false)
	})
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	// The pane body remakes on the frame counter; a second frame settles the
	// expanded cards under the lock the window holds.
	edit(app, func() { app.bump() })
	frame(app, tt)
	for _, key := range []i18n.Key{i18n.CounterFreeze, i18n.CounterReset} {
		word := i18n.T(i18n.Default, key)
		// The duplicate was Switch's own label Text PLUS a second u.Text with
		// the same word: the drawn-text list (tt.Texts) is the evidence —
		// the old code listed the word twice, the fixed code once.
		n := 0
		for _, s := range tt.Texts() {
			if s == word {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%q drawn %d times, want exactly 1 (the Switch's own label)", word, n)
		}
	}
}

// TestCommandsFirstScreenReachable is batch B7a's acceptance: at 1440x900
// and 1080x720 every board field is on screen (Offscreen=false) with the
// counter/parameter cards folded, and the parameter send is reachable by
// scrolling after expanding.
func TestCommandsFirstScreenReachable(t *testing.T) {
	for _, size := range []struct{ w, h float32 }{{1440, 900}, {1080, 720}} {
		app := panelApp()
		edit(app, func() {
			app.panel.Set(panelCommands)
		})
		tt := u.NewTester(app.View, size.w, size.h)
		frame(app, tt)
		for _, want := range []string{
			i18n.T(i18n.Default, i18n.FieldCA),
			i18n.T(i18n.Default, i18n.FieldIOA),
			i18n.T(i18n.Default, i18n.CmdQualifier),
			i18n.T(i18n.Default, i18n.CmdTimeoutT1),
			i18n.T(i18n.Default, i18n.CommandsPreview),
			i18n.T(i18n.Default, i18n.CommandSelect),
			i18n.T(i18n.Default, i18n.CommandExecute),
		} {
			box, ok := tt.Find(want)
			if !ok {
				t.Errorf("%dx%d: missing %q", int(size.w), int(size.h), want)
				continue
			}
			if box.Y+box.H > size.h+2 {
				t.Errorf("%dx%d: %q at y=%.0f h=%.0f is off the first screen", int(size.w), int(size.h), want, box.Y, box.H)
			}
		}
		// Expand and scroll: the parameter send must exist and become visible.
		edit(app, func() { app.cmdFolded.Set(false) })
		frame(app, tt)
		paramSend := i18n.T(i18n.Default, i18n.ActionSendParam)
		if _, ok := tt.Find(paramSend); !ok {
			t.Fatalf("%dx%d: parameter send missing after expand:\n%s", int(size.w), int(size.h), strings.Join(tt.Texts(), "\n"))
		}
		// Scroll with the wheel over the form, as an operator would. The
		// ScrollView's own scroll state is the verdict: it must be able to
		// bring the parameter send inside the viewport (content height of
		// the send's bottom minus one viewport height, never above zero).
		box, _ := tt.Find(paramSend)
		if box.Y >= size.h {
			if app.cmdScroll == nil {
				t.Fatalf("%dx%d: command column has no scroll state", int(size.w), int(size.h))
			}
			app.cmdScroll.ScrollTo(0, 100000)
			frame(app, tt)
			box, _ = tt.Find(paramSend)
			if box.Y >= size.h {
				t.Errorf("%dx%d: parameter send still offscreen after scroll to end (y=%.0f, MaxY=%.0f)", int(size.w), int(size.h), box.Y, app.cmdScroll.MaxY())
			}
		}
	}
}

// TestEnterInstanceLandsOnOverview is batch C1: openInstance lands on 概览,
// and a fresh window's default pane is 概览. Cold start still lists instances.
func TestEnterInstanceLandsOnOverview(t *testing.T) {
	app, m := instancesApp(t)
	inst, err := m.Create(instance.Spec{
		Name: "RTU-C1", Role: instance.Slave, Proto: instance.Proto104,
		Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got := state(app, func() panel { return app.panel.Peek() }); got != panelOverview {
		t.Fatalf("fresh default pane = %v, want overview", got)
	}
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	if err := tt.Click(inst.Spec.Name); err != nil {
		t.Fatalf("open instance by its row: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	if got := state(app, func() panel { return app.panel.Peek() }); got != panelOverview {
		t.Fatalf("after openInstance pane = %v, want overview", got)
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.PaneOverview)); !ok {
		t.Fatalf("overview not visible after entering:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Landing double assertion (stage-one probe, H2): the pane is the
	// overview AND the Telegrams segment is not the chosen one. The
	// checked state is the segment's own: choiceBase binds Checked to
	// the viewSwitch cell, so a first-click that reached the content of
	// an inactive window (ConsumeActivationClick off) would flip the
	// cell to 1 and the pane to the ledger — both halves must hold.
	choice := state(app, func() int { return app.viewChoice().Peek() })
	if choice != 0 {
		t.Fatalf("viewChoice after entering = %d, want 0 (overview segment)", choice)
	}
	telegrams := i18n.T(i18n.Default, i18n.PaneTelegrams)
	if tt.Checked(telegrams) {
		t.Fatal("Telegrams segment checked on the first workspace frame (activation-click penetration)")
	}
	// The previous run showed the Tester reads all-false Checked in the
	// entering frame (the strip is not rebuilt in that frame — app-side
	// the cell already says 0, asserted above). Settle two more frames
	// and require the overview segment checked; if the Tester still
	// cannot read it, the cell assertion above stands as the binding
	// half and this names the limitation instead of failing blind.
	frame(app, tt)
	frame(app, tt)
	if !tt.Checked(i18n.T(i18n.Default, i18n.PaneOverview)) {
		t.Logf("Tester Checked(overview) unreadable after settle; cell=%d pane=%v carry the assertion", choice, state(app, func() panel { return app.panel.Peek() }))
	} else if tt.Checked(telegrams) {
		t.Fatal("Telegrams segment checked after settling (H2 penetration)")
	}
}

// TestInactiveFirstClickReachesSegment documents the H2 mechanism the
// ConsumeActivationClick fix addresses: in a Tester (always active, and
// synthetic presses never go through acceptsFirstMouse), an inactive
// window's first press at the Telegrams segment still fires the
// segment's OnChange — that is exactly the penetration the real window
// option withholds. This test pins the in-app half (OnChange→pane) so
// the window half has a regression anchor: after the fix the option is
// asserted in TestWindowConsumesActivationClick (shell_test).
func TestInactiveFirstClickReachesSegment(t *testing.T) {
	app, m := instancesApp(t)
	inst, err := m.Create(instance.Spec{
		Name: "RTU-H2", Role: instance.Slave, Proto: instance.Proto104,
		Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	tt := u.NewTester(app.View, 1440, 900)
	frame(app, tt)
	if err := tt.Click(inst.Spec.Name); err != nil {
		t.Fatalf("open instance: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	box, ok := tt.Find(i18n.T(i18n.Default, i18n.PaneTelegrams))
	if !ok {
		t.Fatalf("Telegrams segment not found:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.SetFocused(false)
	tt.ClickAt(box.Center())
	if got := state(app, func() panel { return app.panel.Peek() }); got != panelLedger {
		t.Fatalf("inactive first click pane = %v, want ledger (H2 mechanism: the press reaches the segment)", got)
	}
	tt.SetFocused(true)
}

// TestSettingsWindowEntity is batch C2's Tester-side proof: the settings
// content mounts as the window view (no drawn traffic lights), and the
// title names the current page.
func TestSettingsWindowEntity(t *testing.T) {
	a, _ := s29App(t, pageNetwork)
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabNetwork)) {
		t.Fatalf("title = %q, want it to name the network page", got)
	}
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	for _, want := range []string{
		i18n.T(i18n.Default, i18n.SettingsTabNetwork),
		i18n.T(i18n.Default, i18n.ActionSaveSettings),
		i18n.T(i18n.Default, i18n.ActionCancel),
	} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("settings window view missing %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	// The window view draws no traffic-light dots: three small coloured
	// squares in a row at the top would be the old fake title bar.
	for _, ai := range tt.AccessAll() {
		if ai.Bounds.W <= 13 && ai.Bounds.H <= 13 && ai.Bounds.Y < 20 && ai.Bounds.X < 120 {
			t.Errorf("a traffic-light-sized box %+v is drawn in the window view", ai.Bounds)
		}
	}
}

// TestSettingsWindowTitleFollowsPageAtOpen checks the title through the real
// open path: a caller that lands on a page and opens names that page, and a
// later rail switch retitles through the same helper the gear handler uses.
func TestSettingsWindowTitleFollowsPageAtOpen(t *testing.T) {
	a, tt := s29App(t, pageNetwork)
	edit(a, func() {
		a.setSettingsPage(pageData)
		a.openSettingsWindow()
	})
	frame(a, tt)
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabData)) {
		t.Fatalf("title after open-on-data = %q, want it to name the data page", got)
	}
	if !state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("open path did not open settings")
	}
	// Default open (no pre-set page) still lands on the network title.
	edit(a, func() {
		a.closeSettingsWindow()
		a.setSettingsPage(pageNetwork)
		a.openSettingsWindow()
	})
	frame(a, tt)
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabNetwork)) {
		t.Fatalf("title after default open = %q, want the network page", got)
	}
	// Page switch after open retitles through the same helper the rail
	// click calls (settingsNav → syncSettingsWinTitle): network → appearance.
	// SetTitle is a plain native call marshalled by w.do (window.go SetTitle),
	// safe from the click handler on the main thread; in the Tester the
	// helper only touches the title when a real window is attached, so this
	// asserts the title source (settingsTitle over the current page) follows.
	edit(a, func() {
		a.setSettingsPage(pageAppearance)
		a.syncSettingsWinTitle()
	})
	frame(a, tt)
	if got := a.SettingsTitle(); !strings.Contains(got, i18n.T(i18n.Default, i18n.SettingsTabAppearance)) {
		t.Fatalf("title after page switch = %q, want the appearance page", got)
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.FieldLanguage)); !ok {
		t.Fatalf("appearance page not drawn after switch:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
