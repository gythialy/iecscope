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
