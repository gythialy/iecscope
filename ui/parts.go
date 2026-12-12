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

// segmented is the canvas's switch: a sunken track with the chosen segment
// lifted onto the panel colour. MyGo's Segmented paints the choice in the
// theme's selection colour, which the canvas keeps for rows, so the look is
// built on SegmentedBase and the radio semantics stay with the framework.
// segmented is the canvas's switch. key names the cell its choice lives in; pass
// the same key to segCell to read it back.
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
			// The chosen segment's state is the choice base's own: it is a radio
			// group, so "which one is on" is Checked, not Selected, and writing
			// AccessSelected here would be a second, competing answer. What the
			// segment needs from this loop is its word and its emphasis.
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
	b := u.ButtonBase().Label(name).Tooltip(name).Style(
		s.Width(30), s.MinWidth(30), s.MaxWidth(30), s.Basis(30),
		s.Height(30), s.NoShrink(true), s.Radius(8),
		s.Justify(s.Center), s.Align(s.Center))
	b.Children(func() {
		// The icon is the button's only child, so its width is the button's: a
		// 17px box that can neither shrink nor grow, or the press target is as
		// narrow as the glyph.
		u.Icon(icon).Style(
			s.Width(17), s.MinWidth(17), s.MaxWidth(17),
			s.Height(17), s.MinHeight(17), s.MaxHeight(17),
			s.NoShrink(true), s.FontSize(17), s.TextColor(p.TextMuted))
	})
	return b
}
