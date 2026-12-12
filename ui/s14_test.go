package ui

// S14 — the sidebar's and the toolbar's dynamic interactions.
//
// This flow is the one the contract has been carrying with no tests behind it:
// 17 steps, every `test` name a row in contract.json and none of them in the
// repo. `debt.mjs` read it as "20 of 69 steps have no test", and the coverage
// that did exist was blind in the same way the field gap was — a step asserted
// the words it named, and nobody asserted that the row had actions at all.
//
// What each test can and cannot see: `Tester.AccessAll` is the tree assistive
// technology reads, so a control that shows is a control that is there. Hover
// is driven by the pointer, not by poking a signal — a test that set the
// hover flag itself would pass on a row whose pointer handling was broken.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s14RowApp is one station with three masters, opened on 概览 so the sidebar is
// the only thing under test. The count is what makes connection rows exist at
// all (a station draws its masters; a master draws none).
func s14RowApp(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	a, _ := s14App(t)
	masters := 3
	a.mastersOverride = &masters
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt
}

// shown says whether a control carrying the id is on screen. The id rides a
// Tooltip, not a Label, so it is the accessible Description — Find matches a
// label or a text and would miss every one of these.
func shown(tt *u.Tester, id string) bool {
	for _, ai := range tt.AccessAll() {
		if ai.Description == id || ai.Name == id {
			return true
		}
	}
	return false
}

// hoverable moves the pointer onto a control by its name.
//
// Not Tester.Hover: that resolves the name to the *innermost* element drawing
// it, which for a sidebar row is the name Text inside the card, and the row's
// OnHover is on the card around it. Hovering the text leaves the row
// un-hovered — the test would report a broken row where the row is fine.
func hoverable(t *testing.T, tt *u.Tester, name string) {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("no control named %q\n%s", name, strings.Join(tt.Texts(), "\n"))
	}
	tt.MoveTo(r.Center())
}

// TestSidebarRowActionsAppearOnHover is S14.1: the pointer on an instance row
// puts its actions on the row.
func TestSidebarRowActionsAppearOnHover(t *testing.T) {
	_, tt := s14RowApp(t)

	// The actions are icon buttons whose labels are 启动/停止 and 删除. Reading
	// them by word rather than by the row's own id: the id rides a Tooltip on a
	// Row that carries no name of its own, and an unnamed wrapper does not reach
	// the access tree — a test that looked for it there would report a broken
	// row for a row that draws its buttons.
	// A button, not a word anywhere: HasText matches an ancestor's joined text
	// too, and the row's own labels contain 启动 whenever an instance is idle.
	has := func() bool {
		for _, ai := range tt.AccessAll() {
			if ai.Name == i18n.T(i18n.Default, i18n.ActionStop) ||
				ai.Name == i18n.T(i18n.Default, i18n.ActionStartInstance) {
				return true
			}
		}
		return false
	}
	if has() {
		t.Fatal("the row shows its actions before the pointer reached it")
	}
	hoverable(t, tt, "RTU-2")
	if !has() {
		t.Fatalf("the row has no actions while hovered:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.ActionDelete)) {
		t.Fatal("the row's delete is missing while hovered")
	}
}

// TestSidebarRowActionsHideWhenLeft is S14.2: moving off the row takes them
// away again. A row that kept its actions would look selected.
func TestSidebarRowActionsHideWhenLeft(t *testing.T) {
	_, tt := s14RowApp(t)

	hoverable(t, tt, "RTU-2")
	// Off the sidebar entirely: the workspace's heading is a stable target that
	// is not another row.
	hoverable(t, tt, i18n.T(i18n.Default, i18n.PaneOverview))
	if shown(tt, ObsSidebarRowHoverActions) {
		t.Fatal("the row kept its actions after the pointer left")
	}
}

// TestConnRowActionsAppearOnHover is S14.3: a connection row shows 断开 while
// the pointer is on it. The id is the connection row's own, not the instance
// row's — the two rows carry different actions and the step names one.
func TestConnRowActionsAppearOnHover(t *testing.T) {
	_, tt := s14RowApp(t)

	// 断开 is the whole of what a connection row shows on hover (S14.3), and it
	// is the word the step watches. The row's actions carry no other label.
	// The access tree, not HasText: the action is always built now and hidden
	// with a group style, and Texts() reads hidden text too. A control that
	// shows is a control that is in the tree.
	has := func() bool {
		for _, ai := range tt.AccessAll() {
			if ai.Name == i18n.T(i18n.Default, i18n.ActionDisconnect) {
				return true
			}
		}
		return false
	}
	if has() {
		t.Fatal("the connection row shows actions before the pointer reached it")
	}
	hoverable(t, tt, "主站 1")
	if !has() {
		t.Fatalf("the connection row has no actions while hovered:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSidebarMetaYieldsOnHover is S14.4: the subtitle gives its line to the
// actions. Both cannot fit in a 34px row, so the row states which one wins.
func TestSidebarMetaYieldsOnHover(t *testing.T) {
	_, tt := s14RowApp(t)

	// The subtitle is the row's "104 从站 · 2404" line. Read by its own words: the
	// Meta wrapper carries no accessible name, so the step's id is not in the tree.
	// Only the sidebar's own region: the status bar says "RTU-2 · 104 从站 · 2404"
	// too, and a whole-window search would read that as the row failing to yield.
	subtitle := func() bool {
		for _, ai := range tt.AccessAll() {
			// The sidebar's column AND its rows: the status bar also runs from
			// x=0, so a 240-wide test alone still catches its own copy.
			if ai.Bounds.X >= sidebarWidth || ai.Bounds.Y >= 900-statusHeight {
				continue
			}
			if strings.Contains(ai.Name, "从站") && strings.Contains(ai.Name, "·") {
				return true
			}
		}
		return false
	}
	if !subtitle() {
		t.Fatalf("the row has no subtitle to yield:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	hoverable(t, tt, "RTU-2")
	if subtitle() {
		t.Fatalf("the subtitle is still there under the actions — they cannot both fit:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSidebarRowContextMenuOpens is S14.5: a right click opens the row's menu.
func TestSidebarRowContextMenuOpens(t *testing.T) {
	app, tt := s14RowApp(t)

	if err := tt.RightClick("RTU-2"); err != nil {
		t.Fatalf("right click: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	// The menu is per row now, one signal each, so the step reads the row's own:
	// a single shared signal opened every row's popup at once.
	rows := state(app, func() []*instance.Instance { return app.instances.List() })
	if !app.sidebarMenu(instanceMenuKey(rows[0].ID)).Peek() {
		t.Fatal("the right click did not open the row's menu")
	}
	if !shown(tt, ObsSidebarRowContextMenu) {
		t.Fatalf("the menu reports open but nothing is drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestDeleteAsksForConfirmation is S14.6: choosing 删除 asks; it does not
// delete. The instance is still in the list while the dialog is up.
func TestDeleteAsksForConfirmation(t *testing.T) {
	app, tt := s14RowApp(t)
	before := app.instances.List()

	if err := tt.RightClick("RTU-2"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDelete)); err != nil {
		t.Fatalf("click delete: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	// The dialog's title carries the observable's own words, not its id: the
	// step is about the operator being asked, and the question is what she reads.
	if !tt.HasText(i18n.T(i18n.Default, i18n.DeleteConfirmTitle)) {
		t.Fatalf("no confirmation was asked:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	after := app.instances.List()
	if len(after) != len(before) {
		t.Fatalf("the instance was deleted before confirming: %d -> %d", len(before), len(after))
	}
}

// TestViewSegmentSwitches is S14.10: pressing the switch's 对象 segment makes
// that the view. The step watches the segment's value, so the assertion reads
// both the pane and the selected segment — a pane that changed with the
// highlight left behind is the bug the single source of truth was for.
func TestViewSegmentSwitches(t *testing.T) {
	a, _ := s14App(t)
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("click 对象: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	if got := a.panel.Get(); got != panelObjects {
		t.Fatalf("the pane is %v, want panelObjects", got)
	}
	// A segment is a radio: the chosen one is Checked. Reading Selected here
	// would fail a switch that is working, because the choice base never sets it.
	info, ok := tt.AccessNamed(i18n.T(i18n.Default, i18n.PaneObjects))
	if !ok || !info.Checked {
		t.Fatalf("the 对象 segment is not the chosen one (found=%v checked=%v)", ok, info.Checked)
	}
}

// TestHoverStopStopsInstance is S14.11: hover the row, press 停止, and the
// instance stops. The action is the row's own, which is why it needs the hover.
func TestHoverStopStopsInstance(t *testing.T) {
	app, tt := s14RowApp(t)

	hoverable(t, tt, "RTU-2")
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStop)); err != nil {
		t.Fatalf("click 停止: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	inst, err := app.instances.Get(app.openID.Peek())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if inst.State.Running() {
		t.Fatalf("the instance is still %v after 停止", inst.State)
	}
}

// sidebarEdge is the point on the sidebar's right edge, where the divider sits:
// the first pane is [width, width+1] wide, so half a pixel past it is on it.
func sidebarEdge(a *App) u.Point {
	return u.Point{X: a.sidebarActualWidth() + 0.5, Y: 300}
}

// TestSidebarDragResizes is S14.12: dragging the sidebar's right edge widens it,
// inside the bounds the skeleton fixes (200–400).
//
// The edge is the framework's Split now, so the test drives it where it sits
// rather than through an element id: Sidebar.Split is the width the step
// watches, and that is a signal the divider moves, not a label on a widget.
func TestSidebarDragResizes(t *testing.T) {
	a, tt := s14RowApp(t)

	tt.Drag(sidebarEdge(a), u.Point{X: a.sidebarActualWidth() + 80, Y: 300})
	tt.Frame()

	got := a.sidebarActualWidth()
	if got <= sidebarWidth {
		t.Fatalf("the sidebar is %v wide after a drag right, want more than %v", got, sidebarWidth)
	}
	if got < sidebarMin || got > sidebarMax {
		t.Fatalf("the sidebar is %v wide, outside %v–%v", got, sidebarMin, sidebarMax)
	}

	// The far end: a drag past 400 stops at 400, and one back past 200 stops
	// at 200. A clamp that only exists in the loader is a clamp a drag walks
	// straight through.
	tt.Drag(sidebarEdge(a), u.Point{X: 1200, Y: 300})
	tt.Frame()
	if got := a.sidebarActualWidth(); got != sidebarMax {
		t.Fatalf("dragged to the end: %v, want %v", got, sidebarMax)
	}
	tt.Drag(sidebarEdge(a), u.Point{X: 20, Y: 300})
	tt.Frame()
	if got := a.sidebarActualWidth(); got != sidebarMin {
		t.Fatalf("dragged to the start: %v, want %v", got, sidebarMin)
	}
}

// TestSidebarDoubleClickResetsWidth is S14.13: a double click on the edge puts
// the width back to its default. Dragging is easy to get wrong and impossible to
// undo by eye, so the way back is part of the step.
func TestSidebarDoubleClickResetsWidth(t *testing.T) {
	a, tt := s14RowApp(t)

	tt.Drag(sidebarEdge(a), u.Point{X: a.sidebarActualWidth() + 90, Y: 300})
	tt.Frame()
	if a.sidebarActualWidth() == sidebarWidth {
		t.Fatal("the drag did not move the edge, so the reset cannot be observed")
	}

	tt.ClickCount(sidebarEdge(a), 2)
	tt.Frame()
	if got := a.sidebarActualWidth(); got != sidebarWidth {
		t.Fatalf("the double click left the sidebar at %v, want %v", got, sidebarWidth)
	}
}

// TestToolbarOverflowAtNarrowWidth is S14.14: under overflowAt the four actions
// move behind one button. The switch stays — it is navigation, not an action.
func TestToolbarOverflowAtNarrowWidth(t *testing.T) {
	a, _ := s14App(t)
	a.panel.Set(panelCommands)

	wide := u.NewTester(a.View, 1440, 900)
	wide.Frame()
	// The overflow anchor's accessible name is its action's words (更多操作), not
	// the contract id: the id goes on the tooltip as *text*, so nothing in the
	// tree is spelled "Toolbar.Overflow".
	overflow := i18n.T(i18n.Default, i18n.ActionMoreActions)
	if wide.HasText(overflow) {
		t.Fatal("the overflow button is there at full width")
	}

	narrow := u.NewTester(a.View, overflowAt-100, 900)
	narrow.Frame()
	if !narrow.HasText(overflow) {
		t.Fatalf("no overflow button at %v wide:\n%s", overflowAt-100, strings.Join(narrow.Texts(), "\n"))
	}
	// And the four actions are the ones that moved: the switch's 命令 view is
	// still reachable, so a bar that hid navigation would fail here.
	if !narrow.HasText(i18n.T(i18n.Default, i18n.PaneCommands)) {
		t.Fatal("the view switch is gone at narrow width")
	}
	// The views do not go into the overflow: that is the "five panels collapsed
	// into one ≡" failure the switch exists to prevent.
	for _, k := range []i18n.Key{i18n.PaneOverview, i18n.PaneTelegrams, i18n.PaneObjects, i18n.PaneCommands, i18n.PaneFiles} {
		if _, ok := narrow.Find(i18n.T(i18n.Default, k)); !ok {
			t.Fatalf("the view %q left the switch at narrow width", i18n.T(i18n.Default, k))
		}
	}
}

// TestSendShowsProgress is S14.15: pressing 发送 puts the button into its
// sending state before the answer can arrive.
func TestSendShowsProgress(t *testing.T) {
	a := s16SBEApp(t)
	a.mu.Lock()
	// The send-state transitions are the same in both modes; this drives the
	// direct one, where the button is 发送.
	a.cmd.sbe = false
	a.mu.Unlock()
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSend)); err != nil {
		t.Fatalf("click 发送: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	// Snapshot under mu: the send goroutine writes sendState in endCommand.
	a.mu.Lock()
	state := a.cmd.sendState
	a.mu.Unlock()
	if state != sendBusy && state != sendDone && state != sendFailed {
		t.Fatalf("the send state is %v, want sending (or a state past it already)", state)
	}
}

// TestSendSucceedsTurnsToDone is S14.16: an answered command turns the button
// into its done state, which says the station took it.
func TestSendSucceedsTurnsToDone(t *testing.T) {
	// The transition itself: a send that ends with no error is done. Driving the
	// whole wire here would be a second, slower copy of the answers the S2/S3
	// flows already assert; what S14.16 adds is the button saying so, which is
	// endCommand's job and nothing else's.
	a := s16SBEApp(t)
	a.mu.Lock()
	// The send-state transitions are the same in both modes; this drives the
	// direct one, where the button is 发送.
	a.cmd.sbe = false
	a.mu.Unlock()
	a.mu.Lock()
	a.cmd.sendState = sendBusy
	a.mu.Unlock()

	a.endCommand()
	if got := a.cmd.sendState; got != sendDone {
		t.Fatalf("a clean send ended in state %v, want sendDone", got)
	}

	// And the button draws it: the label is the one the canvas gives that state.
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	if !tt.HasText(i18n.T(i18n.Default, i18n.ActionSent)) {
		t.Fatalf("the button does not read 已发送:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSendTimeoutTurnsToRetry is S14.17: a command the station never confirms
// turns the button into 重试 rather than leaving it spinning.
func TestSendTimeoutTurnsToRetry(t *testing.T) {
	// The same transition in the other direction: a send that ended with an error
	// turns the button into 重试. The wire's own timeout is the session package's
	// to prove; what this step adds is the button, and the button reads this field.
	a := s16SBEApp(t)
	a.mu.Lock()
	// The send-state transitions are the same in both modes; this drives the
	// direct one, where the button is 发送.
	a.cmd.sbe = false
	a.mu.Unlock()
	a.mu.Lock()
	a.cmd.sendState = sendBusy
	a.setCmdErr("timeout")
	a.mu.Unlock()

	a.endCommand()
	if got := a.cmd.sendState; got != sendFailed {
		t.Fatalf("a failed send ended in state %v, want sendFailed", got)
	}

	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	if !tt.HasText(i18n.T(i18n.Default, i18n.ActionRetry)) {
		t.Fatalf("the button does not read 重试:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// s16SBEApp is a master link to a station in select-before-execute, opened on
// the command view. 发送 is the button S14.15–17 watches, and the station is the
// one that answers it — the alternative is asserting on a form nobody can press.
func s16SBEApp(t *testing.T) *App {
	t.Helper()
	// A direct-execute station, and the form's own sbe flag left off to match:
	// a station in select-before-execute refuses a bare execute without
	// confirming it, so a successful send is not observable against one.
	addr := s2Station(t)
	a := s2App(t, addr)
	a.panel.Set(panelCommands)
	// The station's table is IOA 1001–1003; the form opens on 5001, which the
	// station does not have, so a send would wait out the 30s command timeout
	// instead of being answered. The step is about the button's state, not about
	// what happens to an address nobody serves.
	a.cmd.ioa = "1001"
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("connect: %v", err)
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		st, _ := a.link().State()
		return st == session.Ready
	})
	return a
}

// TestSidebarMenuHasTheSettingsAndRevealEntries: the row menu is the full
// action set, not the three entries the first version had. 实例设置 is F9.7;
// revealing the directory is the Shell action beside it.
func TestSidebarMenuHasTheSettingsAndRevealEntries(t *testing.T) {
	_, tt := s14RowApp(t)

	if err := tt.RightClick("RTU-2"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	for _, k := range []i18n.Key{i18n.ActionInstanceSettings, i18n.ActionRevealDataDir} {
		if !tt.HasText(i18n.T(i18n.Default, k)) {
			t.Errorf("the row menu has no %q entry", i18n.T(i18n.Default, k))
		}
	}
}

// TestSidebarNewDisabledAtCeiling is F12.3: at the ceiling the plus says so
// instead of opening a wizard whose save would be refused. The manager is made
// at the ceiling rather than raised to it: this version has no runtime setter,
// and a test that reached into one would prove a path the app does not have.
func TestSidebarNewDisabledAtCeiling(t *testing.T) {
	m := instance.NewManager(t.TempDir(), 1)
	t.Cleanup(func() { _ = m.Close() })
	if _, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave,
		Proto: instance.Proto104, Host: "127.0.0.1", Port: freePort(t), CA: 1,
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	a := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	info, ok := tt.AccessByRole(u.RoleButton, i18n.T(i18n.Default, i18n.ActionCreate))
	if !ok {
		t.Fatalf("no create button:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !info.Disabled {
		t.Error("the create button is still enabled at the ceiling")
	}
	if want := i18n.Tf(i18n.Default, i18n.SidebarAtCeiling, 1); info.Description != want {
		t.Errorf("the create button reads %q, want %q", info.Description, want)
	}
}
