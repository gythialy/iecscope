package ui

// The context menu: the popup panel, its 26px items and the rule between two
// groups. Three menus open it — an instance's, its connections' and the pane
// switcher's — so the shape is written once, here, and a page contributes only
// its items (contract components[]: menu.panel, menu.item).

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

// menuPanelMinWidth is the popup panel's width floor. The board's .menu
// declares min-width:196px (SidebarMenus-A), and the longest item —
// 「在文件管理器中显示数据目录」 at typeData 12px — needs ~150px of text plus
// the panel's 5px padding and the item's 10px side padding, so 196 fits the
// sentence on one line with room to spare. Below a floor the panel sized to
// its widest item — and with unstated item geometry that was nothing, which
// is the two-pixel white strip the operator reported.
const menuPanelMinWidth = 196

// menuPanelStyle is the one panel look every no-look menu popup shares:
// the board's .menu padded surface. The width floor lives here so a menu
// can never again collapse to an empty frame around unmeasured items.
func menuPanelStyle(p palette) []s.Attr {
	return []s.Attr{
		s.MinWidth(menuPanelMinWidth),
		s.Padding(4), s.Radius(8), s.Background(p.Panel),
		s.BorderWidth(1), s.BorderColor(p.Hairline),
	}
}

// menuItemStyle is one context-menu row: the board's .mi, 26 high. The
// framework's MenuParts.Item() is lookless by contract — it supplies the
// role and the focus, and the height, the width and the text line all come
// from the app's style and its child Text. An item styled only with padding
// and a radius has no height of its own: the panel then sizes the empty
// frame, which is the thin white box the right-click menu opened as.
func menuItemStyle() []s.Attr {
	return []s.Attr{
		s.MinHeight(26), s.Padding(6, 10), s.Radius(6),
		s.Direction(s.Horizontal), s.Align(s.Center),
	}
}

// menuItemText is the child every menu item draws: the catalogue word at
// the body size, on one line, in the ink the item carries. MenuParts items
// have no label Text of their own, so the word must be drawn here or the
// item is a styled empty box.
func menuItemText(p palette, label string, danger bool) {
	ink := p.Text
	if danger {
		ink = p.Danger
	}
	u.Text(label).Style(
		s.FontSize(typeData), s.TextColor(ink), s.SingleLine(true))
}

// menuSeparator is the divider between menu groups: the board's 1px rule
// with breathing room, styled so it can never collapse to nothing — a
// lookless separator with no height is invisible, and the groups run
// together.
func menuSeparator() u.Element {
	return u.Box().Style(
		s.Height(1), s.Margin(4, 8), s.Background(paletteFor(false).Hairline))
}

// menuItemOf builds one styled, labelled menu item from the shared
// geometry: the instance menu, the connection menu and the topbar's more
// menu all call it, so the three can never drift apart again (the
// connection and more items once carried only padding and radius, and
// rendered as empty frames). danger paints the destructive item.
func menuItemOf(p palette, parts *u.MenuParts, label string, danger bool, fn func()) u.Element {
	it := parts.Item().Style(menuItemStyle()...).Label(label).OnClick(fn)
	it.Children(func() { menuItemText(p, label, danger) })
	return it
}
