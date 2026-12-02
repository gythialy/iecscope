package ui

// statusChip is a state word on a container fill, used by the Agent access group
// for listening / port taken / token unwritable.
//
// Checked against MyGo v0.10.0's inventory before composing it: ui.Badge is the
// official "short count or label", but it takes no colours — it always wears the
// theme's tint, so it cannot say ok, warning and error apart. ui.Toggle is a
// pressed button and ui.Button is an action; neither carries a read-only status
// word. That is the recorded gap: a Box + Text on the palette's container pair,
// built here once rather than in the page. The leading dot is a Box, not a glyph,
// because a bullet is drawing and MyGo's icons are SVG.

import u "github.com/egoist/mygo/ui"

func statusChip(c *u.Context, text string, bg, ink u.Color, dot bool) {
	u.Row(c).Height(22).Padding(3, 9).Radius(999).Background(bg).Shrink(0).Gap(6).
		AlignItems(u.Center).Children(func() {
		if dot {
			u.Row(c).Width(6).Height(6).Radius(999).Background(ink).Shrink(0)
		}
		u.Text(c, text).FontSize(typeHint).TextColor(ink)
	})
}
