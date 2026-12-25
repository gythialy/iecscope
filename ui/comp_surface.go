package ui

// Surfaces: the fills, the radii and the chrome bands the canvas fixes.
//
// A page names the surface it draws and hands over only its own layout —
// width, grow, padding, gap — because the fill, the radius and a band's height
// belong to the component layer (contract components[], and the 06 style-leak
// gate polices exactly this boundary: a page that says Background(Panel) is a
// page that decided what a card looks like).
//
// A band is a row the canvas draws at a fixed height on a fixed ground: the
// topbar, a pane's filter bar, a table's header, the status bar. The page adds
// the border, the padding and the gap its own grid needs; the height and the
// ground are the component's.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

// surfaceCard is the canvas's card: the panel fill, its hairline edge and the
// card radius (contract card.group). In a page it is a group of readings, in a
// modal it is the dialog's own panel.
func surfaceCard(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Radius(cardRadius),
	}, layout...)...)
}

// paneCard is surfaceCard that fills the height its parent gives it: a pane
// drawn as one card (the workspace's reading column, the settings sheet's own).
func paneCard(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Height(s.Percent(100)), s.Background(p.Panel),
		s.BorderWidth(1), s.BorderColor(p.Hairline), s.Radius(cardRadius),
	}, layout...)...)
}

// dialogPanel is surfaceCard for the panel a DialogBase hands to its body: the
// element exists already, so it is styled rather than constructed. The size is
// the dialog's own (each dialog is one width), the skin is the card's.
func dialogPanel(p palette, panel u.Element, layout ...s.Attr) u.Element {
	return panel.Style(append([]s.Attr{
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Radius(cardRadius),
	}, layout...)...)
}

// drawerPanel is dialogPanel for a drawer: a sheet on the window's right edge
// that runs its full height, so it has square corners and one hairline edge
// rather than a card's four. The width is the drawer's own.
func drawerPanel(p palette, panel u.Element, layout ...s.Attr) u.Element {
	return panel.Style(append([]s.Attr{
		s.Height(s.Percent(100)), s.Radius(0), s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
	}, layout...)...)
}

// windowPanel is dialogPanel for a window: a card at the size the skeleton
// fixes for a window that stands on its own (settings, 760 × 700), so its height
// is that number rather than the parent's.
func windowPanel(p palette, panel u.Element, w, h float32, layout ...s.Attr) u.Element {
	return dialogPanel(p, panel, append([]s.Attr{s.Width(w), s.Height(h)}, layout...)...)
}

// sunkenCard is the canvas's sunken well inside a panel, at the card radius: a
// body the page separates from its sheet. It is not the settings group any more
// — that one is an outlined card (settingsGroup, difference 7-3).
func sunkenCard(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Background(p.Sunken), s.Radius(cardRadius),
	}, layout...)...)
}

// footerBand is a window's foot: contract settingsFooterH, full width, and it
// keeps its height — the row that carries 取消 and 保存.
func footerBand(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(settingsFooterH), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// paneBody is a pane that fills the height its parent gives it on the panel
// fill: the workspace's own surfaces.
func paneBody(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Height(s.Percent(100)), s.Background(p.Panel),
	}, layout...)...)
}

// panelFill is a pane on the panel ground with its hairline edge: the fill the
// boards give a pane whose size the parent already decides, so it has no height
// of its own.
func panelFill(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
	}, layout...)...)
}

// panelColumn is a column on the panel fill with no edge or height of its own:
// the fill the boards give a pane whose frame the parent draws.
func panelColumn(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{s.Background(p.Panel)}, layout...)...)
}

// brandMark is the window's mark: the accent square the app's initials are
// written in, 22px and rounded 6 (canvas .brand i).
func brandMark(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(22), s.Height(22), s.NoShrink(true), s.Radius(6),
		s.Background(p.Accent), s.Justify(s.Center), s.Align(s.Center),
	}, layout...)...)
}

// scrollArea is the box a pane gives part of the window's height to: the narrow
// inspector's card strip and the command ledger's results scroll inside it
// rather than pushing the rest of the window off. The height is a fraction of
// the frame, so it comes in from the caller.
func scrollArea(height float32, layout ...s.Attr) u.Element {
	return u.Box().Style(append([]s.Attr{
		s.Height(height), s.Overflow(s.Scroll),
	}, layout...)...)
}

// scrollAreaBoth is scrollArea for content that is wider than the pane as well as
// taller: the ledger's results table scrolls sideways in a narrow window.
func scrollAreaBoth(height float32, layout ...s.Attr) u.Element {
	return u.Box().Style(append([]s.Attr{
		s.Height(height), s.Overflow(s.ScrollBoth),
	}, layout...)...)
}

// pagePane is a pane on the page's own ground: the builder's column, which sits
// on the page surface rather than on a panel.
func pagePane(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{s.Background(p.Surface)}, layout...)...)
}

// pageRow is pagePane as a row: the objects view's working area, on the page
// ground with its tree, table and inspector inside it.
func pageRow(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{s.Background(p.Surface)}, layout...)...)
}

// noticeBand is the banner a pane states one thing in on a state's container
// fill: the unknown addresses counted under a point table. Which container —
// warning or error — is the state's, so the caller names it.
func noticeBand(bg s.Color, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.NoShrink(true), s.Width(s.Percent(100)), s.Background(bg),
	}, layout...)...)
}

// paneTitleHeight is the height of a pane's title band: the row a pane writes
// its category and its range in above the table it titles.
const paneTitleHeight = 36

// paneTitleBand is that band: full width on the panel ground, above a hairline.
func paneTitleBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(paneTitleHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
	}, layout...)...)
}

// paneFill is paneBody without a fill of its own: a pane that lets the surface
// behind it show (the workspace's rail and content columns).
func paneFill(layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{s.Height(s.Percent(100))}, layout...)...)
}

// sunkenPane is the sidebar's own column: the sunken ground the rail and the
// instance list sit on, full height.
func sunkenPane(p palette, layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Height(s.Percent(100)), s.Background(p.Sunken),
	}, layout...)...)
}

// topbarBand is the window's top bar: contract topbarHeight on the panel fill.
func topbarBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(topbarHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
	}, layout...)...)
}

// lightsRow is the window lights' room at the sidebar's top: the height the
// window's own title bar asks for, or the rail's floor, whichever is taller —
// the lights belong to the window, so this row is what drags it (canvas
// .side-top). The insets that keep clear of the lights stay with the caller.
func lightsRow(barHeight float32, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(max(sidebarLightsHeight, barHeight)),
		s.Width(s.Percent(100)), s.NoShrink(true),
	}, layout...)...)
}

// stripBand is the 40px band under a topbar: a sheet's title line and the
// workspace's strip, on the panel fill — the canvas's .toolbar is --surface,
// and the sunken ground under it belongs to the controls on it (a segmented
// track, a field), not to the band (difference 2-1).
func stripBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(stripHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
	}, layout...)...)
}

// statusBandRow is the window's status bar: contract statusHeight on the
// sunken ground.
func statusBandRow(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
	}, layout...)...)
}

// filterBand is a pane's filter bar: contract filterHeight on the sunken
// ground, the row the fields of one pane's filter sit in.
func filterBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
	}, layout...)...)
}

// paneFilterBand is filterBand on the panel ground: the header a pane draws for
// itself rather than the sunken bar a ledger's filter sits on.
func paneFilterBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Panel),
	}, layout...)...)
}

// hintBand is the 42px line a pane states one thing in on its own surface —
// the answer line above a station's points table. Same height as a filter bar,
// no sunken ground: it sits in the pane, not under it.
func hintBand(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// headBand is a table's header row: contract headerHeight on the sunken
// ground (contract table.head).
func headBand(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(headerHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
	}, layout...)...)
}

// dividerRow is the canvas's hairline: one pixel of outline-variant that
// separates two bands. The page passes the margin that places it.
func dividerRow(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(1), s.Background(p.Hairline),
	}, layout...)...)
}

// stateDot is the canvas's state marker: a filled circle in the state's ink.
// The contract draws it at two sizes — a 6–7px row marker beside a name and a
// 20–22px step marker — so the diameter is the one value the caller picks.
func stateDot(ink s.Color, size float32, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Radius(size / 2), s.Background(ink),
	}, layout...)...)
}

// well is the canvas's sunken well: the sunken ground with a hairline edge that
// a read-out sits on inside a panel. The radius is one of the contract's three
// named ones — btnRadius for a code line (the inspector's raw bytes, the config
// path), fieldRadius for a note a step states, cardRadius for a summary band —
// so the caller names the role and the component keeps the fill and the edge.
// The element is the caller's own, so it is styled rather than constructed.
func well(p palette, radius float32, el u.Element, layout ...s.Attr) u.Element {
	return el.Style(append([]s.Attr{
		s.Background(p.Sunken), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Radius(radius),
	}, layout...)...)
}

// stepMarker is the wizard's progress mark: the 22px circle that takes the
// accent once its step is reached and the sunken ground while it is still
// ahead. reached is a function because the answer moves: the step is a cell and
// the mark is one of the three states it follows. The word inside stays with
// the caller.
func stepMarker(p palette, reached func() bool, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true),
		s.Justify(s.Center), s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			if reached() {
				return s.Of(s.Background(p.Accent))
			}
			return s.Of(s.Background(p.Sunken))
		}),
	}, layout...)...)
}

// scrimInk is the modal backdrop's fill: a translucent layer over whatever is
// behind the dialog. It is the one colour the token set cannot carry — tokens
// are opaque roles and an overlay is not one (contract scan.why) — so the
// canvas's .scrim value is kept here, once, for every modal in the window.
func scrimInk() s.Attr { return s.Background(s.RGBA(15, 21, 24, 0.42)) }

// scrimBackdrop paints the backdrop a DialogBase hands to its body: the
// framework owns that element, so it is styled rather than constructed.
func scrimBackdrop(backdrop u.Element, layout ...s.Attr) u.Element {
	return backdrop.Style(append([]s.Attr{scrimInk()}, layout...)...)
}

// scrimBox is the same layer as an element the caller builds: the wizard mounts
// its modal through Overlay rather than DialogBase, so it draws the backdrop —
// the window's whole surface — and centres the panel in it.
func scrimBox(layout ...s.Attr) u.Element {
	return u.Box().Style(append([]s.Attr{
		s.Width(s.Percent(100)), s.Height(s.Percent(100)), scrimInk(),
	}, layout...)...)
}
