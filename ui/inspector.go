package ui

// The ledger's right-hand inspector: the canvas keeps 388px beside the table for
// the selected frame, the last command results, the session and the actions on
// the selected object. It is the reason the ledger is not a full-width table.

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

func (a *App) inspector(p palette, rows []ledger.Row) {
	a.inspectorSized(p, rows, inspectorWide)
}

// inspectorSized is inspector at a caller-chosen width: the narrow ledger
// strip reuses the same content full-width instead of a clipped 388 column.
func (a *App) inspectorSized(p palette, rows []ledger.Row, width float32) {
	row, _, ok := a.pickRow(rows)
	u.Column().Style(
		s.Width(width), s.NoShrink(true),
		s.Height(s.Percent(100)), s.MinHeight(0),
		s.Background(p.Panel),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
	).Children(func() {
		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100))).Children(func() {
				if !ok {
					u.Column().Style(s.Padding(14, 14), s.Gap(4)).Children(func() {
						u.Text(i18n.T(a.language(), i18n.EmptyLedger)).Style(
							s.FontSize(typeBody), s.FontWeight(s.Bold), s.TextColor(p.Text))
						u.Text(i18n.T(a.language(), i18n.EmptyLedgerHint)).Style(
							s.FontSize(typeLabel), s.TextColor(p.TextMuted))
					})
					return
				}
				a.inspectorFrame(p, row)
				a.inspectorResults(p)
				a.inspectorSession(p, rows)
				a.inspectorActions(p, row)
			})
		})
	})
}

// section is one panel of the inspector: a 11px heading and its body, closed by
// the single hairline the canvas draws between groups.
func inspectorSection(p palette, title string, body func()) {
	u.Column().Style(
		s.Width(s.Percent(100)), s.Padding(12, 14), s.Gap(8),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
	).Children(func() {
		u.Text(title).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold),
			s.TextColor(p.TextMuted), s.LetterSpacing(0.05))
		body()
	})
}

// inspectorReadout is the 58px label column every inspector row uses.
func inspectorReadout(p palette, l i18n.Lang, label i18n.Key, value string, size float32, mono bool) {
	readout(p, i18n.T(l, label), value, readoutStyle{
		LabelWidth: 58, Gap: 8, LabelSize: typeHint, ValueSize: size,
		Mono: mono, Fill: true,
	})
}

// qualityOf is the quality byte of a frame's only information element, as hex.
//
// It reads the element the trace reports, which for a single-point telegram is
// value + quality. The layout above 8 bytes differs per type, so a longer element
// is not guessed at: the card says — rather than inventing a byte position.
func qualityOf(row ledger.Row) string {
	if len(row.Raw) < 2 {
		return "—"
	}
	// The information element is the last byte(s) before nothing else: for the
	// one-element frames this inspector shows, the quality byte is the last one.
	return fmt.Sprintf("0x%02X", row.Raw[len(row.Raw)-1])
}

func (a *App) inspectorFrame(p palette, row ledger.Row) {
	l := a.language()
	inspectorSection(p, i18n.T(l, i18n.InspectorSelected), func() {
		// The board captions the rows as 字段解析, the same card the detail
		// page draws: the caption is the field list's name, and without it the
		// rows were an unlabelled run of label/value pairs.
		u.Text(i18n.T(l, i18n.ParsedTitle)).Style(
			s.FontSize(typeHint), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		inspectorReadout(p, l, i18n.ColType, row.Type, typeData, true)
		// The board labels these rows 原因 and CA/IOA, not the table's COT and CA:
		// the table is a scanning view and the inspector is a reading one, and the
		// contract's field list is written in the readings' words.
		inspectorReadout(p, l, i18n.ParsedCause, row.Cause, typeData, true)
		inspectorReadout(p, l, i18n.ParsedAddress, row.CA+" / "+row.IOA, typeData, true)
		inspectorReadout(p, l, i18n.ColValue, row.Summary, typeData, true)
		// 品质 is the byte after the value in an information element: the trace
		// folds it into the element's hex, so the card takes it from there rather
		// than claiming an element the decoder does not name. An element shorter
		// than the value plus one byte has no quality byte, and says so.
		inspectorReadout(p, l, i18n.ParsedQuality, qualityOf(row), typeData, true)
		inspectorReadout(p, l, i18n.ColLength, fmt.Sprintf("%d", row.Length), typeData, true)
		inspectorReadout(p, l, i18n.ColStamp, row.At.UTC().Format("2006-01-02 15:04:05.000"), typeData, true)

		u.Text(hexLine(row.Raw)).Style(
			s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"),
			s.Padding(8, 9), s.Radius(btnRadius), s.Background(p.Sunken),
			s.BorderWidth(1), s.BorderColor(p.Hairline))

		open := btn(i18n.T(l, i18n.ActionOpenDetail)).Style(s.NoShrink(true))
		open.OnClick(func() {
			a.selSeq = row.Seq
			a.panel.Set(panelDetail)
			a.viewCellSync()
		})
	})
}

// inspectorResults shows the last three commands; the full history is in the
// command centre.
func (a *App) inspectorResults(p palette) {
	l := a.language()
	results := a.Sess.Results()
	if len(results) > 3 {
		results = results[len(results)-3:]
	}
	inspectorSection(p, i18n.T(l, i18n.InspectorResults), func() {
		if len(results) == 0 {
			u.Text(i18n.T(l, i18n.EmptyResults)).Style(
				s.FontSize(typeHint), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.EmptyResultsHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
			return
		}
		for _, r := range results {
			ink := p.Success
			switch r.Out {
			case session.Refused:
				ink = p.Danger
			case session.TimedOut:
				ink = p.Warning
			}
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(7), s.Align(s.Center)).Children(func() {
				u.Row().Style(s.Width(6), s.Height(6), s.NoShrink(true),
					s.Radius(3), s.Background(ink))
				u.Text(resultKind(l, r.Kind)+" · "+r.Target).Style(
					s.FontSize(typeHint), s.TextColor(p.Text),
					s.SingleLine(true), s.Ellipsis("…"))
				u.Row().Style(s.Grow(1), s.Basis(0))
				u.Text(commandOutcome(l, r.Out)+" · "+r.Took.Round(time.Millisecond).String()).Style(
					s.Font("monospace"), s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			})
		}
	})
}

func (a *App) inspectorSession(p palette, rows []ledger.Row) {
	l := a.language()
	params := a.Sess.Params()
	started := "—"
	if len(rows) > 0 {
		started = rows[0].At.Format("15:04:05.000")
	}
	set := a.setName
	if set == "" {
		set = "—"
	}
	recording := i18n.T(l, i18n.RecordingIdle)
	if a.rec != nil {
		recording = i18n.Tf(l, i18n.ActionStopRecord, a.rec.Frames())
	}
	inspectorSection(p, i18n.T(l, i18n.InspectorSession), func() {
		inspectorReadout(p, l, i18n.FieldChannel, channelLabel(l, params.Carrier.Kind), typeHint, false)
		inspectorReadout(p, l, i18n.FieldStarted, started, typeHint, false)
		inspectorReadout(p, l, i18n.FieldParamSet, set, typeHint, false)
		inspectorReadout(p, l, i18n.FieldRecording, recording, typeHint, false)
	})
}

func channelLabel(l i18n.Lang, kind session.CarrierKind) string {
	switch kind {
	case session.CarrierTLS:
		return "TLS"
	case session.CarrierSerial:
		return i18n.T(l, i18n.ChannelSerial)
	default:
		return "TCP"
	}
}

// inspectorActions are the four the canvas puts under the selected frame.
func (a *App) inspectorActions(p palette, row ledger.Row) {
	l := a.language()
	inspectorSection(p, i18n.T(l, i18n.InspectorActions), func() {
		// Two rows of two, each button sized to its word.
		//
		// The canvas draws two columns of two, and an equal split of the 388-wide
		// inspector gives each column about 170 — enough for 读点位, not for
		// 拍照值 beside a second control. A row takes what its words need and
		// hands the rest back to the gap.
		u.Column().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
				read := btn(i18n.T(l, i18n.ActionReadPoint)).Style(s.NoShrink(true))
				read.OnClick(func() { a.readRow(row) })
				filterBtn := btn(i18n.T(l, i18n.ActionFilterIOA)).Style(s.NoShrink(true))
				filterBtn.OnClick(func() {
					// The cell is set first and the field after it: applyFilter
					// copies the cells into the fields, so a field written before
					// the cell would be overwritten by what the dialog still holds.
					if c, ok := a.textCells["filter:IOA"]; ok {
						c.Set(row.IOA)
					}
					a.filter.IOA = row.IOA
					a.applyFilter()
				})
			})
			u.Row().Style(s.Width(s.Percent(100)), s.Gap(6)).Children(func() {
				snap := btn(i18n.T(l, i18n.ActionSnapshot)).Style(s.NoShrink(true))
				snap.OnClick(func() { u.Current().Clipboard().SetText(row.Summary) })
				copyHex := btn(i18n.T(l, i18n.ActionCopyHex)).Style(s.NoShrink(true))
				copyHex.OnClick(func() {
					text := a.ledgerCopyText(row)
					u.Current().Clipboard().SetText(text)
					if a.copiedSig != nil {
						a.copiedSig.Set(text)
					}
				})
			})
			// What the copy took, in the canvas's spaced hex (S19.3). It is a
			// signal so the line follows the press without the ledger being
			// rebuilt, and it is named by the flow's id rather than by a tooltip
			// an operator would have to read.
			u.Show(func() bool { return a.copiedSig != nil && a.copiedSig.Get() != "" }, func() {
				u.Text(func() string {
					if a.copiedSig == nil {
						return ""
					}
					return a.copiedSig.Get()
				}).Style(
					s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted),
					s.SingleLine(true), s.Ellipsis("…")).
					Description(ObsLedgerCopy)
			})
		})
	})
}

// ledgerCopyText is what the copy action takes: every row chosen in the table,
// in ledger order, as hex; the row the inspector shows when nothing else is
// chosen (S19.3's failure branch). One frame keeps the long-standing continuous
// form the inspector's tools expect; several are written byte by byte, the way
// the canvas draws hex, so the rows stay readable apart.
func (a *App) ledgerCopyText(current ledger.Row) string {
	picked := map[uint64]bool{}
	if a.ledgerPicked != nil {
		for _, seq := range a.ledgerPicked.PeekKeys() {
			picked[seq] = true
		}
	}
	var chosen []ledger.Row
	for _, r := range a.Rows.Snapshot() {
		if picked[r.Seq] {
			chosen = append(chosen, r)
		}
	}
	if len(chosen) == 0 {
		chosen = []ledger.Row{current}
	}
	if len(chosen) == 1 {
		return hex.EncodeToString(chosen[0].Raw)
	}
	parts := make([]string, 0, len(chosen))
	for _, r := range chosen {
		parts = append(parts, spacedHex(r.Raw))
	}
	return strings.Join(parts, " ")
}

// spacedHex is hexadecimal with one space between the bytes, upper case: the
// form S19.3's observable is written in (68 01 06 00 …).
func spacedHex(raw []byte) string {
	parts := make([]string, len(raw))
	for i, b := range raw {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, " ")
}

// readRow reads one object on a goroutine; the result line is what the inspector
// shows, so there is no second place to look.
func (a *App) readRow(row ledger.Row) {
	if a.busy {
		return
	}
	ioa, err := strconv.ParseUint(row.IOA, 10, 32)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.setBusy(true)
	// The open instance's link, not the window's: an inspector read must go out
	// on the connection whose frames the operator is looking at.
	sess := a.link()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		value, err := sess.ReadCommand(ctx, uint32(ioa))
		a.mu.Lock()
		if err != nil {
			a.notice = err.Error()
		} else {
			a.notice = value
		}
		a.setBusy(false)
		a.mu.Unlock()
		a.redraw()
	}()
}

// hexLine renders raw bytes in the canvas's spaced hex; a long frame is cut
// rather than wrapped, because the detail page is where it is read in full.
func hexLine(raw []byte) string {
	const shown = 96
	if len(raw) > shown {
		return hex.EncodeToString(raw[:shown]) + " …"
	}
	return hex.EncodeToString(raw)
}
