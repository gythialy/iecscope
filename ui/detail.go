package ui

import (
	"encoding/hex"
	"fmt"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
)

// detailPanel is F3: one frame opened down to the byte. The fields come from
// g60870's trace package, so the offsets the viewer shows are the decoder's own,
// not a second implementation of the lengths.
func (a *App) detailPanel(p palette) {
	l := a.language()
	rows := a.Rows.Snapshot()
	row, at, ok := a.pickRow(rows)
	if !ok {
		u.Column().Style(s.Grow(1), s.Basis(0), s.Padding(24, 24)).Children(func() {
			u.Text(i18n.T(l, i18n.EmptyLedger)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.EmptyLedgerHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})
		return
	}

	// The frame is traced with the layer it arrived under, so a 101 session's
	// FT1.2 rows are walked as FT1.2 instead of being reported as a broken 104
	// frame.
	fields, err := trace.Frame(row.Raw, a.link().Proto(), a.link().Fields())

	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
		s.Background(p.Panel),
	).Children(func() {
		u.Row().Style(
			s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
			s.Padding(0, 14),
		).Children(func() {
			u.Text(i18n.T(l, i18n.DetailTitle)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Textf("#%d", row.Seq).Style(
				s.FontSize(typeData), s.TextColor(p.Text))
			u.Text(i18n.Tf(l, i18n.DetailSize, row.Dir.String(), row.Length)).Style(
				s.FontSize(typeData), s.TextColor(p.TextMuted))
			if err != nil {
				u.Text(i18n.Tf(l, i18n.DetailPartial, err.Error())).Style(
					s.FontSize(typeLabel), s.TextColor(p.Warning),
					s.SingleLine(true), s.Ellipsis("…"))
			}
			u.Row().Style(s.Grow(1), s.Basis(0))

			prev := u.Button(i18n.T(l, i18n.ActionPrev)).Style(s.NoShrink(true))
			prev.OnClick(func() { a.stepRow(rows, at, -1) })
			next := u.Button(i18n.T(l, i18n.ActionNext)).Style(s.NoShrink(true))
			next.OnClick(func() { a.stepRow(rows, at, 1) })

			// F3.4: pin this frame beside the ones already pinned. The refusal
			// carries the limit rather than leaving a press that does nothing.
			if why := compareRefusal(len(a.cmp)+1, l); why != "" {
				u.Text(why).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true))
			} else {
				cmp := u.Button(i18n.T(l, i18n.ActionCompare)).Style(s.NoShrink(true))
				cmp.OnClick(func() { a.pinCompare(row.Seq) })
			}
		})

		if len(a.cmp) == 0 {
			u.Row().Style(
				s.Height(headerHeight), s.NoShrink(true), s.Width(s.Percent(100)),
				s.Background(p.Sunken), s.Padding(0, 8),
			).Children(func() {
				a.cell(p, i18n.T(l, i18n.ColLayer), 76, true)
				a.cell(p, i18n.T(l, i18n.ColElement), 190, true)
				u.Text(i18n.T(l, i18n.ColValue)).Style(
					s.FontSize(typeLabel), s.FontWeight(s.Bold),
					s.TextColor(p.TextMuted), s.Grow(1))
				a.cell(p, i18n.T(l, i18n.ColOffset), 56, true)
				a.cell(p, i18n.T(l, i18n.ColLength), 48, true)
				a.cell(p, i18n.T(l, i18n.ColBytes), 190, true)
			})
		}

		// The board's 字段解析 card: the seven things an operator reads off a
		// frame, in their words rather than the decoder's. It sits above the
		// offsets table, which stays as the byte-level view F3.3 needs — the card
		// answers "what does this frame say", the table answers "where".
		a.parsedCard(p, l, row, fields)

		// F3.4: with frames pinned the body becomes a comparison, and the
		// single-frame field list is what the comparison's first column is.
		if len(a.cmp) > 0 {
			a.compareBody(p, l, rows, row, fields)
		} else {
			u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
				u.Column().Style(s.Width(s.Percent(100))).Children(func() {
					for _, f := range fields {
						a.fieldRow(p, f)
					}
				})
			})
		}

		// The offsets must tile the frame exactly. Saying it on screen is the
		// whole point of F3.3: a gap or an overlap is a bug, not a rounding.
		covered := 0
		for _, f := range fields {
			covered += f.Length
		}
		u.Row().Style(
			s.Height(statusHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(p.Hairline),
			s.Padding(0, 14),
		).Children(func() {
			u.Text(i18n.Tf(l, i18n.DetailOffsets, covered, row.Length)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			if covered != row.Length {
				u.Text(i18n.T(l, i18n.DetailOffsetHole)).Style(
					s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Danger))
			}
			u.Row().Style(s.Grow(1), s.Basis(0))
			u.Text(i18n.T(l, i18n.DetailStampNote)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		})
	})
}

// fieldRow is one traced field: its layer, name, value, and where in the frame
// it sits. The ASDU layer takes the accent, because that is the part an operator
// reads.
func (a *App) fieldRow(p palette, f trace.Field) {
	ink := p.TextMuted
	switch f.Layer {
	case trace.LayerAPCI, trace.LayerFT12:
		ink = p.TextMuted
	case trace.LayerASDU:
		ink = p.Accent
	}
	u.Row().Style(
		s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 8),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Text(string(f.Layer)).Style(
			s.Width(76), s.NoShrink(true), s.FontSize(typeLabel), s.TextColor(ink))
		a.cell(p, f.Name, 190, false)
		u.Text(f.Value).Style(
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
			s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
		a.dataCell(p, fmt.Sprint(f.Offset), 56)
		a.dataCell(p, fmt.Sprint(f.Length), 48)
		u.Text(hex.EncodeToString(f.Raw)).Style(
			s.Width(190), s.NoShrink(true), s.Font("monospace"),
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
	})
}

// pickRow resolves the selected row, defaulting to the newest one so the panel
// says something the moment a session starts.
func (a *App) pickRow(rows []ledger.Row) (ledger.Row, int, bool) {
	if len(rows) == 0 {
		return ledger.Row{}, 0, false
	}
	if a.selSeq == 0 {
		return rows[len(rows)-1], len(rows) - 1, true
	}
	for i, r := range rows {
		if r.Seq == a.selSeq {
			return r, i, true
		}
	}
	return rows[len(rows)-1], len(rows) - 1, true
}

// stepRow moves the selection by delta, clamped to the buffer.
func (a *App) stepRow(rows []ledger.Row, at, delta int) {
	next := at + delta
	if next < 0 {
		next = 0
	}
	if next >= len(rows) {
		next = len(rows) - 1
	}
	a.selSeq = rows[next].Seq
}

// parsedCard is the board's 字段解析: one line per thing a frame carries, named
// as the operator names it rather than as the decoder does.
//
// The two views answer different questions and both are wanted. The offsets table
// below says where each element sits and how long it is — F3.3's tiling check
// reads it. This card says what the frame is about: which type, which cause,
// which address, what value, what quality, what time. Neither replaces the other.
//
// A field the frame does not carry is drawn as an em dash rather than omitted:
// a U-frame has no cause and no information object, and a card that quietly lost
// four of its seven rows would read as a frame with four rows.
func (a *App) parsedCard(p palette, l i18n.Lang, row ledger.Row, fields []trace.Field) {
	// trace names its elements in the standard's words, lowercase. The lookup is by
	// name rather than by index because a U-frame and an I-frame do not have the
	// same list, and an index would read the type of one as the cause of another.
	by := make(map[string]string, len(fields))
	for _, f := range fields {
		if _, seen := by[f.Name]; !seen {
			by[f.Name] = f.Value
		}
	}
	dash := "—"
	value := func(name string) string {
		if v, ok := by[name]; ok && v != "" {
			return v
		}
		return dash
	}

	// The frame's own two columns are the ledger's reading of it, which is the one
	// that already counted the length and the direction.
	ca, ioa := row.CA, row.IOA
	if ca == "" {
		ca = dash
	}
	if ioa == "" {
		ioa = dash
	}

	rows := []struct {
		label i18n.Key
		value string
	}{
		{i18n.ParsedType, value("type")},
		{i18n.ParsedCause, value("cause")},
		{i18n.ParsedAddress, ca + " / " + ioa},
		// Quality and time tag are not separate elements in the trace: a
		// CP56Time2a's time and a point's quality descriptor are bytes inside
		// "information element", which the decoder reports as one hex string. The
		// card names what the trace gives it rather than inventing two rows the
		// decoder does not produce — that would be a card that looks fuller and
		// says less.
		{i18n.ParsedValue, value("information element")},
		// The board's card carries all seven readings. Quality is the element's
		// last byte (the same one the inspector shows); the time tag is a named
		// field only when the type has one, and an em dash otherwise.
		{i18n.ParsedQuality, qualityOf(row)},
		{i18n.ParsedTime, value("time tag")},
		{i18n.ParsedLength, i18n.Tf(l, i18n.ParsedBytes, row.Length)},
	}

	u.Column().Style(s.Width(s.Percent(100)), s.NoShrink(true),
		s.Padding(10, 14), s.Gap(2),
		s.Background(p.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
	).Children(func() {
		// The card's caption, as the board draws it: without it the window's
		// breakdown had no title for the board's 字段解析 caption to match.
		u.Text(i18n.T(l, i18n.ParsedTitle)).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.Text))
		for _, r := range rows {
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(12), s.Align(s.Center)).Children(func() {
				u.Text(i18n.T(l, r.label)).Style(
					s.Width(96), s.NoShrink(true),
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				u.Text(r.value).Style(
					s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
					s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
			})
		}
	})
}
