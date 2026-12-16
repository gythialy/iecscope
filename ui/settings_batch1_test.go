package ui

// Batch-1 assertions (Evaluator dispatch): the settings window as an
// independent non-modal child (option anchor lives in shell_test.go's
// TestSettingsWindowOptions), the Esc observable sequence in its three
// states, the in-place page switch with the title following both ways,
// and the segmented choice readable through the access tree. The system
// close path (red button / Cmd+W), the real IME keyboard order and the
// native title repaint remain for the four real-machine gates — a green
// Tester here proves the mechanism layer only.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// TestSettingsEscSequenceComposingThenClose pins the three-state Esc
// sequence the batch-1 probe measured (see settingsFieldEsc):
// 组字中 Esc = 取消组字、不关窗；组字取消后再 Esc = 关窗丢草稿. On a real
// keyboard the first Esc is held by the input method's filter before any
// app handler runs (beta.9 tester composingKey mirrors the platform
// filters; textEdit.key's composing=="" gate is the second wall).
func TestSettingsEscSequenceComposingThenClose(t *testing.T) {
	a, _ := coldSettingsApp(t)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	edit(a, func() { a.setSettingsPage(pageData) })
	frame(a, tt)
	frame(a, tt)

	name := i18n.T(i18n.Default, i18n.SettingsDataRoot)
	field, ok := fieldByValue(tt, name)
	if !ok {
		t.Fatalf("no data-root field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(u.Point{X: field.Bounds.X + field.Bounds.W - 4, Y: field.Bounds.Y + field.Bounds.H/2})
	frame(a, tt)
	if !tt.Focused(name) {
		t.Fatalf("data-root field did not take the focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("focused element is not the text editor: the field branch is not under test")
	}
	committedRoot := a.global.DataRoot

	// 组字中 Esc: the IME holds the key — window stays open, field keeps
	// focus, the committed value is untouched (nothing was committed by
	// the composition; cancel-into-DraftRoot would show up here).
	tt.Compose("组", 1)
	frame(a, tt)
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if !state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc while composing closed the window: the first Esc must only cancel the composition")
	}
	if !tt.Focused(name) {
		t.Fatal("Esc while composing dropped the field focus")
	}
	if got := state(a, func() string { return a.settings.draft.DataRoot }); got != committedRoot {
		t.Fatalf("composing Esc changed draft.DataRoot to %q, want %q", got, committedRoot)
	}

	// 组字取消后再 Esc: the IME gives the composition up, the next Esc
	// reaches the field's OnTextKey and closes, discarding the draft.
	tt.Compose("", 0)
	frame(a, tt)
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc after the composition ended did not close the window")
	}
	if got := state(a, func() string { return a.settings.draft.DataRoot }); got != a.global.DataRoot {
		t.Fatalf("draft.DataRoot=%q after close, want committed %q", got, a.global.DataRoot)
	}
}

// TestSettingsEscNoFieldFocusCloses covers the root fallback: with no
// field holding the focus (the root's AutoFocus owns the key chain), Esc
// still discards and closes.
func TestSettingsEscNoFieldFocusCloses(t *testing.T) {
	a, _ := coldSettingsApp(t)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	frame(a, tt)
	name := i18n.T(i18n.Default, i18n.SettingsDataRoot)
	if tt.Focused(name) {
		t.Fatal("fixture broken: a field holds the focus before any press, this is no longer the root path")
	}
	tt.Key(0, u.KeyEscape)
	frame(a, tt)
	if state(a, func() bool { return a.settingsOpen() }) {
		t.Fatal("Esc with no field focused left settings open")
	}
}

// TestSettingsPageSwitchInPlaceTitleBothWays extends B2: the switch is
// in place (no close/reopen between clicks, DynamicOn rebuilds on the
// page cell) and the title source follows in BOTH directions — the exact
// pair PM's real-machine report contradicted ("切外观后窗题仍 Settings ·
// Network"). The native SetTitle repaint itself is a four-gate item; what
// is asserted here is the source the shell writes from, through the nav
// click path (setSettingsPage + syncSettingsWinTitle), never by hand.
func TestSettingsPageSwitchInPlaceTitleBothWays(t *testing.T) {
	a, _ := coldSettingsApp(t)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	frame(a, tt)
	frame(a, tt)

	netTitle := i18n.T(i18n.Default, i18n.PageSettings) + " · " + i18n.T(i18n.Default, i18n.SettingsTabNetwork)
	appTitle := i18n.T(i18n.Default, i18n.PageSettings) + " · " + i18n.T(i18n.Default, i18n.SettingsTabAppearance)
	if got := a.SettingsTitle(); got != netTitle {
		t.Fatalf("title at open = %q, want %q", got, netTitle)
	}

	// Network → appearance, in place.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SettingsTabAppearance)); err != nil {
		t.Fatalf("click appearance tab: %v", err)
	}
	frame(a, tt)
	frame(a, tt)
	if got := a.SettingsTitle(); got != appTitle {
		t.Fatalf("title after switch to appearance = %q, want %q", got, appTitle)
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.FieldLanguage)); !ok {
		t.Fatalf("appearance content missing after in-place switch:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); ok {
		t.Fatalf("network content still drawn after in-place switch:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// Appearance → network, in place.
	if err := tt.Click(i18n.T(i18n.Default, i18n.SettingsTabNetwork)); err != nil {
		t.Fatalf("click network tab back: %v", err)
	}
	frame(a, tt)
	frame(a, tt)
	if got := a.SettingsTitle(); got != netTitle {
		t.Fatalf("title after switch back = %q, want %q", got, netTitle)
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.SettingsMasterCeiling)); !ok {
		t.Fatalf("network content missing after switching back:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestSettingsSegmentedCheckedReadable pins the chosen segment's state
// through the access tree: SegmentedBase radio semantics expose Checked
// (beta.9 tester_access AccessInfo.Checked on a RoleRadio set), so the
// choice is machine-readable — no screenshot guessing.
//
// Probe findings (batch-1, temporary Tester probe, since removed):
//  1. Within the theme group the framework state is exact from the first
//     frame after a press: SegmentedBase binds Checked(sel.Is(i)) per
//     segment (choiceBase.item), and parts.go additionally binds
//     Checked(cell==i) per segment so an in-place DynamicOn rebuild
//     rebinds the reused nodes — either way exactly the pressed segment
//     reads checked, both directions.
//  2. The words collide ACROSS groups: the language group's third
//     segment is also 「跟随系统」. A whole-tree scan by name therefore
//     reads the language group's checked state as the theme group's —
//     that was this test's first failure (dark press read
//     light=false dark=true system=true). The reader below scopes to
//     the theme group by VERTICAL ORDER: settingsAppearance draws the
//     theme row before the language row, so among same-named radios the
//     FIRST in access order is the theme group's. The draft and the seg
//     cell are cross-checked against the same press so a scoped read can
//     never pass against the wrong group silently.
func TestSettingsSegmentedCheckedReadable(t *testing.T) {
	a, _ := coldSettingsApp(t)
	tt := u.NewTester(a.SettingsView, settingsWindowW, settingsWindowH)
	edit(a, func() { a.setSettingsPage(pageAppearance) })
	frame(a, tt)
	frame(a, tt)

	// checked reports the THEME group's segment state: first radio in
	// access order carrying the word (appearance page draws theme row
	// first; the language group's 「跟随系统」 comes later).
	checked := func(word string) bool {
		for _, ai := range tt.AccessAll() {
			if ai.Name == word {
				return ai.Checked
			}
		}
		return false
	}
	present := func(word string) bool {
		for _, ai := range tt.AccessAll() {
			if ai.Name == word {
				return true
			}
		}
		return false
	}
	light := i18n.T(i18n.Default, i18n.ThemeLight)
	dark := i18n.T(i18n.Default, i18n.ThemeDark)
	system := i18n.T(i18n.Default, i18n.ThemeSystem)

	// Default draft theme is system (idx 2), and the cell agrees.
	if !checked(system) || checked(light) || checked(dark) {
		t.Fatalf("default checked state wrong: light=%v dark=%v system=%v", checked(light), checked(dark), checked(system))
	}
	if !present(dark) {
		t.Fatalf("dark segment missing from the access tree:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if err := tt.Click(dark); err != nil {
		t.Fatalf("press dark segment: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	// Settle two frames (the app's wing pattern), then demand exactly
	// the pressed segment checked — following the draft and the cell.
	frame(a, tt)
	frame(a, tt)
	if !checked(dark) || checked(system) || checked(light) {
		t.Fatalf("checked state after dark press wrong: light=%v dark=%v system=%v", checked(light), checked(dark), checked(system))
	}
	if got := state(a, func() string { return a.settings.draft.Theme }); got != "dark" {
		t.Fatalf("draft theme after press = %q, want dark (the readable state must be the draft's truth)", got)
	}
	if c, ok := a.segCells["settings.theme"]; !ok || !state(a, func() bool { return c.Peek() == 1 }) {
		t.Fatalf("theme seg cell = %v, want 1 after dark press (scoped-read cross-check)", c)
	}
	// And back the other way.
	if err := tt.Click(light); err != nil {
		t.Fatalf("press light segment: %v", err)
	}
	frame(a, tt)
	frame(a, tt)
	if !checked(light) || checked(dark) {
		t.Fatalf("checked state after light press wrong: light=%v dark=%v", checked(light), checked(dark))
	}
	if got := state(a, func() string { return a.settings.draft.Theme }); got != "light" {
		t.Fatalf("draft theme after light press = %q, want light", got)
	}
}
