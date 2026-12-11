package ui

// The language switch is #14's last piece: the settings pane offers two states,
// choosing one redraws every string in the new language, and nothing restarts.
// These tests hold that promise, and hold the getter the zero App relies on.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"
	"github.com/gythialy/iecscope/internal/i18n"
)

// TestWindowOpensInTheDefaultLanguage pins the starting point: a window built by
// New follows the system (empty tag), which resolves to the default in tests
// (no Tester locale set), which is what the other pane tests assert in.
func TestWindowOpensInTheDefaultLanguage(t *testing.T) {
	a := panelApp()
	// The seed is the concrete default (tests stay host-independent); the
	// System choice resolves live in language() once selected in settings,
	// and once at startup via SeedSystemLanguage in production entry.
	if got := state(a, func() i18n.Lang { return a.lang.Get() }); got != i18n.Default {
		t.Fatalf("the window seeds %q, want the default %q", got, i18n.Default)
	}
	if got := a.language(); got != i18n.Default {
		t.Fatalf("the window resolves to %q, want the default %q", got, i18n.Default)
	}
	// Selecting System resolves through the framework locale (pinned here).
	tt := u.NewTester(a.View, 1440, 900)
	tt.SetLocale("en")
	edit(a, func() { a.lang.Set(i18n.System) })
	if got := a.language(); got != i18n.EN {
		t.Fatalf("System under en locale resolves to %q, want %q", got, i18n.EN)
	}
	tt.SetLocale("zh")
	if got := a.language(); got != i18n.ZH {
		t.Fatalf("System under zh locale resolves to %q, want %q", got, i18n.ZH)
	}
}

// TestZeroAppDrawsTheDefaultLanguage: a window state built as a struct literal
// has no language at all, and must draw the default rather than the empty tag
// no catalogue answers.
func TestZeroAppDrawsTheDefaultLanguage(t *testing.T) {
	var zero App
	if got := zero.language(); got != i18n.Default {
		t.Fatalf("the zero App draws in %q, want the default %q", got, i18n.Default)
	}
}

// TestLanguageSwitchRedrawsInEnglish is the switch itself, driven the way an
// operator drives it: the settings pane is drawn, the English segment is
// clicked, and the next frame is English — same pane, no restart.
func TestLanguageSwitchRedrawsInEnglish(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)

	tt := settle(t, a, paneFrame(a, func() { a.settingsPane(p) }))
	for _, want := range []string{"界面语言", "中文", "应用并连接", "公共地址"} {
		if !tt.HasText(want) {
			t.Fatalf("the settings pane does not open in Chinese with %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}

	// The language row is a select, so its options exist only while it is open:
	// the switch itself is driven through the same call the select's change
	// handler makes.
	a.setLanguage(i18n.EN)
	if got := state(a, func() i18n.Lang { return a.lang.Get() }); got != i18n.EN {
		t.Fatalf("the switch left the language at %q, want %q", got, i18n.EN)
	}
	// The frame is asked for through the framework's queue: the write lands on
	// the next frame, which is the frame the operator would see.
	frame(a, tt)
	if a.rev == nil || a.rev.Peek() == 0 {
		t.Fatal("the switch did not move the counter, so the window would stay as it was")
	}

	frame(a, tt)
	for _, want := range []string{"Interface language", "English", "Apply and connect", "Common address"} {
		if !tt.HasText(want) {
			t.Fatalf("the pane did not redraw with %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
	// The old wording is gone: a label left behind is a string that never reached
	// the catalogue.
	for _, gone := range []string{"界面语言", "应用并连接"} {
		if tt.HasText(gone) {
			t.Fatalf("%q is still on screen after the switch:\n%s", gone, strings.Join(tt.Texts(), "\n"))
		}
	}

	// And back: the same call restores Chinese.
	edit(a, func() { a.setLanguage(i18n.Default) })
	frame(a, tt)
	if got := state(a, func() i18n.Lang { return a.lang.Get() }); got != i18n.Default {
		t.Fatalf("the switch back left the language at %q, want %q", got, i18n.Default)
	}
	if !tt.HasText("应用并连接") {
		t.Fatalf("the pane did not redraw in Chinese:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestLedgerChromeFollowsTheSwitch covers the panes that are always on screen:
// the rail, the strip, the column header and the status bar are drawn from the
// same catalogue as the settings pane, in both languages.
func TestLedgerChromeFollowsTheSwitch(t *testing.T) {
	a := panelApp()
	// The chrome's ledger wording: the window opens on 命令, so this test names
	// the view whose buttons it reads.
	a.panel.Set(panelLedger)

	en := settle(t, a, a.View)
	a.setLanguage(i18n.EN)
	frame(nil, en)
	// The status bar's own words: the board keeps it to six readings, and
	// Dropped is not one of them (it was a seventh).
	for _, want := range []string{"Ledger", "Interrogate", "Clock sync", "Summary"} {
		if !en.HasText(want) {
			t.Fatalf("the window chrome has no %q in English:\n%s", want, strings.Join(en.Texts(), "\n"))
		}
	}

	a.setLanguage(i18n.ZH)
	frame(nil, en)
	// The status bar as the board draws it: 账本 is one of the three readings on
	// its right-hand line, and 丢弃 is not drawn at all.
	for _, want := range []string{"账本", "总召", "时钟同步", "摘要"} {
		if !en.HasText(want) {
			t.Fatalf("the window chrome has no %q in Chinese:\n%s", want, strings.Join(en.Texts(), "\n"))
		}
	}
}
