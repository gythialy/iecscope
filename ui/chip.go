package ui

// statusChip is a state word on a container fill, used by the Agent access group
// for listening / port taken / token unwritable.
//
// The canvas pairs three inks with three fills. MyGo v1's Badge carries the
// theme's tint only, so it cannot say ok, warning and error apart; a Button is an
// action, not a read-only word. That is the recorded gap: a Box + Text on the
// palette's container pair, built here once rather than in the page. The leading
// dot is a Box, not a glyph, because a bullet is drawing and MyGo's icons are SVG.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

func statusChip(text string, bg, ink s.Color, dot bool) u.Element {
	var label u.Element
	u.Row().Style(s.Height(22), s.NoShrink(true), s.Padding(3, 9), s.Radius(999),
		s.Background(bg), s.Gap(6), s.Align(s.Center)).Children(func() {
		if dot {
			u.Row().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3), s.Background(ink))
		}
		label = u.Text(text).Style(s.FontSize(typeLabel), s.TextColor(ink), s.SingleLine(true))
	})
	return label
}

// pillHeight is the height of the canvas's pill in its .pill variant: contract
// chip.status draws the state word at 18 and this press-toggles one at 20.
// pillPadX is its inset, 7: a pill is narrower than a button's text tier and
// this is the one number that says so.
const (
	pillHeight = 20
	pillPadX   = 7
)

// pillButton is that pill as a control: the select-before-execute toggle and the
// 选择 press beside it. The pill's own height and inset, the field radius, the
// sunken ground and the hairline edge are the pill's; the ink is the state's —
// muted while the toggle is off, the body ink once it is on.
func pillButton[V u.StringValue](p palette, label V, ink s.Color, layout ...s.Attr) u.Element {
	return btn(label).Style(append([]s.Attr{
		s.Height(pillHeight), s.PaddingX(pillPadX), s.Radius(fieldRadius),
		s.Background(p.Sunken), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.TextColor(ink), s.FontSize(typeLabel),
	}, layout...)...)
}
