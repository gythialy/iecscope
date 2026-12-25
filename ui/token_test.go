package ui

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
)

// canvasCSS is the source of truth for colour: generated from the contract.
// board.css used to carry a copy; it now only holds the shadow.
const canvasCSS = "../artifacts/iecscope-mvp-桌面界面/project/tokens.css"

// readTokens parses tokens.css into scheme → token → "#rrggbb": :root is the
// light scheme, the inner :root:not([data-theme="light"]) under the dark media
// query is the dark one. Comments and non-colour values are skipped.
func readTokens(t *testing.T) map[string]map[string]string {
	t.Helper()
	f, err := os.Open(canvasCSS)
	if err != nil {
		t.Fatalf("the canvas is the source of truth and must be readable: %v", err)
	}
	defer func() { _ = f.Close() }()

	out := map[string]map[string]string{"light": {}, "dark": {}}
	scheme := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch line {
		case ":root {":
			scheme = "light"
			continue
		case `:root:not([data-theme="light"]) {`:
			scheme = "dark"
			continue
		case "}":
			scheme = ""
			continue
		}
		if scheme == "" || !strings.HasPrefix(line, "--") {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSuffix(strings.TrimSpace(value), ";")
		if !strings.HasPrefix(value, "#") {
			continue
		}
		out[scheme][strings.TrimPrefix(name, "--")] = strings.ToLower(value)
	}
	return out
}

// TestPaletteIsTheCanvas is the drift guard: every role the view paints must be
// the exact value its board paints, per scheme. Light and dark are checked
// separately — one is never derived from the other.
func TestPaletteIsTheCanvas(t *testing.T) {
	tokens := readTokens(t)

	// field is the palette member, token the canvas custom property it carries.
	pairs := []struct {
		field string
		token string
		value func(palette) s.Color
	}{
		{"Surface", "bg", func(p palette) s.Color { return p.Surface }},
		{"Panel", "surface", func(p palette) s.Color { return p.Panel }},
		{"Sunken", "surface-2", func(p palette) s.Color { return p.Sunken }},
		{"Pressed", "surface-3", func(p palette) s.Color { return p.Pressed }},
		{"Hairline", "hair", func(p palette) s.Color { return p.Hairline }},
		{"Field", "outline", func(p palette) s.Color { return p.Field }},
		{"OutlineVar", "outline-var", func(p palette) s.Color { return p.OutlineVar }},
		{"Text", "on-surface", func(p palette) s.Color { return p.Text }},
		{"TextMuted", "on-surface-var", func(p palette) s.Color { return p.TextMuted }},
		{"Accent", "primary", func(p palette) s.Color { return p.Accent }},
		{"OnAccent", "on-primary", func(p palette) s.Color { return p.OnAccent }},
		{"Selection", "select", func(p palette) s.Color { return p.Selection }},
		{"RailActive", "secondary-container", func(p palette) s.Color { return p.RailActive }},
		{"RailInk", "on-secondary-container", func(p palette) s.Color { return p.RailInk }},
		{"Danger", "err", func(p palette) s.Color { return p.Danger }},
		{"Warning", "warn", func(p palette) s.Color { return p.Warning }},
		{"Success", "ok", func(p palette) s.Color { return p.Success }},
		{"Tx", "accent-tx", func(p palette) s.Color { return p.Tx }},
		{"Rx", "accent-rx", func(p palette) s.Color { return p.Rx }},
		// State containers (F11.13's chips): fill and its own ink, per scheme.
		{"OkBG", "ok-container", func(p palette) s.Color { return p.OkBG }},
		{"OkInk", "on-ok-container", func(p palette) s.Color { return p.OkInk }},
		{"WarnBG", "warn-container", func(p palette) s.Color { return p.WarnBG }},
		{"WarnInk", "on-warn-container", func(p palette) s.Color { return p.WarnInk }},
		{"ErrBG", "err-container", func(p palette) s.Color { return p.ErrBG }},
		{"ErrInk", "on-err-container", func(p palette) s.Color { return p.ErrInk }},
	}

	for _, scheme := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		p := paletteFor(scheme.dark)
		for _, pair := range pairs {
			want, ok := tokens[scheme.name][pair.token]
			if !ok {
				t.Errorf("%s: the canvas has no --%s", scheme.name, pair.token)
				continue
			}
			if got := rgb(side(pair.value(p), scheme.dark)); got != want {
				t.Errorf("%s: %s is %s, the canvas says --%s %s",
					scheme.name, pair.field, got, pair.token, want)
			}
		}
	}
}

// TestTextPairsStayAboveAA measures the pairs that carry words. The canvas was
// drawn to 4.5:1 and the view must not drift below it, including at the small
// sizes the ledger uses.
func TestTextPairsStayAboveAA(t *testing.T) {
	pairs := []struct {
		name string
		fg   func(palette) s.Color
		bg   func(palette) s.Color
	}{
		{"text on page", func(p palette) s.Color { return p.Text }, func(p palette) s.Color { return p.Surface }},
		{"text on panel", func(p palette) s.Color { return p.Text }, func(p palette) s.Color { return p.Panel }},
		{"muted on panel", func(p palette) s.Color { return p.TextMuted }, func(p palette) s.Color { return p.Panel }},
		{"muted on page", func(p palette) s.Color { return p.TextMuted }, func(p palette) s.Color { return p.Surface }},
		{"muted on sunken", func(p palette) s.Color { return p.TextMuted }, func(p palette) s.Color { return p.Sunken }},
		{"field label on panel", func(p palette) s.Color { return p.Field }, func(p palette) s.Color { return p.Panel }},
		{"accent on panel", func(p palette) s.Color { return p.Accent }, func(p palette) s.Color { return p.Panel }},
		{"accent on page", func(p palette) s.Color { return p.Accent }, func(p palette) s.Color { return p.Surface }},
		{"on-accent on accent", func(p palette) s.Color { return p.OnAccent }, func(p palette) s.Color { return p.Accent }},
		{"danger on panel", func(p palette) s.Color { return p.Danger }, func(p palette) s.Color { return p.Panel }},
		{"warning on panel", func(p palette) s.Color { return p.Warning }, func(p palette) s.Color { return p.Panel }},
		{"success on panel", func(p palette) s.Color { return p.Success }, func(p palette) s.Color { return p.Panel }},
		{"tx on panel", func(p palette) s.Color { return p.Tx }, func(p palette) s.Color { return p.Panel }},
		{"rx on panel", func(p palette) s.Color { return p.Rx }, func(p palette) s.Color { return p.Panel }},
		{"text on selection", func(p palette) s.Color { return p.Text }, func(p palette) s.Color { return p.Selection }},
		{"accent on selection", func(p palette) s.Color { return p.Accent }, func(p palette) s.Color { return p.Selection }},
		{"accent on rail active", func(p palette) s.Color { return p.Accent }, func(p palette) s.Color { return p.RailActive }},
		{"ok ink on ok container", func(p palette) s.Color { return p.OkInk }, func(p palette) s.Color { return p.OkBG }},
		{"warn ink on warn container", func(p palette) s.Color { return p.WarnInk }, func(p palette) s.Color { return p.WarnBG }},
		{"err ink on err container", func(p palette) s.Color { return p.ErrInk }, func(p palette) s.Color { return p.ErrBG }},
	}

	for _, scheme := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		p := paletteFor(scheme.dark)
		for _, pair := range pairs {
			fg := side(pair.fg(p), scheme.dark)
			bg := side(pair.bg(p), scheme.dark)
			if r := contrast(fg, bg); r < 4.5 {
				t.Errorf("%s: %s is %.2f:1, below 4.5:1", scheme.name, pair.name, r)
			}
		}
	}
}

// rgb renders a colour as the lowercase "#rrggbb" the canvas writes.
func rgb(c s.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// side reads one half of a paired colour. s.LightDark stores the pair as a
// token, so R/G/B are zero until the scheme is chosen — which is the whole
// point of pairing, and why a test that reads the raw fields sees black.
func side(c s.Color, dark bool) s.Color {
	light, darkSide, ok := c.Pair()
	if !ok {
		return c
	}
	if dark {
		return darkSide
	}
	return light
}

// contrast is the WCAG ratio between two opaque colours.
func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(c s.Color) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

// TestScaleMatchesTheCanvas keeps the density tokens honest. It only asserts the
// sizes the canvas actually fixes; a table header height is not one of them, so
// it lives in the exceptions table instead of being invented here.
func TestScaleMatchesTheCanvas(t *testing.T) {
	cases := []struct {
		name     string
		got      float32
		canvas   string
		expected float32
	}{
		// Skeleton §1/§2: 顶栏 44 / 工具栏 40 / 侧栏 240 / 状态栏 28.
		// rail 72 is gone — the view switch moved into the toolbar.
		{"topbar", topbarHeight, "顶栏 44", 44},
		{"strip", stripHeight, "工具栏 40", 40},
		{"sidebar", sidebarWidth, "侧栏 240", 240},
		{"status", statusHeight, "状态栏 28", 28},
		{"row", rowHeight, "列表行 30", 30},
		{"tableRow", tableRowHeight, "表格行 24", 24},
		// The scale's three steps the canvas fixes by name: a settings page's
		// heading (ui.css .pane-h 17), body copy (body{font-size:var(--fs)} 14)
		// and the hint under a field (11, which is also the floor).
		{"pageTitle", typePageTitle, "页标题 17 (.pane-h)", 17},
		{"body", typeBody, "正文 14 (--fs)", 14},
		{"hint", typeHint, "提示 11", 11},
	}
	for _, c := range cases {
		if c.got != c.expected {
			t.Errorf("%s = %g, the canvas draws %s", c.name, c.got, c.canvas)
		}
	}
}
