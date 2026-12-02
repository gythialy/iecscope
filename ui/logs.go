package ui

// The audit trail pane. The endpoint writes one JSON line per tool call; this
// pane reads the tail of that file when it is opened or refreshed — never on a
// frame, because a file read per frame is a file read per keystroke.

import (
	"fmt"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/mcp"
)

// auditLimit bounds what one read keeps. The trail is the agent's whole history;
// the pane is a window on its tail, and an operator looking for more can open
// the file the header names.
const auditLimit = 200

// auditPath is where the endpoint in this window writes its trail. A window
// whose endpoint never started still names the file the next one will write, so
// the pane is never empty for the wrong reason.
func (a *App) auditPath() string {
	if a.Sets == nil {
		return ""
	}
	if a.agent.rt != nil {
		if path := a.agent.rt.AuditPath(); path != "" {
			return path
		}
	}
	return mcp.AuditPath(a.Sets.Root())
}

// loadAudit reads the tail of the trail into the pane's state.
func (a *App) loadAudit() {
	path := a.auditPath()
	a.logAt = time.Now()
	if path == "" {
		a.logs, a.logErr = nil, ""
		return
	}
	lines, err := mcp.ReadAudit(path, auditLimit)
	a.logs = lines
	if err != nil {
		a.logErr = err.Error()
		return
	}
	a.logErr = ""
}

func (a *App) logsPanel(c *u.Context, p palette) {
	l := a.language()
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		u.Row(c).Height(filterHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 14).Gap(10).Children(func() {
			u.Text(c, i18n.T(l, i18n.PaneLogs)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			u.Text(c, i18n.T(l, i18n.LogsHint)).FontSize(typeLabel).TextColor(p.TextMuted)
			grow(c)
			if !a.logAt.IsZero() {
				u.Text(c, a.logAt.Format("15:04:05")).FontSize(typeLabel).TextColor(p.TextMuted)
			}
			if b := u.Button(c, i18n.T(l, i18n.ActionRefresh)).Shrink(0); b.Clicked() {
				a.loadAudit()
			}
		})

		if a.logErr != "" {
			u.Row(c).Shrink(0).FillWidth().Padding(10, 14).Children(func() {
				u.Text(c, i18n.Tf(l, i18n.LogsUnreadable, a.logErr)).
					FontSize(typeHint).TextColor(p.Danger).SingleLine().Ellipsis("…")
			})
		}

		u.Row(c).Height(headerHeight).Shrink(0).FillWidth().Background(p.Sunken).
			BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).Padding(0, 10).Children(func() {
			a.cell(c, p, i18n.T(l, i18n.ColTime), 150, true)
			a.cell(c, p, i18n.T(l, i18n.ColTool), 150, true)
			a.cell(c, p, i18n.T(l, i18n.ColResult), 130, true)
			a.cell(c, p, i18n.T(l, i18n.ColTook), 80, true)
			u.Text(c, i18n.T(l, i18n.ColArgs)).FontSize(typeLabel).Bold().
				TextColor(p.TextMuted).Grow(1).Basis(0)
		})

		if len(a.logs) == 0 {
			u.Row(c).Grow(1).Basis(0).Padding(18, 16).Children(func() {
				u.Text(c, i18n.T(l, i18n.LogsEmpty)).FontSize(typeBody).TextColor(p.TextMuted)
			})
			return
		}

		u.Scroll(c).Grow(1).Basis(0).MinHeight(0).Children(func() {
			u.Column(c).FillWidth().Children(func() {
				for _, line := range a.logs {
					a.logRow(c, p, line)
				}
			})
		})
	})
}

func (a *App) logRow(c *u.Context, p palette, line mcp.AuditLine) {
	ink := p.TextMuted
	result := "ok"
	if !line.OK {
		ink = p.Danger
		result = string(line.Code)
		if result == "" {
			result = "failed"
		}
	}
	at := "—"
	if !line.At.IsZero() {
		at = line.At.Local().Format("2006-01-02 15:04:05")
	}
	u.Row(c).Height(rowHeight).Shrink(0).FillWidth().Padding(0, 10).
		BorderWidth(0, 0, 1, 0).BorderColor(p.Hairline).Children(func() {
		a.dataCell(c, p, at, 150)
		a.dataCell(c, p, line.Tool, 150)
		u.Text(c, result).Width(130).Shrink(0).Font("monospace").
			FontSize(typeData).TextColor(ink).SingleLine().Ellipsis("…")
		a.dataCell(c, p, fmt.Sprintf("%.1f ms", line.TookMS), 80)
		u.Text(c, line.Args).Font("monospace").FontSize(typeHint).
			TextColor(p.TextMuted).Grow(1).Basis(0).SingleLine().Ellipsis("…")
	})
}
