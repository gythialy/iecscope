package ui

// S14.18–S14.22 — the rail's tree behaviour: the keyboard walking it, a
// station's twist folding its links, the fold remembered across a restart, the
// empty rail, and the open row scrolled into sight.
//
// Each of these is read through the accessibility tree or the window's own
// state: the focus a row holds, whether the twist says it is expanded, which
// rows the rail drew. A screenshot would show the same things less precisely.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s14TreeApp is a workspace holding n stations, the first of them open. Every
// one is a slave, so every row can carry a link subtree; mastersOverride makes
// those links exist without a wire behind them (connections.go).
func s14TreeApp(t *testing.T, n int, masters ...int) (*App, *u.Tester) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	var first *instance.Instance
	for i := 1; i <= n; i++ {
		inst, err := m.Create(instance.Spec{
			Name: fmt.Sprintf("RTU-%d", i), Role: instance.Slave,
			Proto: instance.Proto104, Host: "127.0.0.1", Port: freePort(t), CA: 1,
		})
		if err != nil {
			t.Fatalf("create the station: %v", err)
		}
		if first == nil {
			first = inst
		}
	}

	a := New(ledger.New(256), session.New(ledger.New(256)), nil, m)
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.mu.Lock()
	a.openID.Set(first.ID)
	a.sessionFor(first)
	a.screen.Set(screenWorkspace)
	a.mu.Unlock()
	a.panel.Set(panelOverview)
	if len(masters) > 0 {
		links := masters[0]
		a.mastersOverride = &links
	}

	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt
}

// rowFocused reports whether the rail's row for a station holds the keyboard
// focus. A row is a group whose name is the station's, as the access dump of
// the rail reads.
func rowFocused(tt *u.Tester, name string) bool {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Role == u.RoleGroup && ai.Bounds.X < sidebarWidth {
			return ai.Focused
		}
	}
	return false
}

// twistState is the fold control's own state: whether it says the subtree
// shows, and where it is. A station with a subtree draws it; a leaf does not.
func twistState(tt *u.Tester) (expanded, ok bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Description == ObsSidebarRowFold {
			return ai.Expanded, true
		}
	}
	return false, false
}

// TestSidebarKeyboardMovesFocus is S14.18: the arrow keys walk the instance
// rows, Home and End go to the ends, and the focus stays in the rail at either
// end. The links under a station are not in the walk.
func TestSidebarKeyboardMovesFocus(t *testing.T) {
	a, tt := s14TreeApp(t, 3)
	rows := a.instanceListCell().Peek()
	if len(rows) != 3 {
		t.Fatalf("the fixture holds %d rows, want 3", len(rows))
	}

	if !a.focusSidebarRow(rows[0].ID) {
		t.Fatal("the rail has no handle for the first row")
	}
	tt.Frame()
	if !rowFocused(tt, rows[0].Spec.Name) {
		t.Fatalf("the first row did not take the focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	tt.Key(0, u.KeyDown)
	tt.Frame()
	if !rowFocused(tt, rows[1].Spec.Name) {
		t.Fatal("Down did not move the focus to the second row")
	}
	if rowFocused(tt, rows[0].Spec.Name) {
		t.Fatal("the first row kept the focus after Down")
	}

	tt.Key(0, u.KeyEnd)
	tt.Frame()
	if !rowFocused(tt, rows[2].Spec.Name) {
		t.Fatal("End did not go to the last row")
	}
	// One past the end: the key is taken and the focus stays where it is.
	tt.Key(0, u.KeyDown)
	tt.Frame()
	if !rowFocused(tt, rows[2].Spec.Name) {
		t.Fatal("Down at the last row moved the focus out of the list")
	}

	tt.Key(0, u.KeyHome)
	tt.Frame()
	if !rowFocused(tt, rows[0].Spec.Name) {
		t.Fatal("Home did not go back to the first row")
	}
	tt.Key(0, u.KeyUp)
	tt.Frame()
	if !rowFocused(tt, rows[0].Spec.Name) {
		t.Fatal("Up at the first row moved the focus out of the list")
	}
}

// TestSidebarTwistFoldsTheSubtree is S14.19: a station's twist is a control,
// not a glyph — pressing it folds the link subtree and the line that opens the
// rest of the links away, and the twist says so.
func TestSidebarTwistFoldsTheSubtree(t *testing.T) {
	_, tt := s14TreeApp(t, 1, 4)

	// One link past the third, so the "N more" line is on screen too.
	if !inSidebar(tt, "主站 1") {
		t.Fatalf("the station draws no links to fold:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !inSidebar(tt, i18n.Tf(i18n.Default, i18n.SidebarMasterMore, 4-connRowsShown)) {
		t.Fatal("the link list draws no folded line to fold with the subtree")
	}
	if expanded, ok := twistState(tt); !ok || !expanded {
		t.Fatalf("twist present=%v expanded=%v, want a control saying the subtree shows", ok, expanded)
	}

	// The twist is the row's own button, by its accessible name: a press on it
	// folds the subtree instead of opening the instance.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SidebarMasterFold)); err != nil {
		t.Fatalf("press the twist: %v", err)
	}
	tt.Frame()
	if inSidebar(tt, "主站 1") {
		t.Fatal("the folded station still draws its links")
	}
	if inSidebar(tt, i18n.Tf(i18n.Default, i18n.SidebarMasterMore, 4-connRowsShown)) {
		t.Fatal("the folded station still draws the line that opens the rest")
	}
	if expanded, ok := twistState(tt); !ok || expanded {
		t.Fatalf("twist present=%v expanded=%v, want a control saying the subtree is folded", ok, expanded)
	}

	// And back: the twist opens what it closed.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SidebarMasterUnfold)); err != nil {
		t.Fatalf("press the twist again: %v", err)
	}
	tt.Frame()
	if !inSidebar(tt, "主站 1") {
		t.Fatal("the twist did not open the links again")
	}
	if expanded, ok := twistState(tt); !ok || !expanded {
		t.Fatalf("twist present=%v expanded=%v, want the subtree showing again", ok, expanded)
	}
}

// TestSidebarFoldSurvivesARestart is S14.20: the fold is written to the layout
// file once it settles, and the next window opens with the station folded.
func TestSidebarFoldSurvivesARestart(t *testing.T) {
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatalf("open the config store: %v", err)
	}
	m := instance.NewManager(root, instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	inst, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the station: %v", err)
	}

	a := New(ledger.New(64), session.New(ledger.New(64)), sets, m)
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.mu.Lock()
	a.openID.Set(inst.ID)
	a.screen.Set(screenWorkspace)
	a.mu.Unlock()
	a.panel.Set(panelOverview)
	four := 4
	a.mastersOverride = &four
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.SidebarMasterFold)); err != nil {
		t.Fatalf("press the twist: %v", err)
	}
	tt.Frame()
	if inSidebar(tt, "主站 1") {
		t.Fatal("the press did not fold the subtree, so there is nothing to remember")
	}

	// The write is delayed, as the width's is: a press is a whole subtree
	// going away, and the file is written once the rail is left alone.
	tt.Advance(layoutSaveDelay)
	if got := config.LoadLayout(root).CollapsedInstances; len(got) != 1 || got[0] != inst.ID {
		t.Fatalf("layout file holds collapsed=%v, want [%s]", got, inst.ID)
	}

	// The next window opens with the station folded: the file is what it
	// reads, not the map the last window held.
	next := New(ledger.New(64), session.New(ledger.New(64)), sets, m)
	next.lang.Set(i18n.Default)
	next.mu.Lock()
	next.openID.Set(inst.ID)
	next.screen.Set(screenWorkspace)
	next.mu.Unlock()
	next.panel.Set(panelOverview)
	next.mastersOverride = &four
	ntt := u.NewTester(next.View, 1440, 900)
	ntt.Frame()
	if inSidebar(ntt, "主站 1") {
		t.Fatalf("the next window opened unfolded:\n%s", strings.Join(ntt.Texts(), "\n"))
	}
	if expanded, ok := twistState(ntt); !ok || expanded {
		t.Fatalf("twist present=%v expanded=%v, want the fold the file remembers", ok, expanded)
	}
}

// TestSidebarShowsEmptyState is S14.21: a first run has no instances, and the
// rail says so in the list's own words instead of leaving a blank column.
func TestSidebarShowsEmptyState(t *testing.T) {
	a, tt := s14TreeApp(t, 1)
	// The one station goes away: the rail is what is left of an empty list.
	if err := a.instances.Remove(a.instanceListCell().Peek()[0].ID); err != nil {
		t.Fatalf("remove the fixture instance: %v", err)
	}
	a.refreshInstances()
	tt.Frame()
	if len(a.instanceListCell().Peek()) != 0 {
		t.Fatal("the fixture still holds an instance")
	}

	want := i18n.T(i18n.Default, i18n.InstancesEmpty)
	found := false
	for _, ai := range tt.AccessAll() {
		if ai.Name == want && ai.Bounds.X < sidebarWidth && ai.Bounds.H > 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("the empty rail does not say %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	// And nothing to walk: an empty rail has no rows for the keyboard.
	if len(a.sidebarRows) != 0 {
		t.Fatalf("the empty rail kept %d row handles", len(a.sidebarRows))
	}
}

// TestSidebarRevealsTheOpenRow is S14.22: the row of the instance that just
// became the open one is scrolled into sight, so opening a station far down a
// long list is not a selection the operator cannot see.
func TestSidebarRevealsTheOpenRow(t *testing.T) {
	a, tt := s14TreeApp(t, 24, 1)
	rows := a.instanceListCell().Peek()
	last := rows[len(rows)-1]

	// The last row of a list taller than the rail: before it is opened it is
	// below the fold, and it is the open one that puts it on screen.
	if box, ok := rowBounds(tt, last.Spec.Name); ok && box.H > 0 {
		t.Fatalf("the last row is already on screen (%.0fx%.0f), so the reveal proves nothing", box.W, box.H)
	}
	a.mu.Lock()
	a.openID.Set(last.ID)
	a.mu.Unlock()
	tt.Frame()
	tt.Frame()

	box, ok := rowBounds(tt, last.Spec.Name)
	if !ok {
		t.Fatal("the opened row is gone from the rail")
	}
	if box.H <= 0 {
		t.Fatalf("the open row is still scrolled out of sight: %+v", box)
	}
	if box.Y < 0 || box.Y+box.H > 900 {
		t.Fatalf("the open row is off the window: %+v", box)
	}
}

// rowBounds is the drawn box of the rail's row for a station.
func rowBounds(tt *u.Tester, name string) (u.Rect, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Role == u.RoleGroup && ai.Bounds.X < sidebarWidth {
			return ai.Bounds, true
		}
	}
	return u.Rect{}, false
}
