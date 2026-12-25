package ui

// Rows and fields: the heights the canvas fixes for a row and a field, and the
// controls that carry them.
//
// A page composes these; it passes only the layout its own grid decides —
// width, grow, basis, padding, gap, border. The height of a row and of a field
// is the components' (contract components[], and the 06 style-leak gate
// polices the boundary).

import (
	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"
)

// inputHeight is the canvas's .fld input height. It is not one of the
// contract's named geometry entries because the boards draw the field's own
// box rather than a row: contract field.row carries the row's padding, this is
// the control inside it.
const inputHeight = 28

// formRow is the row one settings or detail field occupies: contract
// fieldHeight, and it keeps its height when the column beside it grows.
func formRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(fieldHeight), s.NoShrink(true),
	}, layout...)...)
}

// listRow is the row one list entry occupies: contract rowHeight (contract
// row.list), and it keeps its height.
func listRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(rowHeight), s.NoShrink(true),
	}, layout...)...)
}

// stateRow is listRow on a state's ground: the canvas tints the row that has
// something to say — a differing field's error container, the row under the
// cursor's selection. The ink is the state's own, chosen by the caller; the
// row's height is still the component's.
func stateRow(bg s.Color, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(rowHeight), s.NoShrink(true), s.Background(bg),
	}, layout...)...)
}

// fieldInput is the canvas's single-line field: a TextInput at inputHeight.
// The TextInputElement comes back rather than an Element, so a caller can
// still bind the field itself (its submit handler, its Esc handler) — after
// Style the framework hands back a plain Element and the method is gone.
func fieldInput(cell *u.Signal[string], layout ...s.Attr) *u.TextInputElement {
	t := u.TextInput(cell)
	t.Element = t.Style(append([]s.Attr{s.Height(inputHeight)}, layout...)...)
	return t
}

// sideRowAttrs is the sidebar row's own geometry: contract rowHeight, the field
// radius, the 8px inset and the 6px gap the tree draws, and the pressed tint
// under the pointer. chosen adds the binding that tints the row while it is the
// one that holds — a binding, not an if, because a row is made once per rebuild
// and the open instance moves under it (canvas .side-item).
func sideRowAttrs(p palette, chosen *bool, layout ...s.Attr) []s.Attr {
	attrs := []s.Attr{
		s.Height(rowHeight), s.Radius(fieldRadius),
		s.Padding(0, 8), s.Gap(6), s.Align(s.Center),
	}
	if chosen != nil {
		attrs = append(attrs, s.Dynamic(func() s.Attr {
			if *chosen {
				return s.Background(p.Selection)
			}
			return s.Background(s.Transparent)
		}))
	}
	return append(append(attrs, s.Hover(s.Background(p.Pressed))), layout...)
}

// sideRow is one row of the sidebar that can be the chosen one: an instance, or
// a connection under it. name is the row's accessible name; the layout beside
// it — its width, its position — belongs to the caller's tree.
func sideRow[V u.StringValue](p palette, name V, chosen bool, layout ...s.Attr) u.Element {
	return u.ButtonBase().Label(name).Style(sideRowAttrs(p, &chosen, layout...)...)
}

// sideEntry is sideRow for a row that is never the chosen one: the library door
// at the rail's foot leaves the workspace rather than selecting anything.
func sideEntry[V u.StringValue](p palette, name V, layout ...s.Attr) u.Element {
	return u.ButtonBase().Label(name).Style(sideRowAttrs(p, nil, layout...)...)
}

// hoverActions is the action strip a sidebar row reveals at its end: 46 wide
// and 22 high, two squares with the 1px gap between them, invisible until the
// pointer is on the row or the keyboard is in it (S14.1–3, canvas .row-act).
func hoverActions(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(46), s.Height(sidebarActionSize), s.NoShrink(true), s.Gap(1),
		s.Align(s.Center), s.Invisible(true),
		s.GroupHover(s.Invisible(false)), s.GroupFocusWithin(s.Invisible(false)),
	}, layout...)...)
}

// hoverActionsRail is hoverActions as the instance row draws it: laid over the
// row's end rather than reserving a height, so the strip runs the row's own
// 30px from top to bottom.
func hoverActionsRail(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(46), s.NoShrink(true), s.Gap(1), s.Align(s.Center),
		s.Invisible(true),
		s.GroupHover(s.Invisible(false)), s.GroupFocusWithin(s.Invisible(false)),
	}, layout...)...)
}

// navGroupHeight is the canvas's group-caption height: the 实例 line at the top
// of the sidebar list and the 通用 line at the top of the settings navigation
// are the same 28px row (contract geometry: headerHeight's sibling, .side-label).
const navGroupHeight = 28

// navGroupRow is that caption as a row: the title line above a list of entries,
// with the control that adds one at its end.
func navGroupRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(navGroupHeight), s.Width(s.Percent(100)), s.NoShrink(true),
	}, layout...)...)
}

// navGroupText is the same caption as a Text: inside the settings navigation the
// group word is a text rather than a row of its own.
func navGroupText(p palette, label string, layout ...s.Attr) u.Element {
	return u.Text(label).Style(append([]s.Attr{
		s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted),
		s.Height(navGroupHeight),
	}, layout...)...)
}

// navItem is one entry of a navigation column: the settings window's page list,
// at contract settingsNavRow, with the field radius, the 8px inset and the 8px
// gap between glyph and word, left-aligned (canvas .navitem). Align(Start) is
// the layout: centring the glyph and the word in the 176px column is what the
// board does not draw.
//
// The row has no ground of its own, chosen or not: Alma's settings navigation
// draws no secondary-container block under the selected entry, so the state is
// the accent ink and the 500 weight the caller paints inside (difference 7-4,
// alma-parity-interactions §3 row 3-3). A tinted block here read as a second,
// competing selection while the words were already in the accent.
func navItem[V u.StringValue](p palette, label V, layout ...s.Attr) u.Element {
	attrs := []s.Attr{
		s.Width(s.Percent(100)), s.Height(settingsNavRow), s.Radius(fieldRadius),
		s.Padding(0, 8), s.Gap(8), s.Align(s.Start), s.Justify(s.Start),
	}
	return u.ButtonBase().Label(label).Style(append(attrs, layout...)...)
}

// numberField is the canvas's stepped number: the settings window's ceiling and
// its backoff are the two it draws. A stepped number rather than free text (E1)
// — the range is the control's own bounds — at contract fieldHeight (difference
// 7-6: its shell is the field's 30 like every other control on the row, not the
// 28 an input used to be). NumberInput draws the − / value / + order itself;
// the unit beside it is the caller's, because 个 and 秒 are different readings.
// Since v1.0.0-beta.16 NumberInput returns a *u.NumberInputElement whose Style
// keeps that type, so the row it makes is reached through its embedded Element.
func numberField(cell *u.Signal[float64], lo, hi, step float64, layout ...s.Attr) u.Element {
	return u.NumberInput(cell, lo, hi, step).Style(
		append([]s.Attr{s.Height(fieldHeight)}, layout...)...).Element
}

// captionHeight is the height of a one-line caption: the heading above a block
// and the note under a field are the same 22px line (canvas .note).
const captionHeight = 22

// captionLine is that line: a heading or a field note, full width, and it keeps
// its height.
func captionLine(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(captionHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// fieldLine is the row one control of a drawer or a card occupies: the field's
// own height, full width, and it keeps it.
func fieldLine(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(inputHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// noteHeight is the height of one line of pane prose: the state lines a pane
// prints under its fields (canvas .note-line).
const noteHeight = 26

// noteLine is that line: full width, and it keeps its height.
func noteLine(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(noteHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// headingHeight is the height of a block heading: the line a pane's editor says
// what it edits in, one step above a caption (canvas .block-head).
const headingHeight = 24

// headingRow is that heading: a title and its hint on one line, full width.
func headingRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(headingHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// rowButton is listRow as a control: a row of a list that a press chooses — the
// simulation's point table, a point table's own row. The row's height is the
// component's; its width, its grow and what it draws stay with the caller.
func rowButton(layout ...s.Attr) u.Element {
	return u.ButtonBase().Style(append([]s.Attr{
		s.Height(rowHeight), s.NoShrink(true),
	}, layout...)...)
}

// selectRow is listRow with the selection ground while it is the chosen one: the
// point table's row under the cursor. The ground is a binding on the row's own
// state, so a press moves it without rebuilding the row.
func selectRow(p palette, selected bool, layout ...s.Attr) u.Element {
	attrs := []s.Attr{s.Height(rowHeight), s.NoShrink(true)}
	if selected {
		attrs = append(attrs, s.Background(p.Selection))
	}
	return u.Row().Style(append(attrs, layout...)...)
}

// categoryRowHeight is how tall the object view's category tree draws an entry:
// a taller row than a list's, because it carries a word and its count.
const categoryRowHeight = 36

// categoryRow is one entry of that tree: the category word and its count, with
// the field radius, the 8px inset and the 8px gap, tinted with the selection
// while it is the category in force (canvas .cat-row).
func categoryRow[V u.StringValue](p palette, label V, chosen bool, layout ...s.Attr) u.Element {
	attrs := []s.Attr{
		s.Width(s.Percent(100)), s.Height(categoryRowHeight), s.NoShrink(true),
		s.Radius(fieldRadius), s.Padding(0, 8), s.Gap(8), s.Align(s.Center),
	}
	if chosen {
		attrs = append(attrs, s.Background(p.Selection))
	}
	return u.ButtonBase().Label(label).Style(append(attrs, layout...)...)
}

// sunkenLine is a caption-height line on the sunken ground: the head a block of
// the point table states its type and its range in.
func sunkenLine(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(captionHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(p.Sunken),
	}, layout...)...)
}

// compactFieldHeight is the canvas's smaller field: 26px, which the panes' search
// boxes and the wizard's CSV path are drawn at. The standard field is
// fieldInput at inputHeight.
const compactFieldHeight = 26

// compactInput is that smaller field. Like fieldInput it comes back as a
// TextInputElement, so a caller can still bind the field before it is styled.
func compactInput(cell *u.Signal[string], layout ...s.Attr) *u.TextInputElement {
	t := u.TextInput(cell)
	t.Element = t.Style(append([]s.Attr{s.Height(compactFieldHeight)}, layout...)...)
	return t
}

// meterHeight is the height of a progress line: the strip that states what a
// transfer is doing and how far it has come (canvas .meter).
const meterHeight = 18

// meterLine is that line: full width, and it keeps its height.
func meterLine(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(meterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// entryRow is one entry of a list a press picks from — a directory of a
// station's file system — at the caption height, full width.
func entryRow(layout ...s.Attr) u.Element {
	return u.ButtonBase().Style(append([]s.Attr{
		s.Height(captionHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// listBoxHeight is how tall the canvas draws a bounded listing: the directory
// entries under a station's file manager scroll inside this box rather than
// pushing the pane's fields off the top.
const listBoxHeight = 110

// listBox is that bounded listing: a scroll view at that height, full width.
func listBox(layout ...s.Attr) u.Element {
	return u.ScrollView().Style(append([]s.Attr{
		s.Height(listBoxHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// blockGapHeight is the air the canvas leaves between two blocks of a pane: the
// spacer row above a block heading.
const blockGapHeight = 6

// spacerRow is that air: a row with nothing in it.
func spacerRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(blockGapHeight), s.NoShrink(true),
	}, layout...)...)
}

// registryRow is one entry of the list of registered types: a compact line at 20
// that states the type and the elements it carries.
func registryRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(20), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}

// The two heights the builder's editors are drawn at: the frame's hex is 96, a
// descriptor's JSON is 120.
const (
	hexAreaHeight        = 96
	descriptorAreaHeight = 120
)

// codeArea is the builder's editor: a monospace text area that fills the pane's
// width at the height the canvas draws that editor. The TextAreaElement comes in
// so the caller keeps building it; the styled element comes back.
func codeArea(area *u.TextAreaElement, height float32, layout ...s.Attr) u.Element {
	return area.Style(append([]s.Attr{
		s.Height(height), s.Width(s.Percent(100)), s.Font("monospace"),
	}, layout...)...)
}

// paneHeadHeight is the height of a pane's own head line: the row a pane states
// what it holds in when it is not a table's head (canvas .insp-head).
const paneHeadHeight = 28

// paneHeadRow is that head: full width and 28 high, with no claim on its height
// — the pane it heads decides how tall its column is.
func paneHeadRow(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(paneHeadHeight), s.Width(s.Percent(100)),
	}, layout...)...)
}

// valueBoxHeight is the height of the command panel's value box: the box a
// read-only reading or a picker is drawn in beside the fields it belongs to.
const valueBoxHeight = 32

// valueBox is that box: the panel ground with a hairline edge, the field radius
// and a 10px inset, full width, its reading centred. It is a row rather than a
// field because the two readings it holds are text and a picker, not inputs.
func valueBox(p palette, layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Width(s.Percent(100)), s.Height(valueBoxHeight),
		s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
		s.Radius(fieldRadius), s.PaddingX(10), s.Align(s.Center),
	}, layout...)...)
}

// boxedInput is the field a value box holds: the same height as the box, on the
// sunken ground with its ink stated. Over a card an input's default ink is the
// ground's colour, and the value reads as an empty box.
func boxedInput(p palette, cell *u.Signal[string], layout ...s.Attr) *u.TextInputElement {
	t := u.TextInput(cell)
	t.Element = t.Style(append([]s.Attr{
		s.Height(valueBoxHeight), s.TextColor(p.Text), s.Background(p.Sunken),
	}, layout...)...)
	return t
}

// cardInput is boxedInput for a field that stands on a card itself rather than
// inside a box: the contract fieldHeight, the same stated ground and ink.
func cardInput(p palette, cell *u.Signal[string], layout ...s.Attr) *u.TextInputElement {
	t := u.TextInput(cell)
	t.Element = t.Style(append([]s.Attr{
		s.Height(fieldHeight), s.TextColor(p.Text), s.Background(p.Sunken),
	}, layout...)...)
	return t
}

// twistWidth is the box a tree row's twist is clickable in. The glyph is 9px;
// the box is the 14 a pointer can hit without the name beside it moving more
// than the row's own 6px gap.
const twistWidth = 14

// sideTwist is a tree row's disclosure control: the twist a station folds its
// link subtree with (S14.19/20, canvas .side-item > .twist). A button rather
// than a glyph, because it is a control — a press on it toggles the subtree and
// never opens the instance the row is about. The caller states the glyph and
// the accessible name; the box, its centring and its staying put are the
// component's.
func sideTwist(layout ...s.Attr) u.Element {
	return u.ButtonBase().Style(append([]s.Attr{
		s.Width(twistWidth), s.NoShrink(true),
		s.Justify(s.Center), s.Align(s.Center),
	}, layout...)...)
}

// sideRenameRow is the sidebar row while its name is edited in place (S14.23):
// the field sits where the name was, inset like the row it replaces, and the
// refusal line (S14.29) is laid under it rather than beside it, so a name the
// manager refuses is answered where it was typed.
func sideRenameRow(layout ...s.Attr) u.Element {
	return u.Column().Style(append([]s.Attr{
		s.Width(s.Percent(100)), s.NoShrink(true), s.Padding(0, 8), s.Gap(2),
	}, layout...)...)
}

// sideRenameError is that refusal line: one caption-high line under the field,
// full width, in the ink the caller chooses.
func sideRenameError(layout ...s.Attr) u.Element {
	return u.Row().Style(append([]s.Attr{
		s.Height(captionHeight), s.NoShrink(true), s.Width(s.Percent(100)),
	}, layout...)...)
}
