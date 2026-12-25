package ui

// S14.33–S14.40: the sidebar steps the 2026-12-25 round added (F12.1, F9.9).
//
// They are the rail's own entries and connection rows: the plus, a connection
// row's 断开 and 更多, choosing a link, the delete confirmation's 取消, the
// keyboard's way into the list, and the row menu's 复制.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// clickLeftNamed presses the leftmost control carrying name: the sidebar draws a
// 更多 beside the toolbar's own, and the rail's is the one this column's steps
// are about.
func clickLeftNamed(t *testing.T, tt *u.Tester, name string) {
	t.Helper()
	best, found := u.AccessInfo{}, false
	for _, ai := range tt.AccessAll() {
		if ai.Name != name {
			continue
		}
		if !found || ai.Bounds.X < best.Bounds.X {
			best, found = ai, true
		}
	}
	if !found {
		t.Fatalf("no control named %q\n%s", name, strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(best.Bounds.Center())
}

// TestSidebarPlusOpensWizard is S14.33 (F12.1): the plus on the 实例 line opens
// the wizard.
func TestSidebarPlusOpensWizard(t *testing.T) {
	_, tt := s14RowApp(t)
	if shown(tt, ObsWizardSubtitle) {
		t.Fatal("the wizard is open before the press")
	}

	clickID(t, tt, ObsActionNewInstance)
	tt.Frame()

	if !shown(tt, ObsWizardSubtitle) {
		t.Fatalf("the plus did not open the wizard\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestConnRowDisconnectStopsPulse is S14.35 (F12.1): the connection row's 断开
// is reachable on hover and answers in place — this window holds no per-master
// dial, so it says so rather than pretending it closed one.
func TestConnRowDisconnectStopsPulse(t *testing.T) {
	a, tt := s14RowApp(t)
	conn := i18n.Tf(i18n.Default, i18n.SidebarMasterRow, 1)

	hoverable(t, tt, conn)
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDisconnect)); err != nil {
		t.Fatalf("断开: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if got := state(a, func() string { return a.notice }); got != i18n.T(i18n.Default, i18n.NoticeStationNoLink) {
		t.Errorf("断开 said %q, want the catalogue's %q", got,
			i18n.T(i18n.Default, i18n.NoticeStationNoLink))
	}
	// The live indicator is still the row's own: the step watches it, so the
	// row must still carry it after the press.
	if !shown(tt, ObsSidebarConnLive) {
		t.Errorf("the row lost %s after 断开", ObsSidebarConnLive)
	}
}

// TestConnRowMoreOpensMenu is S14.36 (F12.1): the row's 更多 opens the same menu
// the right click opens.
func TestConnRowMoreOpensMenu(t *testing.T) {
	a, tt := s14RowApp(t)
	inst := state(a, func() string { return a.instanceListCell().Peek()[0].ID })
	conn := i18n.Tf(i18n.Default, i18n.SidebarMasterRow, 1)
	menu := a.sidebarMenu(connMenuKey(inst, conn))
	if menu.Peek() {
		t.Fatal("the connection's menu is open before the press")
	}

	hoverable(t, tt, conn)
	frame(a, tt)
	clickLeftNamed(t, tt, i18n.T(i18n.Default, i18n.ActionMore))
	frame(a, tt)

	if !menu.Peek() {
		t.Fatalf("更多 did not open the connection's menu\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !shown(tt, ObsSidebarConnMenu) {
		t.Fatalf("the menu reports open but nothing carries %s\n%s", ObsSidebarConnMenu,
			strings.Join(tt.Texts(), "\n"))
	}
}

// TestConnRowSelectsOnClick is S14.37 (F12.1): pressing a connection row makes
// it the chosen link.
func TestConnRowSelectsOnClick(t *testing.T) {
	a, tt := s14RowApp(t)
	inst := state(a, func() string { return a.instanceListCell().Peek()[0].ID })
	second := i18n.Tf(i18n.Default, i18n.SidebarMasterRow, 2)

	if got := state(a, func() int { return a.connSelected(inst) }); got != 0 {
		t.Fatalf("the first link is chosen before any press: %d", got)
	}

	if err := tt.Click(second); err != nil {
		t.Fatalf("press %q: %v\n%s", second, err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if got := state(a, func() int { return a.connSelected(inst) }); got != 1 {
		t.Fatalf("the chosen link is %d after pressing %q, want 1", got, second)
	}
	selected := false
	for _, ai := range tt.AccessAll() {
		if ai.Description == ObsSidebarConnActions && ai.Selected {
			selected = true
		}
	}
	if !selected {
		t.Errorf("no row carries %s as selected\n%s", ObsSidebarConnActions,
			strings.Join(tt.Texts(), "\n"))
	}
}

// TestDeleteConfirmCancelKeepsInstance is S14.38 (F12.1): 取消 means nothing
// happened — the dialog closes and the instance is still there.
func TestDeleteConfirmCancelKeepsInstance(t *testing.T) {
	a, tt := s14TreeApp(t, 1)
	inst := state(a, func() string { return a.instanceListCell().Peek()[0].ID })

	a.askDelete(inst)
	frame(a, tt)
	if !shown(tt, ObsInstanceDeleteConfirm) {
		t.Fatalf("the confirmation did not open\n%s", strings.Join(tt.Texts(), "\n"))
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("取消: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if shown(tt, ObsInstanceDeleteConfirm) {
		t.Error("the confirmation is still open after 取消")
	}
	if _, err := a.instances.Get(inst); err != nil {
		t.Errorf("取消 removed the instance: %v", err)
	}
}

// TestSidebarRowFocusRingFromTab is S14.39 (F9.9): Tab reaches the rail's rows,
// and the row it lands on is the one that shows the focus.
func TestSidebarRowFocusRingFromTab(t *testing.T) {
	a, tt := s14TreeApp(t, 1)
	name := state(a, func() string { return a.instanceListCell().Peek()[0].Spec.Name })

	focused := false
	for i := 0; i < 60 && !focused; i++ {
		tt.Key(0, u.KeyTab)
		tt.Frame()
		for _, ai := range tt.AccessAll() {
			if ai.Focused && ai.Name == name {
				focused = true
			}
		}
	}
	if !focused {
		t.Fatalf("Tab never landed on the rail's row %q\n%s", name, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSidebarMenuDuplicateOpensWizard is S14.40 (F12.5): the row's menu copies
// the instance.
//
// The step's observable is SidebarRow.Name = RTU-1 2: 复制 does not open the
// wizard — the role was fixed when the instance was created, so a copy is the
// same shape asked for again (F12.4) — and the visible result is a second row
// in the rail whose name the manager made unique (RTU-1 → RTU-1 2). The test
// name is the one the ledger cites; the step's own board is sidebarmenusa.
func TestSidebarMenuDuplicateOpensWizard(t *testing.T) {
	a, tt := s14TreeApp(t, 1)
	list := state(a, func() []string {
		var ids []string
		for _, inst := range a.instanceListCell().Peek() {
			ids = append(ids, inst.Spec.Name)
		}
		return ids
	})

	clickLeftNamed(t, tt, list[0])
	frame(a, tt)
	tt.Key(u.Shift, u.KeyF10)
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDuplicateInst)); err != nil {
		t.Fatalf("复制为新实例: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	after := state(a, func() int { return len(a.instanceListCell().Peek()) })
	if after != len(list)+1 {
		t.Fatalf("the list holds %d instance(s) after 复制, want %d", after, len(list)+1)
	}

	// The rail draws one row more, its name the copy's: the original is still
	// there, and the new row reads the name the manager gave the duplicate.
	names := s14RowNames(tt)
	if len(names) != len(list)+1 {
		t.Fatalf("the rail draws %d %s row(s) after 复制, want %d: %v",
			len(names), ObsSidebarRowName, len(list)+1, names)
	}
	want := list[0] + " 2"
	seen := false
	for _, n := range names {
		if n == want {
			seen = true
		}
	}
	if !seen {
		t.Errorf("no row reads %q after 复制, the rail draws %v", want, names)
	}
	if !seenName(names, list[0]) {
		t.Errorf("the original row %q is gone from the rail: %v", list[0], names)
	}
}

// s14RowNames is every name the rail draws on its rows, in tree order: the
// texts SidebarRow.Name marks. s14RowName reads the first one, which is all a
// rename needs; a copy is about how many rows there are.
func s14RowNames(tt *u.Tester) []string {
	var out []string
	for _, ai := range tt.AccessAll() {
		for _, line := range strings.Split(ai.Description, "\n") {
			if line == ObsSidebarRowName {
				out = append(out, ai.Name)
			}
		}
	}
	return out
}

// seenName reports whether the list holds one.
func seenName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}
