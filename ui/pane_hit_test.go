package ui

// 2.1 of real-app-diff-2026-12-25-round3: controls inside the workspace pane
// body (rows, buttons, inputs, chips) hovered but did not activate on the real
// window. The pane body was keyed on the frame counter, so every frame replaced
// the node a press had landed on and the engine dropped the click (mygo
// pointerUp: flagRemoved). Tester.Click presses and releases in one call, which
// is why the in-process tests passed while the real window did not.
//
// What a Tester can prove is the premise: the keys that decide a pane body's
// remake hold still while only the frame counter moves, and move when the state
// they draw moves. Whether a physical press survives is the real-machine gate:
// tools/realapp/probe/controls_activate.py.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
)

func TestPaneBodyKeysHoldStillUntilTheStateMoves(t *testing.T) {
	a, _ := s14App(t)
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	// Every pane in the slice the hit layer covers. A pane whose key folds the
	// frame counter or a wall-clock reading into its string is a pane body
	// remade between the press and its release.
	for _, p := range []panel{panelOverview, panelLedger, panelObjects, panelCommands, panelFiles} {
		a.panel.Set(p)
		tt.Frame()
		before := a.paneBodyKey()
		tick := a.tick.Peek()
		for i := 0; i < 5; i++ {
			tt.Frame()
		}
		if a.tick.Peek() == tick {
			t.Fatalf("pane %d: the frame counter stayed at %d, so the frames proved nothing", p, tick)
		}
		if got := a.paneBodyKey(); got != before {
			t.Fatalf("pane %d body key moved across five idle frames: %q -> %q", p, before, got)
		}
	}

	a.panel.Set(panelObjects)
	tt.Frame()
	before := a.paneBodyKey()
	edit(a, func() { a.pointSel = 1001 })
	if got := a.paneBodyKey(); got == before {
		t.Fatalf("objects pane body key ignored the selected point moving: %q", got)
	}

	a.panel.Set(panelFiles)
	tt.Frame()
	before = a.paneBodyKey()
	edit(a, func() { a.fileDir = "download" })
	if got := a.paneBodyKey(); got == before {
		t.Fatalf("files pane body key ignored the direction filter moving: %q", got)
	}

	a.panel.Set(panelLedger)
	tt.Frame()
	before = a.paneBodyKey()
	a.Rows.Append(ledger.Row{Seq: 1, Dir: ledger.Rx, Length: 14})
	if got := a.paneBodyKey(); got == before {
		t.Fatalf("ledger pane body key ignored a frame arriving: %q", got)
	}
}

// TestOverviewModifySurvivesIdleFrames presses 修改, lets frames run, and only
// then releases: a press still lands on the node it pressed when the pane body
// holds still between the two.
func TestOverviewModifySurvivesIdleFrames(t *testing.T) {
	a, _ := s14App(t)
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	r, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionModify))
	if !ok {
		t.Fatal("概览 drew no 修改 button")
	}
	at := r.Center()
	tt.PressButton(at, 0, 1)
	for i := 0; i < 8; i++ {
		tt.Frame()
	}
	tt.ReleaseButton(at, 0)
	if !state(a, func() bool { return a.st.open }) {
		t.Fatal("a press on 修改 that spanned frames did not reach its handler")
	}
}

// TestOverviewUptimeStillTicks is the other half of taking the uptime out of
// overviewBodyKey: the row is bound to the frame counter, so the duration is
// drawn at the value it stands at now rather than frozen at the value the pane
// body was built with.
func TestOverviewUptimeStillTicks(t *testing.T) {
	a, _ := s14App(t)
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	needle, _, _ := strings.Cut(i18n.T(i18n.Default, i18n.OverviewUptime), "%")
	uptime := func() string {
		for _, s := range tt.Texts() {
			if strings.Contains(s, needle) {
				return s
			}
		}
		return ""
	}
	first := uptime()
	if first == "" {
		t.Fatalf("概览 drew no %q reading", needle)
	}
	deadline := time.Now().Add(4 * time.Second)
	for {
		time.Sleep(time.Second)
		tt.Frame()
		if got := uptime(); got != first {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("run-state reading stayed %q after a second: the bound value froze", first)
		}
	}
}
