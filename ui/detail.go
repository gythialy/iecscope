package ui

import (
	"encoding/hex"
	"fmt"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/ledger"
)

// detailPanel is F3: one frame opened down to the byte. The fields come from
// g60870's trace package, so the offsets the viewer shows are the decoder's own,
// not a second implementation of the lengths.
func (a *App) detailPanel(c *u.Context, p palette) {
	rows := a.Rows.Snapshot()
	row, at, ok := a.pickRow(rows)
	if !ok {
		u.Column(c).Grow(1).Basis(0).Padding(24, 24).Children(func() {
			u.Text(c, "还没有报文").FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, "连接并总召一次，再回来看这一帧的逐字节解释。").FontSize(typeLabel).TextColor(p.TextMuted)
		})
		return
	}

	// The frame is traced with the layer it arrived under, so a 101 session's
	// FT1.2 rows are walked as FT1.2 instead of being reported as a broken 104
	// frame.
	fields, err := trace.Frame(row.Raw, a.Sess.Proto(), a.Sess.Fields())

	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Background(p.Panel).Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, "报文详情").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, fmt.Sprintf("#%d", row.Seq)).FontSize(typeData).TextColor(p.Text)
			u.Text(c, fmt.Sprintf("%s · %d 字节", row.Dir.String(), row.Length)).FontSize(typeData).TextColor(p.TextMuted)
			if err != nil {
				u.Text(c, "部分解析："+err.Error()).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
			}
			u.Row(c).Grow(1).Basis(0)
			if b := u.Button(c, "上一条").Shrink(0); b.Clicked() {
				a.stepRow(rows, at, -1)
			}
			if b := u.Button(c, "下一条").Shrink(0); b.Clicked() {
				a.stepRow(rows, at, 1)
			}
		})

		u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).Padding(0, 8).Children(func() {
			a.cell(c, p, "层", 76, true)
			a.cell(c, p, "元素", 190, true)
			u.Text(c, "值").FontSize(typeLabel).Bold().TextColor(p.TextMuted).Grow(1)
			a.cell(c, p, "偏移", 56, true)
			a.cell(c, p, "长度", 48, true)
			a.cell(c, p, "字节", 190, true)
		})

		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for _, f := range fields {
					a.fieldRow(c, p, f)
				}
			})
		})

		// The offsets must tile the frame exactly. Saying it on screen is the
		// whole point of F3.3: a gap or an overlap is a bug, not a rounding.
		covered := 0
		for _, f := range fields {
			covered += f.Length
		}
		u.Row(c).Height(statusHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(1, 0, 0, 0).BorderColor(p.Hairline).Padding(0, 14).Children(func() {
			u.Text(c, fmt.Sprintf("偏移之和 %d / 帧长 %d", covered, row.Length)).
				FontSize(typeLabel).TextColor(p.TextMuted)
			if covered != row.Length {
				u.Text(c, "有空洞或重叠").FontSize(typeLabel).Bold().TextColor(p.Danger)
			}
			u.Row(c).Grow(1).Basis(0)
			u.Text(c, "时标 UTC · 转换只改显示").FontSize(typeLabel).TextColor(p.TextMuted)
		})
	})
}

func (a *App) fieldRow(c *u.Context, p palette, f trace.Field) {
	ink := p.TextMuted
	switch f.Layer {
	case trace.LayerAPCI, trace.LayerFT12:
		ink = p.TextMuted
	case trace.LayerASDU:
		ink = p.Accent
	}
	u.Row(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 8).
		BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Children(func() {
		u.Text(c, string(f.Layer)).Width(76).Shrink(0).FontSize(typeLabel).TextColor(ink)
		a.cell(c, p, f.Name, 190, false)
		u.Text(c, f.Value).Font("monospace").FontSize(typeData).TextColor(p.Text).Grow(1).
			SingleLine().Ellipsis("…")
		a.dataCell(c, p, fmt.Sprint(f.Offset), 56)
		a.dataCell(c, p, fmt.Sprint(f.Length), 48)
		u.Text(c, hex.EncodeToString(f.Raw)).Width(190).Shrink(0).Font("monospace").
			FontSize(typeData).TextColor(p.TextMuted).SingleLine().Ellipsis("…")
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
