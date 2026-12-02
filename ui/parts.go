package ui

// The small shapes the window repeats: a pill, a label/value readout and the
// 30px topbar button. They live here so a page composes them instead of
// rebuilding the same Row and Text.

import (
	u "github.com/egoist/mygo/ui"
)

// pillStyle is what tells the three pills apart: the state chip is a dot and a
// label, the type badge is a short mono run, and the status chip is a shorter
// height.
type pillStyle struct {
	Ink, BG              u.Color
	Height, PadX, Radius float32
	Font                 float32
	Dot, Bold, Mono      bool
}

func pill(c *u.Context, label string, s pillStyle) {
	u.Row(c).Height(s.Height).Shrink(0).Padding(0, s.PadX).Gap(5).Radius(s.Radius).
		Background(s.BG).AlignItems(u.Center).Children(func() {
		if s.Dot {
			u.Row(c).Width(6).Height(6).Shrink(0).Radius(3).Background(s.Ink)
		}
		t := u.Text(c, label).FontSize(s.Font).TextColor(s.Ink)
		if s.Mono {
			t = t.Font("monospace")
		}
		if s.Bold {
			t.Bold()
		}
	})
}

// readoutStyle is the label/value row in its four uses: the strip's compact
// pair, the status bar's bold value, and the inspector's two 58px columns.
type readoutStyle struct {
	LabelWidth, Gap                  float32
	LabelSize, ValueSize             float32
	Mono, BoldLabel, BoldValue, Fill bool
}

func readout(c *u.Context, p palette, label, value string, s readoutStyle) {
	if s.Gap == 0 {
		s.Gap = 5
	}
	row := u.Row(c).Gap(s.Gap).AlignItems(u.Baseline).Shrink(0)
	if s.Fill {
		row = row.FillWidth()
	}
	row.Children(func() {
		lt := u.Text(c, label).Shrink(0).FontSize(s.LabelSize).TextColor(p.TextMuted)
		if s.LabelWidth > 0 {
			lt = lt.Width(s.LabelWidth)
		}
		if s.BoldLabel {
			lt.Bold()
		}
		vt := u.Text(c, value).FontSize(s.ValueSize).TextColor(p.Text)
		if s.Mono {
			vt = vt.Font("monospace")
		}
		if s.BoldValue {
			vt.Bold()
		}
		if s.Fill {
			vt.SingleLine().Ellipsis("…")
		}
	})
}

// toolbarButton is the 30px icon control the topbar uses. It returns the
// element so a caller can either read Clicked or attach a popover menu.
func (a *App) toolbarButton(c *u.Context, p palette, icon *u.SVG, name string) u.Element {
	b := u.ButtonBase(c).Label(name).Tooltip(name).Width(30).Height(30).Shrink(0).
		Radius(8).Justify(u.Center).AlignItems(u.Center)
	b.Children(func() {
		u.Icon(c, icon).FontSize(17).TextColor(p.TextMuted)
	})
	return b
}
