package ui

// The small shapes the window repeats: a pill, a label/value readout and the
// 30px topbar button. They live here so a page composes them instead of
// rebuilding the same Row and Text.
//
// Under MyGo v1 a style is a value built once and handed to Style(), so the
// shapes below take the values they vary and build the attributes then.

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

// pillStyle is what tells the three pills apart: the state chip is a dot and a
// label, the type badge is a short mono run, and the status chip is a shorter
// height.
type pillStyle struct {
	Ink, BG      s.Color
	Height, PadX float32
	Radius, Font float32
	Dot, Bold    bool
	Mono         bool
	// Tooltip carries the id a flow watches when the pill is one (S10.4). A
	// pill has no label of its own beyond the word it shows, and that word is
	// the state, not an identifier.
	Tooltip string
	// Desc is the same id as an accessibility description, without the
	// tooltip: a machine's name for the pill is not something to show the
	// operator on hover.
	Desc []string
}

// btn is the text-button helper: the contract's button geometry (30 high,
// padX 12, radius 6) applied once. Callers stack further Style on top;
// later styles win, so local overrides stay possible.
func btn[V u.StringValue](label V) u.Element {
	return u.Button(label).Style(
		s.Height(btnHeight), s.PaddingX(btnPadX), s.Radius(btnRadius),
		s.NoShrink(true))
}

func primaryBtn[V u.StringValue](label V) u.Element {
	return u.PrimaryButton(label).Style(
		s.Height(btnHeight), s.PaddingX(btnPadX), s.Radius(btnRadius),
		s.NoShrink(true))
}

// sendButton is the accent-filled button: the one control a row fills with the
// primary colour and writes its label in on-primary — the command row's 发送.
// The width is the row's own, so it stays with the caller.
func sendButton[V u.StringValue](p palette, label V) u.Element {
	return btn(label).Style(s.TextColor(p.OnAccent), s.Background(p.Accent))
}

// closeButton is the sheet's 关闭 control: contract button.icon's .tb variant
// (26px), the one place the canvas draws a text × as small as a toolbar glyph.
func closeButton[V u.StringValue](label V) u.Element {
	return btn(label).Style(s.Width(26), s.Height(26), s.NoShrink(true))
}

// dangerBtn is the destructive text button: the 28px height of a dialog's own
// row, outlined and inked in the error colour, which is how the canvas draws
// 删除 beside 取消 (the instance settings drawer).
func dangerBtn[V u.StringValue](p palette, label V) u.Element {
	return btn(label).Style(s.Padding(0, 16), s.Height(28), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
}

// compactBtn is btn two pixels shorter: the 28px text button a toolbar holds
// beside its select and its fields (the sets row's 另存为 / 删除) — the height
// the row gives a button that is not the primary one.
func compactBtn[V u.StringValue](label V) u.Element {
	return btn(label).Style(s.Padding(0, 12), s.Height(28), s.NoShrink(true))
}

func pill(label string, st pillStyle) {
	row := u.Row().Style(s.Height(st.Height), s.NoShrink(true),
		s.PaddingY(0), s.PaddingX(st.PadX),
		s.Gap(5), s.Radius(st.Radius),
		s.Background(st.BG), s.Align(s.Center))
	if st.Tooltip != "" {
		row = row.Tooltip(st.Tooltip)
	}
	row.Children(func() {
		if st.Dot {
			u.Row().Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3), s.Background(st.Ink))
		}
		attrs := []s.Attr{s.FontSize(st.Font), s.TextColor(st.Ink)}
		if st.Mono {
			attrs = append(attrs, s.Font("monospace"))
		}
		if st.Bold {
			attrs = append(attrs, s.FontWeight(s.Bold))
		}
		txt := u.Text(label).Style(attrs...)
		// The description goes on the text, not the group around it: a group
		// with no role is folded away, and what it said with it.
		for _, d := range st.Desc {
			txt = txt.Description(d)
		}
	})
}

// segmentedKey is the canvas's switch: a sunken track with the chosen segment
// lifted onto the panel colour. MyGo's Segmented paints the choice in the
// theme's selection colour, which the canvas keeps for rows, so the look is
// built on SegmentedBase and the radio semantics stay with the framework.
// key names the cell its choice lives in; pass the same key to segCell to
// read it back.
func (a *App) segmentedKey(p palette, selected *int, key, label string, labels ...string) u.Element {
	return a.segmentedImpl(p, selected, key, label, labels...)
}

func (a *App) segmentedImpl(p palette, selected *int, key, label string, labels ...string) u.Element {
	// v1's segmented control takes a signal, not a pointer: the bridge keeps the
	// caller's *int as the truth and copies the choice back on every change.
	// The cell is made once per control and kept; the copy back into *selected
	// happens on the next read, not through a watch — a watch registered here
	// would be registered again every time the body runs.
	cell := a.segCell(selected, key)
	return a.segmentedOnCellKey(p, cell, *selected, label, key, labels...)
}

// segmentedSignal is segmented over a cell the caller made and keeps.
func (a *App) segmentedSignal(p palette, cell *u.Signal[int], label string, labels ...string) u.Element {
	return a.segmentedOnCell(p, cell, cell.Peek(), label, labels...)
}

func (a *App) segmentedOnCell(p palette, cell *u.Signal[int], chosenIndex int, label string, labels ...string) u.Element {
	return a.segmentedOnCellKey(p, cell, chosenIndex, label, "", labels...)
}

func (a *App) segmentedOnCellKey(p palette, cell *u.Signal[int], chosenIndex int, label, key string, labels ...string) u.Element {
	seg := u.SegmentedBase(cell)
	// The group carries the control's name; each segment carries its own word as
	// its accessible name, which is what makes a step able to find one.
	seg.Group.Style(s.Padding(segPadding), s.Gap(segGap), s.Radius(segTrackRadius), s.Background(p.Sunken), s.Align(s.Center))
	if label != "" {
		seg.Group.Label(label)
	}
	// The segments are built inside the track, not beside it: a widget built in
	// the ambient parent lands in the caller's row, which stacks the segments
	// down a column instead of laying them across.
	seg.Group.Children(func() {
		for i, name := range labels {
			chosen := i == chosenIndex
			segEl := seg.Segment().Style(s.Height(segHeight), s.PaddingX(segPadX), s.MinWidth(segMinWidth), s.Radius(fieldRadius))
			segEl.Label(name)
			// Checked is bound per segment to the cell, not only painted:
			// the choice base binds its own Checked(sel.Is(i)) at Segment()
			// time (beta.9 tabs.go choiceBase.item), but when this body
			// REBUILDS in place (DynamicOn remakes the settings body on a
			// page switch; the main window's panes remake on a view
			// switch) the reused segment nodes keep the state bit the
			// framework's earlier binding set, and the new binding — made
			// against the new Segment element — is the only one that can
			// clear it. Binding Checked(cell==i) here rebinds every
			// segment on every build, so exactly one reads checked after
			// any rebuild (batch-1 probe: without this, a press followed
			// by an in-place rebuild left TWO segments reading checked).
			// It agrees with the framework's binding by construction —
			// same cell, same index — so this is a rebind, not a second
			// competing answer; radio semantics stay the framework's.
			segEl.Checked(func() bool { return cell.Get() == i })
			// The chosen segment's state is the choice base's own: it is a radio
			// group, so "which one is on" is Checked, not Selected, and writing
			// AccessSelected here would be a second, competing answer. What the
			// segment needs from this loop is its word and its emphasis. The
			// build-time index still drives the emphasis paint (chosenIndex
			// comes from the caller's *selected, refreshed by flushCells),
			// which settles one frame after a press — the Checked binding
			// above is what automation reads, and it follows the cell at once.
			if chosen {
				segEl = segEl.Style(s.Background(p.Panel),
					s.BorderWidth(1), s.BorderColor(p.OutlineVar))
			}
			segEl.Children(func() {
				// A segment's label is short by construction; letting it wrap turns
				// a switch into a stack of words.
				t := u.Text(name).Style(s.FontSize(typeCaption), s.SingleLine(true))
				if chosen {
					t.Style(s.FontWeight(s.Bold), s.TextColor(p.Text))
				} else {
					t.Style(s.TextColor(p.TextMuted))
				}
			})
		}
	})
	// The press itself, not an effect: OnChange runs as the widget sets the
	// cell from the user's input, so hooks (and the view switch) fire on the
	// press even when an effect would be gated or already torn down.
	seg.Group.OnChange(func() {
		v := cell.Peek()
		if h := a.segHooks[key]; h != nil {
			h(v)
		}
		if key == "" {
			a.applyViewChoice(v)
		}
	})
	return seg.Group
}

// readoutStyle is the label/value row in its four uses: the strip's compact
// pair, the status bar's bold value, and the inspector's two 58px columns.
type readoutStyle struct {
	LabelWidth, Gap                  float32
	LabelSize, ValueSize             float32
	Mono, BoldLabel, BoldValue, Fill bool
	// Desc rides the value as its accessibility description.
	Desc string
}

func readout(p palette, label, value string, st readoutStyle) {
	readoutAt(p, label, value, st)
}

func readoutAt[T u.StringValue](p palette, label string, value T, st readoutStyle) {
	if st.Gap == 0 {
		st.Gap = 5
	}
	row := u.Row().Style(s.Gap(st.Gap), s.NoShrink(true))
	if st.Fill {
		row = row.Style(s.Width(s.Percent(100)))
	}
	row.Children(func() {
		lattrs := []s.Attr{s.NoShrink(true), s.FontSize(st.LabelSize), s.TextColor(p.TextMuted)}
		if st.LabelWidth > 0 {
			lattrs = append(lattrs, s.Width(st.LabelWidth))
		}
		if st.BoldLabel {
			lattrs = append(lattrs, s.FontWeight(s.Bold))
		}
		u.Text(label).Style(lattrs...)

		vattrs := []s.Attr{s.FontSize(st.ValueSize), s.TextColor(p.Text)}
		if st.Mono {
			vattrs = append(vattrs, s.Font("monospace"))
		}
		if st.BoldValue {
			vattrs = append(vattrs, s.FontWeight(s.Bold))
		}
		if st.Fill {
			vattrs = append(vattrs, s.SingleLine(true), s.Ellipsis("…"))
		}
		val := u.Text(value).Style(vattrs...)
		if st.Desc != "" {
			val.Description(st.Desc)
		}
	})
}

// toolbarButton is the 30px icon control the topbar uses. It returns the
// element so a caller can attach a press handler or a popover menu.
func toolbarButton(p palette, icon *u.SVG, name string) u.Element {
	// A basis as well as a width: a flex child with grow 0 and shrink 0 still
	// starts from its basis, and a row that ran out of room was laying it out
	// from zero.
	b := u.ButtonBase().Label(name).Tooltip(name).Style(toolbarButtonStyle()...)
	b.Children(func() { toolbarGlyph(p, icon) })
	return b
}

// toolbarButtonStyle is the 30px square the topbar's controls are drawn in
// (contract button.icon): a fixed width, a fixed basis, and the 8px radius.
func toolbarButtonStyle() []s.Attr {
	return []s.Attr{
		s.Width(30), s.MinWidth(30), s.MaxWidth(30), s.Basis(30),
		s.Height(30), s.NoShrink(true), s.Radius(8),
		s.Justify(s.Center), s.Align(s.Center),
	}
}

// toolbarGlyph is the glyph inside a toolbar button. The icon is the button's
// only child, so its width is the button's: a 17px box that can neither shrink
// nor grow, or the press target is as narrow as the glyph.
func toolbarGlyph(p palette, icon *u.SVG) {
	u.Icon(icon).Style(
		s.Width(17), s.MinWidth(17), s.MaxWidth(17),
		s.Height(17), s.MinHeight(17), s.MaxHeight(17),
		s.NoShrink(true), s.FontSize(17), s.TextColor(p.TextMuted))
}

// toolbarTrigger is toolbarButton for a Menu's own trigger: the framework owns
// that element, so it is styled rather than constructed, and its glyph is added
// as the one child. It is the same 30px square as its neighbours in the bar.
func toolbarTrigger(p palette, trigger u.Element, icon *u.SVG) u.Element {
	trigger.Style(toolbarButtonStyle()...)
	trigger.Children(func() { toolbarGlyph(p, icon) })
	return trigger
}

// foldBtn is the disclosure control: the ▸/▾ a pane folds a block behind. The
// canvas draws it at 22 high with an 8px inset; a caller that needs a floor
// (44 in a row of its own) passes MinWidth.
func foldBtn[V u.StringValue](label V, layout ...s.Attr) u.Element {
	return btn(label).Style(append([]s.Attr{
		s.Height(22), s.PaddingX(8),
	}, layout...)...)
}

// crumbBtn is the breadcrumb's control: a button with no box of its own on the
// panel ground — the instance name a press returns to the sheet.
func crumbBtn[V u.StringValue](p palette, label V, layout ...s.Attr) u.Element {
	return btn(label).Style(append([]s.Attr{
		s.BorderWidth(0), s.Background(p.Panel),
		s.TextColor(p.Text), s.FontSize(typeLabel),
	}, layout...)...)
}

// sidebarActionSize is the 22px square a sidebar row's actions are drawn at: two
// of them and the 1px gap fit a 30px row, which is why the actions are icon
// buttons with a tooltip rather than two words (S14.1–3).
const sidebarActionSize = 22

// squareButton is the icon-only button: a square target with a 4px rounding
// that centres the one glyph inside it. The canvas draws it at two sizes — the
// sidebar row's 22px action and the 20px plus beside 实例 — so the size is the
// variant the caller names.
func squareButton(size float32, layout ...s.Attr) u.Element {
	return u.ButtonBase().Style(append([]s.Attr{
		s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(4),
		s.Justify(s.Center), s.Align(s.Center),
	}, layout...)...)
}

// sideAction is squareButton at the row's size with the pressed tint: what a 30px
// sidebar row reveals on hover.
func sideAction(p palette, layout ...s.Attr) u.Element {
	return squareButton(sidebarActionSize,
		append(layout, s.Hover(s.Background(p.Pressed)))...)
}

// dangerAction is sideAction for the destructive control: the pointer brings
// out the error container and turns the ink to danger, which is the only pair
// the canvas paints for a delete in a sidebar row.
func dangerAction(p palette) u.Element {
	return squareButton(sidebarActionSize,
		s.Hover(s.Background(p.ErrBG), s.TextColor(p.Danger)))
}

// navIcon is the sidebar's 15px glyph: the folder, the two-card client and the
// settings pages' own marks are all drawn at this size (canvas .side-item
// .fold-ico). The ink is the caller's — muted for the tree, accent for the
// chosen page — and so is whether the glyph may be squeezed.
func navIcon(icon *u.SVG, ink s.Color, layout ...s.Attr) u.Element {
	return u.Icon(icon).Style(append([]s.Attr{
		s.Width(15), s.Height(15), s.TextColor(ink),
	}, layout...)...)
}

// iconBox is navIcon in a 15px square that centres it: the tree's glyph sits in
// a box so its column stays even beside the twist.
func iconBox(icon *u.SVG, ink s.Color, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(15), s.Height(15), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
	}, layout...)...).Children(func() {
		navIcon(icon, ink)
	})
}

// panelBtn is the button that stands on a card with a box of its own: the copy
// control under a preview. Its ink and its ground are stated, because over the
// page's surface a bare button draws its label in the ground's colour and reads
// as empty.
func panelBtn[V u.StringValue](p palette, label V, layout ...s.Attr) u.Element {
	return btn(label).Style(append([]s.Attr{
		s.TextColor(p.Text), s.Background(p.Panel),
		s.BorderWidth(1), s.BorderColor(p.Hairline), s.Radius(fieldRadius),
	}, layout...)...)
}

// pairTrack is the sunken track of a two-way switch — the board's .segs-pair.hug:
// the same 3px padding, 2px gap and 10px rounding as the segmented control's
// track, built on a Row because the pair is two of the app's own buttons rather
// than a framework control's segments.
func pairTrack(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.NoShrink(true), s.Padding(segPadding), s.Gap(segGap),
		s.Radius(segTrackRadius), s.Background(p.Sunken), s.AlignSelf(s.Start),
	}, layout...)...)
}

// segPairBtn is one of the pair's two buttons: the segmented control's segment
// geometry (segHeight, segMinWidth, segPadX, fieldRadius) on a button of the
// app's own. The chosen one takes the panel fill and the body ink; the other
// stays transparent and muted.
func segPairBtn(p palette, label string, chosen bool, layout ...s.Attr) u.Element {
	bg, ink, weight := s.Transparent, p.TextMuted, s.Semibold
	if chosen {
		bg, ink, weight = p.Panel, p.Text, s.Bold
	}
	b := u.ButtonBase().Label(label).Style(append([]s.Attr{
		s.Height(segHeight), s.MinWidth(segMinWidth), s.PaddingX(segPadX),
		s.Radius(fieldRadius), s.NoShrink(true),
		s.Justify(s.Center), s.Align(s.Center), s.Background(bg),
		s.TextColor(ink), s.FontSize(typeCaption), s.FontWeight(weight),
	}, layout...)...)
	// The word is drawn in the same ink and weight the button carries: a segment
	// whose label disagreed with its own fill would read as a third state.
	b.Children(func() {
		u.Text(label).Style(s.FontSize(typeCaption), s.FontWeight(weight),
			s.TextColor(ink), s.SingleLine(true))
	})
	return b
}
