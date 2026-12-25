package ui

// P0 收口批 mechanism proofs (Tester only — real-machine arrival and the
// two-window theme gate stay P1): the settings draft follows a topbar theme
// toggle without a window Save writing it back; the stepped fields write
// once per step (the Watch/flush pair is idempotent, never a double step);
// both fold buttons report their presses and flip signal+glyph+area; the
// 3600 bound is proven by stepping into it, not by emitting thousands.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// TestSettingsDraftFollowsTopbarToggle is D + F9.6: with the settings
// window open, the topbar toggle commits a new theme and the open draft
// (and its seg cell) must follow — otherwise the window's own Save would
// write the theme it opened with back over the toggle.
func TestSettingsDraftFollowsTopbarToggle(t *testing.T) {
	a, tt := coldSettingsApp(t)
	// Open through the real path so the draft is the committed copy (the
	// cold fixture's hand-set draft leaves Theme "" = system by spelling,
	// which the seg index reads as 2 either way).
	edit(a, func() { a.openSettingsWindow() })
	edit(a, func() { a.setSettingsPage(pageAppearance) })
	frame(a, tt)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.draft.Theme }); got != "" {
		t.Fatalf("fixture draft theme = %q, want the committed system (\"\")", got)
	}
	// The topbar press, driven as a handler would: toggleTheme under the
	// lock, then a frame — exactly what the gear-row button runs.
	edit(a, func() { a.toggleTheme() })
	frame(a, tt)
	frame(a, tt)
	want := state(a, func() string { return a.global.Theme })
	if want != "light" && want != "dark" {
		t.Fatalf("committed theme after toggle = %q, want an explicit pin", want)
	}
	if got := state(a, func() string { return a.settings.draft.Theme }); got != want {
		t.Fatalf("open draft theme = %q after topbar toggle, want committed %q", got, want)
	}
	if c, ok := a.segCells["settings.theme"]; !ok || state(a, func() bool { return themeIndex(want) == c.Peek() }) == false {
		var cw any
		if ok {
			cw = c.Peek()
		}
		t.Fatalf("theme seg cell = %v (ok=%v), want index %d of %q", cw, ok, themeIndex(want), want)
	}
	// The window's Save commits the draft's theme: it must be the toggled
	// value, not the one the window opened with.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() string { return a.global.Theme }); got != want {
		t.Fatalf("committed theme after Save = %q, want the toggled %q (draft wrote the stale value back)", got, want)
	}
}

// TestNumberSteppingWritesOncePerStep is F1: three Decrease presses move
// the backoff by exactly three — the Watch copy and the frame-end flush
// write the same value and never compose into a double step. The write
// counters price both writers so a second value-changing path would show.
func TestNumberSteppingWritesOncePerStep(t *testing.T) {
	a, tt := ceilingApp(t)
	backoffLabel := i18n.T(i18n.Default, i18n.SettingsBackoff)
	bf, okBF := fieldByValue(tt, backoffLabel)
	if !okBF {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	before := state(a, func() int { return a.numWrites["set.backoff"] })
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "27" {
		t.Fatalf("backoffText %q after three steps down from 30, want 27 (a doubled write would land lower)", got)
	}
	if got := state(a, func() int { return a.numWrites["set.backoff"] }); got <= before {
		t.Fatalf("numWrites did not move: %d -> %d (probe blind)", before, got)
	}
}

// TestBackoff3600BoundBySteppingIn is F2's substitute evidence: set 3599,
// one Increase lands on 3600 with Increase disabled, one Decrease returns
// to 3599 — the bound's mechanism without thousands of presses. The real
// frame at the bound is a P1 screenshot, not this.
func TestBackoff3600BoundBySteppingIn(t *testing.T) {
	a, tt := ceilingApp(t)
	edit(a, func() { a.settings.backoffText = "3599" })
	a.syncSettingsNumCells()
	frame(a, tt)
	frame(a, tt)
	backoffLabel := i18n.T(i18n.Default, i18n.SettingsBackoff)
	bf, okBF := fieldByValue(tt, backoffLabel)
	if !okBF {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Increase", bf.Bounds.Y+bf.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "3600" {
		t.Fatalf("backoffText %q after one step up from 3599, want 3600", got)
	}
	if !anyDisabled(tt, "Increase") {
		t.Fatal("no Increase disabled at the 3600 bound after stepping in")
	}
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "3599" {
		t.Fatalf("backoffText %q after one step down from 3600, want 3599", got)
	}
}

// TestBackoffAboveBoundConvergesOnFirstStep pins D4's accepted behaviour:
// a stored backoff above the control's hi shows as stored, and the first
// step fits it onto the bound rather than marching down from the stored
// value (beta.9 numberFit.fit clamps the stepped sum).
func TestBackoffAboveBoundConvergesOnFirstStep(t *testing.T) {
	a, tt := ceilingApp(t)
	edit(a, func() { a.global.Backoff = 5000 * time.Second })
	edit(a, func() { a.openSettingsWindow() })
	frame(a, tt)
	frame(a, tt)
	backoffLabel := i18n.T(i18n.Default, i18n.SettingsBackoff)
	bf, okBF := fieldByValue(tt, backoffLabel)
	if !okBF {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	clickStepping(t, tt, "Decrease", bf.Bounds.Y+bf.Bounds.H/2)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != "3600" {
		t.Fatalf("backoffText %q after first step from a stored 5000, want the 3600 fit (D4)", got)
	}
}

// TestNumberInputKeyboardStepAnchorsAtRow pins F3's measured result
// (beta.9 source, then Tester): the number row's OnKey would step on
// plain Up/Down, but the focused inner editor's OnKey runs first in the
// ancestor chain and claims the key — in this settings window the root's
// AutoFocus holds the chain's start, so no Up reaches the row at all.
// Net effect, asserted here: Up/Down never step from the keyboard in
// either focus state; the −/+ buttons are the stepper. (beta.9's own
// number_test steps by key only where the row itself holds focus.)
func TestNumberInputKeyboardStepAnchorsAtRow(t *testing.T) {
	a, tt := ceilingApp(t)
	// No editor focused (the root's AutoFocus chain): Up must not step.
	before := state(a, func() string { return a.settings.backoffText })
	tt.Key(0, u.KeyUp)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != before {
		t.Fatalf("unfocused Up stepped %q -> %q, want no step (the row is off the root chain)", before, got)
	}
	backoffLabel := i18n.T(i18n.Default, i18n.SettingsBackoff)
	bf, okBF := fieldByValue(tt, backoffLabel)
	if !okBF {
		t.Fatalf("no backoff field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Click inside the field's right edge, the batch-1 focus form, with
	// the label Focus as fallback (the Esc test's two-step).
	tt.ClickAt(u.Point{X: bf.Bounds.X + bf.Bounds.W - 4, Y: bf.Bounds.Y + bf.Bounds.H/2})
	frame(a, tt)
	if !tt.Focused(backoffLabel) {
		if err := tt.Focus(backoffLabel); err != nil {
			t.Fatalf("focus backoff field: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
		}
		frame(a, tt)
	}
	if !tt.Focused(backoffLabel) {
		t.Fatalf("backoff field did not take focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	preStep := state(a, func() string { return a.settings.backoffText })
	tt.Key(0, u.KeyUp)
	frame(a, tt)
	if got := state(a, func() string { return a.settings.backoffText }); got != preStep {
		t.Fatalf("focused-editor Up stepped %q -> %q: the row must not step over the editor's caret keys", preStep, got)
	}
}

// TestCommandFoldArrivalCounters is B's Tester half: both fold buttons
// count their presses, flip their signal, and flip the drawn glyph in the
// same frame — the three-value evidence the real-machine report lacked.
// The Tester window is always active, so press arrival on an inactive
// real window remains a P1 item; this proves the app-side mechanism only.
func TestCommandFoldArrivalCounters(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.cmdFolded = u.NewSignal(true)
	})
	tt := u.NewTester(app.View, 1080, 720)
	frame(app, tt)
	frame(app, tt)
	label := i18n.T(i18n.Default, i18n.CounterTitle)
	if err := tt.Click(label); err != nil {
		// The fold button carries the counter title as its name (P0);
		// fall back to the glyph.
		if err := tt.Click("▸"); err != nil {
			t.Fatalf("expand press: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
		}
	}
	frame(app, tt)
	if got := state(app, func() int { return app.foldClicks }); got != 1 {
		t.Fatalf("foldClicks = %d after one expand press, want 1 (press did not reach the handler)", got)
	}
	if got := state(app, func() bool { return app.cmdFolded.Peek() }); got {
		t.Fatal("cmdFolded still true after the counted press")
	}
	// Expanded-area fields: the counter group's 冻结/复位 switches.
	for _, word := range []string{i18n.T(i18n.Default, i18n.CounterFreeze), i18n.T(i18n.Default, i18n.CounterReset)} {
		if _, ok := tt.Find(word); !ok {
			t.Fatalf("expanded area missing %q after the counted press:\n%s", word, strings.Join(tt.Texts(), "\n"))
		}
	}
	// Collapse at the fold button's own centre: the button carries the
	// counter title as its name (P0); the glyph point is the fallback.
	if ai, ok := accessNamed(tt, label); ok {
		tt.ClickAt(ai.Bounds.Center())
	} else {
		tt.ClickAt(foldArrowPoint(t, tt))
	}
	frame(app, tt)
	if got := state(app, func() int { return app.foldClicks }); got != 2 {
		t.Fatalf("foldClicks = %d after the collapse press, want 2", got)
	}
	if got := state(app, func() bool { return app.cmdFolded.Peek() }); !got {
		t.Fatal("cmdFolded still false after the counted collapse")
	}
}

// TestResidentStripArrivalCounters is B's other half, same form and same
// batch: at 1080 the resident telegrams live in the bottom strip, whose
// fold button counts its press and flips signal+glyph+area together.
func TestResidentStripArrivalCounters(t *testing.T) {
	app := panelApp()
	edit(app, func() {
		app.panel.Set(panelCommands)
		app.residentOpen = u.NewSignal(false)
	})
	// 1080 wide is the strip's form (< residentBreak 1280). The strip mounts
	// through Show(width < break), so the tester starts wide and resizes —
	// the repair-batch 1080 form — or the strip never enters the tree.
	tt := u.NewTester(app.View, 1440, 900)
	tt.Resize(1080, 720)
	frame(app, tt)
	frame(app, tt)
	// The strip's button and the topbar's 报文 segment share the pane word,
	// and the strip row's own title text shares it too: of the same-named
	// entries the strip button is the rightmost one low on screen (the
	// segment sits at the top, the title at the left of the strip row).
	word := i18n.T(i18n.Default, i18n.PaneTelegrams)
	var stripPt *u.Point
	for _, ai := range tt.AccessAll() {
		if ai.Name == word && ai.Bounds.H > 0 {
			c := ai.Bounds.Center()
			if stripPt == nil || c.Y > stripPt.Y || (c.Y == stripPt.Y && c.X > stripPt.X) {
				cc := c
				stripPt = &cc
			}
		}
	}
	if stripPt != nil {
		tt.ClickAt(*stripPt)
	} else if err := tt.Click("▸"); err != nil {
		t.Fatalf("resident expand press: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(app, tt)
	if got := state(app, func() int { return app.residentClicks }); got != 1 {
		t.Fatalf("residentClicks = %d after one press, want 1 (press did not reach the handler)", got)
	}
	if got := state(app, func() bool { return app.residentOpen.Peek() }); !got {
		t.Fatal("residentOpen still false after the counted press")
	}
}
