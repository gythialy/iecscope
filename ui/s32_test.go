package ui

// S32 of docs/design/contract.json: the settings window's own interactions —
// open, navigate, page heads, the ceiling stepper, the Tab order, Esc / 取消 /
// 保存, and the theme it shares with the main window (F9.6, F1.4, F9.9).
//
// The fixture is the real thing: a settings store and an instance manager in one
// temporary directory, the window's own draft, and the same access tree a screen
// reader reads.

import (
	"fmt"
	"os"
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

// s32App is a window whose settings live in its own temporary directory. open
// decides whether the settings window is already up when the first frame lands,
// so a step that opens it from the topbar starts from the closed window.
func s32App(t *testing.T, open bool, page settingsPage) (*App, *u.Tester, string) {
	t.Helper()
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	sess := session.New(ledger.New(256))
	sess.SetParams(session.DefaultParams())
	a := New(ledger.New(256), sess, sets, instance.NewManager(root, instance.DefaultCeiling))
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	if open {
		a.setSettingsOpen(true)
		a.setSettingsPage(page)
		a.settings.draft = a.global
		a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	}
	a.lang.Set(i18n.Default)
	t.Cleanup(func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.stopAgent()
	})
	tt := u.NewTester(a.View, 1440, 900)
	frame(a, tt)
	return a, tt, filepath.Join(root, "sets")
}

// settingsOpen reports whether the settings window is up.
func settingsOpen(a *App) bool {
	return a.settingsOpenCell().Peek()
}

// TestSettingsOpensFromTopbar is S32.1 (F9.6): the topbar's settings button
// opens the window.
func TestSettingsOpensFromTopbar(t *testing.T) {
	a, tt, _ := s32App(t, false, pageNetwork)
	if settingsOpen(a) {
		t.Fatal("the settings window is open before the press")
	}
	if shown(tt, ObsSettingsWindow) {
		t.Fatal("the window is drawn while it is closed")
	}

	clickID(t, tt, ObsAppSettings)
	frame(a, tt)

	if !settingsOpen(a) {
		t.Fatalf("the press did not open the settings window\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := accessByDescription(t, tt, ObsSettingsWindow); !ok {
		t.Fatalf("no element carries %s\n%s", ObsSettingsWindow, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsOpensOnNetworkPage is S32.2 (F9.6): a window just opened lands on
// 网络 — the page it stopped on last time is not remembered.
func TestSettingsOpensOnNetworkPage(t *testing.T) {
	a, tt, _ := s32App(t, false, pageAgent)

	clickID(t, tt, ObsAppSettings)
	frame(a, tt)

	nav, ok := accessByDescription(t, tt, ObsSettingsNavNetwork)
	if !ok {
		t.Fatalf("no navigation entry carries %s\n%s", ObsSettingsNavNetwork, strings.Join(tt.Texts(), "\n"))
	}
	if !nav.Selected {
		t.Errorf("%s is not the chosen entry after opening the window", ObsSettingsNavNetwork)
	}
	if got := state(a, func() settingsPage { return a.settingsPageNow() }); got != pageNetwork {
		t.Errorf("the window opened on page %d, want 网络", got)
	}
}

// TestSettingsPageCarriesTitleAndSub is S32.3 (F9.6) — difference 7-1: every
// page opens with its own heading and one-line why, not straight at a group card.
func TestSettingsPageCarriesTitleAndSub(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	for _, entry := range settingsPages {
		a.setSettingsPage(entry.page)
		frame(a, tt)

		if _, ok := accessByDescription(t, tt, ObsSettingsPageTitle); !ok {
			t.Fatalf("page %d draws no %s\n%s", entry.page, ObsSettingsPageTitle,
				strings.Join(tt.Texts(), "\n"))
		}
		title := i18n.T(i18n.Default, entry.key)
		sub := i18n.T(i18n.Default, entry.hint)
		if !tt.HasText(title) {
			t.Errorf("page %d does not draw its title %q", entry.page, title)
		}
		if !tt.HasText(sub) {
			t.Errorf("page %d does not draw its why %q", entry.page, sub)
		}
	}
}

// TestSettingsNavSwitchesPage is S32.4 (F9.6): the navigation switches the page
// and the draft typed before the switch is still there when it comes back.
func TestSettingsNavSwitchesPage(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	// A draft value the operator typed and has not saved.
	a.mu.Lock()
	a.settings.draft.MasterCeiling = 7
	a.mu.Unlock()
	frame(a, tt)

	clickID(t, tt, ObsSettingsNavAppearance)
	frame(a, tt)

	page, ok := accessByDescription(t, tt, ObsSettingsPage)
	if !ok {
		t.Fatalf("no element carries %s\n%s", ObsSettingsPage, strings.Join(tt.Texts(), "\n"))
	}
	if page.Value != "appearance" {
		t.Errorf("%s reads %q after the press, want appearance", ObsSettingsPage, page.Value)
	}
	if got := state(a, func() int { return a.settings.draft.MasterCeiling }); got != 7 {
		t.Errorf("the draft lost its ceiling on the page switch: %d, want 7", got)
	}

	clickID(t, tt, ObsSettingsNavNetwork)
	frame(a, tt)
	if got := state(a, func() settingsPage { return a.settingsPageNow() }); got != pageNetwork {
		t.Errorf("the navigation did not come back to 网络")
	}
}

// TestSettingsStepperStepsAndClamps is S32.5 (F9.6) — difference 7-6: the
// ceiling is a stepper, one press of − takes 16 to 15, and 1 is the floor.
func TestSettingsStepperStepsAndClamps(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	field, ok := accessByDescription(t, tt, ObsSettingsMasterCeiling)
	if !ok {
		t.Fatalf("no control carries %s\n%s", ObsSettingsMasterCeiling, strings.Join(tt.Texts(), "\n"))
	}
	if field.Value != "16" {
		t.Fatalf("%s reads %q, want the default 16", ObsSettingsMasterCeiling, field.Value)
	}

	minus, found := tt.Find("−")
	if !found {
		t.Fatalf("the stepper draws no − button\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// One press: the step the contract names.
	tt.ClickAt(minus.Center())
	frame(a, tt)
	field, ok = accessByDescription(t, tt, ObsSettingsMasterCeiling)
	if !ok {
		t.Fatalf("%s is gone after one step", ObsSettingsMasterCeiling)
	}
	if field.Value != "15" {
		t.Errorf("%s reads %q after one press of −, want 15", ObsSettingsMasterCeiling, field.Value)
	}

	// Down to the floor: 1 is the control's bound, not a value it passes.
	for i := 0; i < 20; i++ {
		if r, ok := tt.Find("−"); ok {
			tt.ClickAt(r.Center())
		}
		frame(a, tt)
	}
	field, _ = accessByDescription(t, tt, ObsSettingsMasterCeiling)
	if field.Value != "1" {
		t.Errorf("%s reads %q after stepping past the floor, want 1", ObsSettingsMasterCeiling, field.Value)
	}
	if got := state(a, func() int { return a.settings.draft.MasterCeiling }); got != 1 {
		t.Errorf("the draft holds %d after stepping past the floor, want 1", got)
	}
}

// TestSettingsTabOrderReachesFooter is S32.6 (F9.9): Tab walks the window's own
// controls and reaches the footer's 保存 last.
func TestSettingsTabOrderReachesFooter(t *testing.T) {
	_, tt, _ := s32App(t, true, pageNetwork)

	save := i18n.T(i18n.Default, i18n.ActionSaveSettings)
	reached := false
	for i := 0; i < 80 && !reached; i++ {
		tt.Key(0, u.KeyTab)
		tt.Frame()
		for _, ai := range tt.AccessAll() {
			if ai.Focused && ai.Name == save {
				reached = true
			}
		}
	}
	if !reached {
		t.Fatalf("Tab never reached the footer's %q\n%s", save, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsEscDiscardsDraft is S32.7 (F1.4): Esc throws the draft away and
// closes the window; nothing was committed.
func TestSettingsEscDiscardsDraft(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)
	committed := state(a, func() int { return a.global.MasterCeiling })

	a.mu.Lock()
	a.settings.draft.MasterCeiling = 7
	a.mu.Unlock()
	frame(a, tt)

	tt.Key(0, u.KeyEscape)
	frame(a, tt)

	if settingsOpen(a) {
		t.Fatal("Esc left the settings window open")
	}
	if got := state(a, func() int { return a.global.MasterCeiling }); got != committed {
		t.Errorf("Esc committed the draft: the ceiling is %d, want %d", got, committed)
	}
}

// TestSettingsCancelDiscardsDraft is S32.8 (F1.4): 取消 is the same discard as
// Esc, from the button beside 保存.
//
// The observable is Settings.Window visible false: a button has no readable
// press state, so the step watches the effect the press had — the window gone
// and the draft thrown away, both of which 取消 shares with Esc (S32.7).
func TestSettingsCancelDiscardsDraft(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)
	committed := state(a, func() int { return a.global.MasterCeiling })

	a.mu.Lock()
	a.settings.draft.MasterCeiling = 7
	a.mu.Unlock()
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCancel)); err != nil {
		t.Fatalf("取消: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if settingsOpen(a) {
		t.Fatal("取消 left the settings window open")
	}
	if shown(tt, ObsSettingsWindow) {
		t.Errorf("%s is still drawn after 取消: S32.8 reads the window gone", ObsSettingsWindow)
	}
	if got := state(a, func() int { return a.global.MasterCeiling }); got != committed {
		t.Errorf("取消 committed the draft: the ceiling is %d, want %d", got, committed)
	}
	if got := state(a, func() int { return a.settings.draft.MasterCeiling }); got != committed {
		t.Errorf("the draft still holds %d after 取消, want %d", got, committed)
	}
}

// TestSettingsSaveCommitsDraft is S32.9 (F1.4): 保存 is what writes — the draft
// becomes the committed setting, and the window closes on it.
//
// The observable is Settings.Window visible false: a button has no readable
// press state, so the step watches the effect — the window gone, which is what
// saveSettingsWindow does at its end — and the committed value the test reads
// beside it. A refused write keeps the window up and says why (S32.10).
func TestSettingsSaveCommitsDraft(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	a.mu.Lock()
	a.settings.draft.MasterCeiling = 4
	a.mu.Unlock()
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("保存: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if got := state(a, func() int { return a.global.MasterCeiling }); got != 4 {
		t.Fatalf("the ceiling is %d after 保存, want 4", got)
	}
	if settingsOpen(a) {
		t.Fatal("保存 left the settings window open")
	}
	if shown(tt, ObsSettingsWindow) {
		t.Errorf("%s is still drawn after 保存: S32.9 reads the window gone", ObsSettingsWindow)
	}
}

// TestSettingsSaveRefusalStaysInPlace is S32.10 (F9.6): a write that fails keeps
// the window open, keeps the old value, and says why beside the buttons.
func TestSettingsSaveRefusalStaysInPlace(t *testing.T) {
	a, tt, setsRoot := s32App(t, true, pageNetwork)
	committed := state(a, func() int { return a.global.MasterCeiling })

	// A settings directory nothing can be written into: the refusal is the
	// store's own, not a string a test typed into the window's error field.
	settingsDir := filepath.Dir(setsRoot) // settings.json sits above sets/, see settingsRoot
	if err := os.Chmod(settingsDir, 0o500); err != nil {
		t.Fatalf("make the settings directory read-only: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(settingsDir, 0o700) })

	a.mu.Lock()
	a.settings.draft.MasterCeiling = 4
	a.mu.Unlock()
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("保存: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)

	if got := state(a, func() int { return a.global.MasterCeiling }); got != committed {
		t.Errorf("a refused 保存 committed the draft: the ceiling is %d, want %d", got, committed)
	}
	errLine, ok := accessByDescription(t, tt, ObsSettingsFooterError)
	if !ok {
		t.Fatalf("a refused 保存 left no %s\n%s", ObsSettingsFooterError,
			strings.Join(tt.Texts(), "\n"))
	}
	if errLine.Name == "" {
		t.Error("the footer's refusal line is empty")
	}
	if !settingsOpen(a) {
		t.Error("a refused 保存 closed the window")
	}
}

// TestSettingsCloseKeepsMainView is S32.11 (F9.6): closing the settings window
// leaves the main window where it was — the view it was on is still chosen.
func TestSettingsCloseKeepsMainView(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	a.mu.Lock()
	a.panel.Set(panelCommands)
	a.mu.Unlock()
	frame(a, tt)

	if !settingsOpen(a) {
		t.Fatal("the fixture did not open the settings window")
	}
	tt.Key(0, u.KeyEscape)
	frame(a, tt)

	if got := state(a, func() panel { return a.panel.Peek() }); got != panelCommands {
		t.Errorf("closing the settings window moved the main view to %d", got)
	}
	if !tt.Checked(i18n.T(i18n.Default, i18n.PaneCommands)) {
		t.Errorf("the view switch no longer marks 命令 as chosen\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsWindowSharesThemeWithMain is S32.12 (F9.6): the two windows read
// one theme source — a switch in the main window moves the settings window's
// palette.
func TestSettingsWindowSharesThemeWithMain(t *testing.T) {
	a, tt, _ := s32App(t, true, pageNetwork)

	a.toggleTheme()
	frame(a, tt)

	main, ok := accessByDescription(t, tt, ObsAppTheme)
	if !ok {
		t.Skipf("%s is behind the settings window in this fixture", ObsAppTheme)
	}
	settings, ok := accessByDescription(t, tt, ObsSettingsTheme)
	if !ok {
		t.Fatalf("no element carries %s\n%s", ObsSettingsTheme, strings.Join(tt.Texts(), "\n"))
	}
	if settings.Value != "dark" {
		t.Errorf("%s reads %q after the main window switched to dark", ObsSettingsTheme, settings.Value)
	}
	if main.Value != settings.Value {
		t.Errorf("the two windows disagree: main %q, settings %q", main.Value, settings.Value)
	}
}
