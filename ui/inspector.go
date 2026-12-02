package ui

// The ledger's right-hand inspector: the canvas keeps 388px beside the table for
// the selected frame, the last command results, the session and the actions on
// the selected object. It is the reason the ledger is not a full-width table.

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

func (a *App) inspector(c *u.Context, p palette) {
	rows := a.viewRows()
	row, _, ok := a.pickRow(rows)
	u.Column(c).Width(inspectorWide).Shrink(0).FillHeight().MinHeight(0).
		Background(p.Panel).BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).
		Children(func() {
			u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
				u.Column(c).FillWidth().Children(func() {
					if !ok {
						u.Column(c).Padding(14, 14).Gap(4).Children(func() {
							u.Text(c, i18n.T(a.language(), i18n.EmptyLedger)).
								FontSize(typeBody).Bold().TextColor(p.Text)
							u.Text(c, i18n.T(a.language(), i18n.EmptyLedgerHint)).
								FontSize(typeLabel).TextColor(p.TextMuted)
						})
						return
					}
					a.inspectorFrame(c, p, row)
					a.inspectorResults(c, p)
					a.inspectorSession(c, p, rows)
					a.inspectorActions(c, p, row)
				})
			})
		})
}

// section is one panel of the inspector: a 11px heading and its body, closed by
// the single hairline the canvas draws between groups.
func inspectorSection(c *u.Context, p palette, title string, body func()) {
	u.Column(c).FillWidth().Padding(12, 14).Gap(8).
		BorderWidth(0, 0, 1, 0).BorderColor(p.Hairline).Children(func() {
		u.Text(c, title).FontSize(typeLabel).Bold().TextColor(p.TextMuted).LetterSpacing(0.05)
		body()
	})
}

func (a *App) inspectorFrame(c *u.Context, p palette, row ledger.Row) {
	l := a.language()
	inspectorSection(c, p, i18n.T(l, i18n.InspectorSelected), func() {
		u.Row(c).FillWidth().Gap(8).AlignItems(u.Baseline).Children(func() {
			u.Text(c, i18n.T(l, i18n.ColType)).Width(58).Shrink(0).
				FontSize(typeHint).TextColor(p.TextMuted)
			u.Text(c, row.Type).Font("monospace").FontSize(typeData).TextColor(p.Text)
		})
		kv := func(label i18n.Key, value string) {
			u.Row(c).FillWidth().Gap(8).AlignItems(u.Baseline).Children(func() {
				u.Text(c, i18n.T(l, label)).Width(58).Shrink(0).
					FontSize(typeHint).TextColor(p.TextMuted)
				u.Text(c, value).Font("monospace").FontSize(typeData).TextColor(p.Text).
					SingleLine().Ellipsis("…")
			})
		}
		kv(i18n.ColCause, row.Cause)
		kv(i18n.ColCA, row.CA+" / "+row.IOA)
		kv(i18n.ColValue, row.Summary)
		kv(i18n.ColLength, fmt.Sprintf("%d", row.Length))
		kv(i18n.ColStamp, row.At.UTC().Format("2006-01-02 15:04:05.000"))
		u.Text(c, hexLine(row.Raw)).Font("monospace").FontSize(typeHint).
			TextColor(p.TextMuted).SingleLine().Ellipsis("…").
			Padding(8, 9).Radius(7).Background(p.Sunken).Border(1, p.Hairline)
		if b := u.Button(c, i18n.T(l, i18n.ActionOpenDetail)).Shrink(0); b.Clicked() {
			a.selSeq = row.Seq
			a.panel = panelDetail
		}
	})
}

// inspectorResults shows the last three commands; the full history is in the
// command centre.
func (a *App) inspectorResults(c *u.Context, p palette) {
	l := a.language()
	results := a.Sess.Results()
	if len(results) > 3 {
		results = results[len(results)-3:]
	}
	inspectorSection(c, p, i18n.T(l, i18n.InspectorResults), func() {
		if len(results) == 0 {
			u.Text(c, i18n.T(l, i18n.EmptyResults)).FontSize(typeHint).TextColor(p.TextMuted)
			u.Text(c, i18n.T(l, i18n.EmptyResultsHint)).FontSize(typeLabel).TextColor(p.TextMuted).
				SingleLine().Ellipsis("…")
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
			u.Row(c).FillWidth().Gap(7).AlignItems(u.Center).Children(func() {
				u.Row(c).Width(6).Height(6).Shrink(0).Radius(3).Background(ink)
				u.Text(c, r.Kind+" · "+r.Target).FontSize(typeHint).TextColor(p.Text).
					SingleLine().Ellipsis("…")
				u.Row(c).Grow(1).Basis(0)
				u.Text(c, commandOutcome(l, r.Out)+" · "+r.Took.Round(time.Millisecond).String()).
					Font("monospace").FontSize(typeLabel).TextColor(p.TextMuted)
			})
		}
	})
}

func (a *App) inspectorSession(c *u.Context, p palette, rows []ledger.Row) {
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
	inspectorSection(c, p, i18n.T(l, i18n.InspectorSession), func() {
		kv := func(label i18n.Key, value string) {
			u.Row(c).FillWidth().Gap(8).AlignItems(u.Baseline).Children(func() {
				u.Text(c, i18n.T(l, label)).Width(58).Shrink(0).
					FontSize(typeHint).TextColor(p.TextMuted)
				u.Text(c, value).FontSize(typeHint).TextColor(p.Text).SingleLine().Ellipsis("…")
			})
		}
		kv(i18n.FieldChannel, channelLabel(params.Carrier.Kind))
		kv(i18n.FieldStarted, started)
		kv(i18n.FieldParamSet, set)
		kv(i18n.FieldRecording, recording)
	})
}

func channelLabel(kind session.CarrierKind) string {
	switch kind {
	case session.CarrierTLS:
		return "TLS"
	case session.CarrierSerial:
		return "Serial"
	default:
		return "TCP"
	}
}

// inspectorActions are the four the canvas puts under the selected frame.
func (a *App) inspectorActions(c *u.Context, p palette, row ledger.Row) {
	l := a.language()
	inspectorSection(c, p, i18n.T(l, i18n.InspectorActions), func() {
		u.Row(c).FillWidth().Gap(6).Children(func() {
			u.Column(c).Grow(1).Basis(0).Gap(6).Children(func() {
				if b := u.Button(c, i18n.T(l, i18n.ActionReadPoint)).Clicked(); b {
					a.readRow(row)
				}
				if b := u.Button(c, i18n.T(l, i18n.ActionFilterIOA)).Clicked(); b {
					a.filter.IOA = row.IOA
					a.applyFilter()
				}
			})
			u.Column(c).Grow(1).Basis(0).Gap(6).Children(func() {
				if b := u.Button(c, i18n.T(l, i18n.ActionSnapshot)).Clicked(); b {
					c.WriteClipboard(row.Summary)
				}
				if b := u.Button(c, i18n.T(l, i18n.ActionCopyHex)).Clicked(); b {
					c.WriteClipboard(hex.EncodeToString(row.Raw))
				}
			})
		})
	})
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
	a.busy = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		value, err := a.Sess.ReadCommand(ctx, uint32(ioa))
		a.mu.Lock()
		if err != nil {
			a.notice = err.Error()
		} else {
			a.notice = value
		}
		a.busy = false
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
