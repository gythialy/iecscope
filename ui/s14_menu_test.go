package ui

// S14.30–S14.32 — the last three gaps of the rail: the row's menu opened with
// the keys, the 展开其余 N 个连接… line a station past connRowsShown draws, and
// the library's door at the rail's foot.
//
// S14.30 is the keyboard's way into the menu S14.5 already draws: Shift+F10 and
// the ContextMenu key open that same popup on the row that has the focus, and
// the menu's own ↑↓ / Enter / Esc walk it — mygo's ContextMenuBase brings those
// with it, so the step asserts them rather than a second menu being written.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// s14MenuFocused is the menu item the keyboard is on: the item the popup put
// the focus on, read by its own word. A menu item draws a Text of the same
// words inside it, so the role is what tells the item from its text.
func s14MenuFocused(tt *u.Tester) string {
	for _, ai := range tt.AccessAll() {
		if ai.Focused && ai.Role == u.RoleMenuItem {
			return ai.Name
		}
	}
	return ""
}

// TestSidebarRowContextMenuOpensFromKeyboard is S14.30: Shift+F10 or the
// ContextMenu key on the focused row opens that row's menu — the same popup a
// right click opens — and ↑↓ walk it, Enter runs the chosen item, Esc closes it
// and puts the focus back on the row.
func TestSidebarRowContextMenuOpensFromKeyboard(t *testing.T) {
	a, tt := s14TreeApp(t, 1)
	inst := a.instanceListCell().Peek()[0]
	open := a.sidebarMenu(instanceMenuKey(inst.ID))

	if !a.focusSidebarRow(inst.ID) {
		t.Fatal("the rail has no handle for the row")
	}
	tt.Frame()
	if open.Peek() {
		t.Fatal("the menu is open before any key asked for it")
	}

	tt.Key(u.Shift, u.KeyF10)
	tt.Frame()
	if !open.Peek() {
		t.Fatalf("Shift+F10 did not open the row's menu:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !shown(tt, ObsSidebarRowContextMenu) {
		t.Fatalf("the menu reports open but nothing is drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// The menu opens on its first item, and ↓ walks to the next one.
	first := i18n.T(i18n.Default, i18n.ActionOpenInstance)
	if got := s14MenuFocused(tt); got != first {
		t.Fatalf("the menu opened with %q focused, want %q", got, first)
	}
	tt.Key(0, u.KeyDown)
	tt.Frame()
	second := instanceActionLabel(i18n.Default, inst)
	if got := s14MenuFocused(tt); got != second {
		t.Fatalf("Down focused %q, want %q", got, second)
	}
	tt.Key(0, u.KeyUp)
	tt.Frame()
	if got := s14MenuFocused(tt); got != first {
		t.Fatalf("Up focused %q, want %q", got, first)
	}

	// Esc closes the menu and gives the focus back to the row that opened it.
	tt.Key(0, u.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Esc left the menu open")
	}
	if !rowFocused(tt, inst.Spec.Name) {
		t.Fatalf("Esc did not put the focus back on the row:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// And the ContextMenu key opens the same menu, where Enter runs the item.
	tt.Key(0, u.KeyContextMenu)
	tt.Frame()
	if !open.Peek() {
		t.Fatal("the ContextMenu key did not open the row's menu")
	}
	tt.Key(0, u.KeyEnter)
	tt.Frame()
	if open.Peek() {
		t.Fatal("Enter did not run the item the menu opened on")
	}
}

// TestSidebarFoldLineCountsPastTheThreshold is S14.31: a station with eight
// links draws connRowsShown of them and one line that states the rest — 5, the
// count geometry.connRowsShown leaves over. A station at the threshold draws no
// such line at all.
func TestSidebarFoldLineCountsPastTheThreshold(t *testing.T) {
	// Eight masters: three rows drawn, five counted by the fold line.
	_, tt := s14TreeApp(t, 1, 8)
	want := i18n.Tf(i18n.Default, i18n.SidebarMasterMore, 8-connRowsShown)
	if want != "展开其余 5 个连接…" {
		t.Fatalf("the fixture's line reads %q, want the contract's 展开其余 5 个连接…", want)
	}
	line, ok := s14Described(tt, ObsSidebarRowFoldMore)
	if !ok {
		t.Fatalf("the fold line is not in the rail:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if line.Name != want {
		t.Fatalf("the fold line reads %q, want %q", line.Name, want)
	}
	if line.Bounds.X >= sidebarWidth {
		t.Fatalf("the fold line is drawn at x=%.0f, outside the rail", line.Bounds.X)
	}

	// At the threshold there is nothing to fold: the line does not exist.
	_, at := s14TreeApp(t, 1, connRowsShown)
	if _, ok := s14Described(at, ObsSidebarRowFoldMore); ok {
		t.Fatalf("%d links still draw the fold line:\n%s", connRowsShown, strings.Join(at.Texts(), "\n"))
	}
}

// TestSidebarAssetsEntryOpensLibrary is S14.32: the rail's foot holds the
// library's door (list.assets), and pressing it leaves the workspace for the
// library screen — its own screen, with its own 新建数据集.
func TestSidebarAssetsEntryOpensLibrary(t *testing.T) {
	a, tt := s14TreeApp(t, 1)

	entry, ok := s14Described(tt, ObsActionAssets)
	if !ok {
		t.Fatalf("the rail draws no library entry:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if entry.Bounds.X >= sidebarWidth {
		t.Fatalf("the library entry is at x=%.0f, outside the rail", entry.Bounds.X)
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.PageAssets)); err != nil {
		t.Fatalf("press the library entry: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	if got := state(a, func() screen { return a.screen.Get() }); got != screenAssets {
		t.Fatalf("the window shows screen %v, want the library", got)
	}
	if _, ok := tt.AccessByRole(u.RoleButton, observableText(i18n.Default, ObsAssetsNew)); !ok {
		t.Fatalf("the library screen draws no 新建数据集:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
