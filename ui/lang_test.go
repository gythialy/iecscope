package ui

// The language switch is #14's last piece: the settings pane offers two states,
// choosing one redraws every string in the new language, and nothing restarts.
// These tests hold that promise, and hold the getter the zero App relies on.

import (
	"strings"
	"sync/atomic"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// TestWindowOpensInTheDefaultLanguage pins the starting point: a window built by
// New draws Chinese, which is what the other pane tests assert their literals in.
func TestWindowOpensInTheDefaultLanguage(t *testing.T) {
	a := panelApp()
	if got := state(a, func() i18n.Lang { return a.lang }); got != i18n.Default {
		t.Fatalf("the window opens in %q, want the default %q", got, i18n.Default)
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

	var frames atomic.Int32
	a.SetUpdater(func(func()) { frames.Add(1) })

	tt := settle(t, a, paneFrame(a, func(c *u.Context) { a.settingsPane(c, p) }))
	for _, want := range []string{"界面语言", "中文", "应用并连接", "公共地址"} {
		if !tt.HasText(want) {
			t.Fatalf("the settings pane does not open in Chinese with %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}

	// The language row is a select, so its options exist only while it is open:
	// the switch itself is driven through the same call the select's change
	// handler makes.
	edit(a, func() { a.setLanguage(i18n.EN) })
	if got := state(a, func() i18n.Lang { return a.lang }); got != i18n.EN {
		t.Fatalf("the switch left the language at %q, want %q", got, i18n.EN)
	}
	if frames.Load() == 0 {
		t.Fatal("the switch did not ask for a frame, so the window would stay as it was")
	}

	tt.Frame()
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
	tt.Frame()
	if got := state(a, func() i18n.Lang { return a.lang }); got != i18n.Default {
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

	en := settle(t, a, a.View)
	edit(a, func() { a.lang = i18n.EN })
	en.Frame()
	for _, want := range []string{"Ledger", "Interrogate", "Clock sync", "Summary", "Dropped"} {
		if !en.HasText(want) {
			t.Fatalf("the window chrome has no %q in English:\n%s", want, strings.Join(en.Texts(), "\n"))
		}
	}

	edit(a, func() { a.lang = i18n.ZH })
	en.Frame()
	for _, want := range []string{"账本", "总召", "时钟同步", "摘要", "丢弃"} {
		if !en.HasText(want) {
			t.Fatalf("the window chrome has no %q in Chinese:\n%s", want, strings.Join(en.Texts(), "\n"))
		}
	}
}
