package ui

// S31 of docs/design/contract.json: the frame itself — the topbar's three
// entries, the breadcrumb, the read-only status bar, and the minimum width
// (F9.1, F9.2, F9.3, F9.9).
//
// Each test drives the control an operator drives and reads the observable the
// step names, through the access tree: an id is an identifier two sides spell
// the same way, so it is looked up by Description and never by the words drawn
// on screen.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// s31App is the main frame: one station with three masters, opened on the
// workspace, drawn in the default language. w and h are the window's, so the
// 1080×720 floor is the same fixture as the 1440 one.
func s31App(t *testing.T, w, h float32) (*App, *u.Tester) {
	t.Helper()
	a, _ := s14App(t)
	masters := 3
	a.mu.Lock()
	a.lang.Set(i18n.Default)
	a.mastersOverride = &masters
	a.panel.Set(panelOverview)
	if list := a.instances.List(); len(list) > 0 {
		a.openID.Set(list[0].ID)
	}
	a.screen.Set(screenWorkspace)
	a.mu.Unlock()
	tt := u.NewTester(a.View, w, h)
	frame(a, tt)
	return a, tt
}

// clickID presses the centre of the element carrying id. A step finds its
// control by the id the contract gave it, which is what this does.
func clickID(t *testing.T, tt *u.Tester, id string) {
	t.Helper()
	info, ok := accessByDescription(t, tt, id)
	if !ok {
		t.Fatalf("no element carries %s\n%s", id, strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(info.Bounds.Center())
}

// TestTopbarThemeTogglesMode is S31.1 (F9.1): the topbar's theme button commits
// the mode it names, and App.Theme reads that mode.
func TestTopbarThemeTogglesMode(t *testing.T) {
	a, tt := s31App(t, 1440, 900)

	btn, ok := accessByDescription(t, tt, ObsAppTheme)
	if !ok {
		t.Fatalf("no control carries %s\n%s", ObsAppTheme, strings.Join(tt.Texts(), "\n"))
	}
	if btn.Value == "dark" {
		t.Fatal("the window starts dark; this step is the press that makes it dark")
	}

	clickID(t, tt, ObsAppTheme)
	frame(a, tt)

	btn, ok = accessByDescription(t, tt, ObsAppTheme)
	if !ok {
		t.Fatalf("%s is gone after the press", ObsAppTheme)
	}
	if btn.Value != "dark" {
		t.Errorf("%s reads %q after one press, want dark", ObsAppTheme, btn.Value)
	}
	if !state(a, func() bool { return a.Dark.Peek() }) {
		t.Error("the window is not drawn in the dark theme after the press")
	}
}

// TestTopbarHelpSaysManualPending is S31.2 (F9.1): the help button says the
// manual is not written yet, in words, rather than opening an empty window.
func TestTopbarHelpSaysManualPending(t *testing.T) {
	a, tt := s31App(t, 1440, 900)
	// The list screen is where the notice lands (Instances-A: the notice is the
	// status line's own cell), and the board S31.2 names is that one.
	a.mu.Lock()
	a.notice = ""
	a.screen.Set(screenInstances)
	a.mu.Unlock()
	frame(a, tt)

	clickID(t, tt, ObsAppHelp)
	frame(a, tt)

	want := i18n.T(i18n.Default, i18n.HelpPending)
	if got := state(a, func() string { return a.notice }); got != want {
		t.Fatalf("the help button said %q, want %q", got, want)
	}
	notice, ok := accessByDescription(t, tt, ObsAppNotice)
	if !ok {
		t.Fatalf("no element carries %s\n%s", ObsAppNotice, strings.Join(tt.Texts(), "\n"))
	}
	if notice.Name != want {
		t.Errorf("%s reads %q, want %q", ObsAppNotice, notice.Name, want)
	}
}

// TestBreadcrumbReturnsToInstanceList is S31.3 (F9.1): the breadcrumb's first
// segment is the way back to the list, and the list screen's header is what is
// there when it lands.
func TestBreadcrumbReturnsToInstanceList(t *testing.T) {
	a, tt := s31App(t, 1440, 900)
	if shown(tt, ObsInstancesHeader) {
		t.Fatal("the list screen is drawn while the workspace is open")
	}

	clickID(t, tt, ObsWorkspaceTopbar)
	frame(a, tt)

	if !state(a, func() bool { return a.screen.Peek() == screenInstances }) {
		t.Fatal("the breadcrumb's first segment did not return to the list")
	}
	if _, ok := accessByDescription(t, tt, ObsInstancesHeader); !ok {
		t.Fatalf("the list screen has no %s\n%s", ObsInstancesHeader, strings.Join(tt.Texts(), "\n"))
	}
}

// TestBreadcrumbTailFollowsChosenConn is S31.4 (F9.1): the breadcrumb's second
// segment names the connection the window is on, and follows the choice.
func TestBreadcrumbTailFollowsChosenConn(t *testing.T) {
	a, tt := s31App(t, 1440, 900)
	id := state(a, func() string { return a.openID.Peek() })
	if id == "" {
		t.Fatal("no instance is open")
	}

	// One master is chosen by default; the second one is the step's press.
	a.selectConn(id, 1)
	frame(a, tt)

	tail, ok := accessByDescription(t, tt, ObsAppBreadcrumbTail)
	if !ok {
		t.Fatalf("no element carries %s\n%s", ObsAppBreadcrumbTail, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.Default, i18n.SidebarMasterRow, 2)
	if tail.Name != want {
		t.Errorf("%s reads %q, want %q", ObsAppBreadcrumbTail, tail.Name, want)
	}
}

// TestStatusBarTakesNoFocus is S31.5 (F9.2): the status bar is one read-only
// line — no button inside it, and Tab never lands in it.
func TestStatusBarTakesNoFocus(t *testing.T) {
	_, tt := s31App(t, 1440, 900)

	bar, ok := accessByDescription(t, tt, ObsStatusBar)
	if !ok {
		t.Fatalf("no element carries %s\n%s", ObsStatusBar, strings.Join(tt.Texts(), "\n"))
	}
	if bar.Focused {
		t.Fatal("the status bar holds the focus")
	}

	// Walk the whole window by Tab: the bar and everything inside it stay out
	// of the focus order.
	for i := 0; i < 40; i++ {
		tt.Key(0, u.KeyTab)
		tt.Frame()
		all := tt.AccessAll()
		byID := map[uint64]u.AccessInfo{}
		for _, ai := range all {
			byID[ai.ID] = ai
		}
		for _, ai := range all {
			if !ai.Focused {
				continue
			}
			if insideElement(byID, ai, bar.ID) {
				t.Fatalf("Tab landed on %q inside %s", ai.Name, ObsStatusBar)
			}
		}
		for _, ai := range all {
			if ai.Role == u.RoleButton && insideElement(byID, ai, bar.ID) {
				t.Fatalf("%s holds a button (%q): it is a read-only line", ObsStatusBar, ai.Name)
			}
		}
	}
}

// insideElement reports whether ai is root or sits inside it, by walking the
// access tree's parent chain.
func insideElement(byID map[uint64]u.AccessInfo, ai u.AccessInfo, root uint64) bool {
	for cur, hops := ai, 0; hops < 64; hops++ {
		if cur.ID == root {
			return true
		}
		parent, ok := byID[cur.ParentID]
		if !ok || cur.ParentID == 0 || parent.ID == cur.ID {
			return false
		}
		cur = parent
	}
	return false
}

// TestTopbarIconsSurviveMinimumWidth is S31.6 (F9.3): at the 1080×720 floor the
// three topbar entries are all still drawn — the spacer gives up its room, not
// a button.
func TestTopbarIconsSurviveMinimumWidth(t *testing.T) {
	_, tt := s31App(t, 1080, 720)

	for _, id := range []string{ObsAppTheme, ObsAppHelp, ObsAppSettings} {
		info, ok := accessByDescription(t, tt, id)
		if !ok {
			t.Fatalf("no control carries %s at 1080×720\n%s", id, strings.Join(tt.Texts(), "\n"))
		}
		if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Errorf("%s is not drawn at 1080×720: %g×%g", id, info.Bounds.W, info.Bounds.H)
		}
	}
}

// TestToolbarMoreOpensPaneMenu is S31.7 (F9.1): the toolbar's 更多 opens the
// panes that have no segment of their own.
func TestToolbarMoreOpensPaneMenu(t *testing.T) {
	a, tt := s31App(t, 1440, 900)
	if a.moreOpenCell().Peek() {
		t.Fatal("the more menu is open before any press")
	}

	clickID(t, tt, ObsToolbarMore)
	frame(a, tt)

	if !a.moreOpenCell().Peek() {
		t.Fatalf("the press did not open the more menu\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestTabOrderReachesTopbarSettings is S31.8 (F9.9): the topbar's three entries
// are reachable by Tab, in the reading order theme → help → settings.
func TestTabOrderReachesTopbarSettings(t *testing.T) {
	_, tt := s31App(t, 1440, 900)

	order := map[string]int{}
	for i := 0; i < 60 && len(order) < 3; i++ {
		tt.Key(0, u.KeyTab)
		tt.Frame()
		for _, ai := range tt.AccessAll() {
			if !ai.Focused {
				continue
			}
			for _, id := range []string{ObsAppTheme, ObsAppHelp, ObsAppSettings} {
				if ai.Description == id {
					if _, seen := order[id]; !seen {
						order[id] = i
					}
				}
			}
		}
	}
	if _, ok := order[ObsAppSettings]; !ok {
		t.Fatalf("Tab never reached %s\n%s", ObsAppSettings, strings.Join(tt.Texts(), "\n"))
	}
	if order[ObsAppTheme] > order[ObsAppHelp] || order[ObsAppHelp] > order[ObsAppSettings] {
		t.Errorf("the topbar's reading order is %v, want theme → help → settings", order)
	}
}
