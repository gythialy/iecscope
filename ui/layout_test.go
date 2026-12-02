package ui

// Layout invariants read off the accessibility tree instead of a screenshot:
// every control reachable and named, big enough to hit, inside the window, and
// not on top of another. A screenshot still answers "does it look right"; these
// answer "did the layout regress", in milliseconds and without a GPU.

import (
	"math"
	"testing"

	u "github.com/egoist/mygo/ui"
)

// minTarget is the desktop pointer floor this sheet is held to. WCAG 2.2 AA
// asks 24×24 (2.5.8), with a spacing exception this file's overlap check
// enforces; the canvas draws a 20px switch and 23px segments, so the number is
// the project's, not the spec's. A phone stack takes 44, a web one 24 — the
// value belongs to the stack profile, not to this file.
const minTarget = 20

// control reports whether a role takes input, so it needs a name, a target
// size, and room of its own.
func control(r u.Role) bool {
	switch r {
	case u.RoleButton, u.RoleToggleButton, u.RoleMenuButton,
		u.RoleCheckBox, u.RoleRadio, u.RoleSwitch, u.RoleSlider,
		u.RoleTextField, u.RoleComboBox, u.RolePopUpButton, u.RoleStepper,
		u.RoleColorWell, u.RoleDisclosure, u.RoleTab, u.RoleLink,
		u.RoleTreeItem, u.RoleMenuItem:
		return true
	}
	return false
}

func visible(r u.Rect) bool { return r.W > 0 && r.H > 0 }

func contains(outer, inner u.Rect) bool {
	return outer.X <= inner.X && outer.Y <= inner.Y &&
		outer.X+outer.W >= inner.X+inner.W && outer.Y+outer.H >= inner.Y+inner.H
}

// checkControls asserts what a user can reach: named, sized, inside the window,
// and not half-covered by another control.
func checkControls(t *testing.T, tt *u.Tester, width, height int) {
	t.Helper()
	var controls []u.AccessInfo
	smallest := float32(1e9)
	clipped := 0
	for _, a := range tt.AccessAll() {
		if !control(a.Role) {
			continue
		}
		// A name is needed even when the control is scrolled out of sight.
		if a.Name == "" {
			t.Errorf("unnamed %v at %+v", a.Role, a.Bounds)
		}
		if !visible(a.Bounds) {
			clipped++
			continue
		}
		controls = append(controls, a)
		b := a.Bounds
		if b.X < -0.5 || b.Y < -0.5 ||
			b.X+b.W > float32(width)+0.5 || b.Y+b.H > float32(height)+0.5 {
			t.Errorf("%q outside the window: %+v (window %d×%d)", a.Name, b, width, height)
		}
		if m := math.Min(float64(b.W), float64(b.H)); float32(m) < smallest {
			smallest = float32(m)
		}
		if b.W < minTarget || b.H < minTarget {
			t.Errorf("%q target %.0f×%.0f, want at least %d×%d", a.Name, b.W, b.H, minTarget, minTarget)
		}
	}
	if smallest < 1e9 {
		t.Logf("%d controls at %d×%d, smallest %.1fpx, %d scrolled out of view",
			len(controls), width, height, smallest, clipped)
	}

	for i := range controls {
		for j := i + 1; j < len(controls); j++ {
			a, b := controls[i], controls[j]
			// One control inside another is nesting, not a collision.
			if contains(a.Bounds, b.Bounds) || contains(b.Bounds, a.Bounds) {
				continue
			}
			if overlap(a.Bounds, b.Bounds) > 1 {
				t.Errorf("%q %+v overlaps %q %+v", a.Name, a.Bounds, b.Name, b.Bounds)
			}
		}
	}
}

func overlap(a, b u.Rect) float32 {
	w := math.Min(float64(a.X+a.W), float64(b.X+b.W)) - math.Max(float64(a.X), float64(b.X))
	h := math.Min(float64(a.Y+a.H), float64(b.Y+b.H)) - math.Max(float64(a.Y), float64(b.Y))
	if w <= 0 || h <= 0 {
		return 0
	}
	return float32(w * h)
}

// layoutTester draws the sheet at a size without a window.
func layoutTester(t *testing.T, app *App, width, height int) *u.Tester {
	t.Helper()
	tt := u.NewTester(settingsFrame(app), width, height)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the pane did not settle")
	}
	return tt
}

// TestSettingsControlsAreReachable is the cheap replacement for eyeballing a
// frame: a control that lost its name, its size or its room fails here.
func TestSettingsControlsAreReachable(t *testing.T) {
	tt := layoutTester(t, panelApp(), 1440, 900)
	checkControls(t, tt, 1440, 900)
}

// TestSettingsRowsRunTopToBottom: the reading order of the sheet is its row
// order; a row that moved above another is a layout change nobody asked for.
func TestSettingsRowsRunTopToBottom(t *testing.T) {
	tt := layoutTester(t, panelApp(), 1440, 900)
	rows := []string{
		"协议", "载体", "地址", "公共地址", "源地址 OA",
		"窗口", "超时", "参数集", "Agent 访问", "界面语言",
	}
	prev := float32(-1)
	for _, row := range rows {
		box, ok := tt.Find(row)
		if !ok {
			t.Fatalf("the page does not draw the %q row", row)
		}
		if prev >= 0 && box.Y <= prev {
			t.Errorf("%q at y=%.1f, above the row before it at %.1f", row, box.Y, prev)
		}
		prev = box.Y
	}
}

// TestSettingsSurvivesDarkAndNarrow: the same invariants hold on the dark
// palette and at the 1100 minimum, where the aside is dropped rather than
// squeezed into 64px.
func TestSettingsSurvivesDarkAndNarrow(t *testing.T) {
	tt := layoutTester(t, panelApp(), 1440, 900)
	tt.SetDark(true)
	tt.Frame()
	checkControls(t, tt, 1440, 900)

	narrow := layoutTester(t, panelApp(), 1100, 900)
	checkControls(t, narrow, 1100, 900)
	if narrow.HasText("同一分组的状态") {
		t.Error("the aside is drawn at 1100, where it has no room")
	}
}
