package ui

// The audit trail pane. The endpoint writes one JSON line per tool call; this
// pane reads the tail of that file when it is opened or refreshed — never on a
// frame, because a file read per frame is a file read per keystroke.

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/mcp"
)

// auditLimit bounds what one read keeps. The trail is the agent's whole history;
// the pane is a window on its tail, and an operator looking for more can open the
// file the header names.
const auditLimit = 200

// auditPath is where the endpoint in this window writes its trail. A window whose
// endpoint never started still names the file the next one will write, so the
// pane is never empty for the wrong reason.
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

func (a *App) logsPanel(p palette) {
	l := a.language()
	u.Column().Style(
		s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Percent(100)),
	).Children(func() {
		u.Row().Style(
			s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
			s.Padding(0, 14), s.Gap(10),
		).Children(func() {
			u.Text(i18n.T(l, i18n.PaneLogs)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.LogsHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			grow()
			if !a.logAt.IsZero() {
				u.Text(a.logAt.Format("15:04:05")).Style(
					s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			}
			refresh := u.Button(i18n.T(l, i18n.ActionRefresh)).Style(s.NoShrink(true))
			refresh.OnClick(func() { a.loadAudit() })
		})

		if a.logErr != "" {
			u.Row().Style(s.NoShrink(true), s.Width(s.Percent(100)), s.Padding(10, 14)).
				Children(func() {
					u.Text(i18n.Tf(l, i18n.LogsUnreadable, a.logErr)).Style(
						s.FontSize(typeHint), s.TextColor(p.Danger),
						s.SingleLine(true), s.Ellipsis("…"))
				})
		}

		u.Row().Style(
			s.Height(headerHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline),
			s.Padding(0, 10),
		).Children(func() {
			a.cell(p, i18n.T(l, i18n.ColTime), 150, true)
			a.cell(p, i18n.T(l, i18n.ColTool), 150, true)
			a.cell(p, i18n.T(l, i18n.ColResult), 130, true)
			a.cell(p, i18n.T(l, i18n.ColTook), 80, true)
			u.Text(i18n.T(l, i18n.ColArgs)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold),
				s.TextColor(p.TextMuted), s.Grow(1), s.Basis(0))
		})

		if len(a.logs) == 0 {
			u.Row().Style(s.Grow(1), s.Basis(0), s.Padding(18, 16)).Children(func() {
				u.Text(i18n.T(l, i18n.LogsEmpty)).Style(
					s.FontSize(typeBody), s.TextColor(p.TextMuted))
			})
			return
		}

		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100))).Children(func() {
				for _, line := range a.logs {
					a.logRow(p, line)
				}
			})
		})
	})
}

func (a *App) logRow(p palette, line mcp.AuditLine) {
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
	u.Row().Style(
		s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Padding(0, 10),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
	).Children(func() {
		a.dataCell(p, at, 150)
		a.dataCell(p, line.Tool, 150)
		u.Text(result).Style(
			s.Width(130), s.NoShrink(true), s.Font("monospace"),
			s.FontSize(typeData), s.TextColor(ink),
			s.SingleLine(true), s.Ellipsis("…"))
		a.dataCell(p, fmt.Sprintf("%.1f ms", line.TookMS), 80)
		u.Text(line.Args).Style(
			s.Font("monospace"), s.FontSize(typeHint), s.TextColor(p.TextMuted),
			s.Grow(1), s.Basis(0), s.SingleLine(true), s.Ellipsis("…"))
	})
}
