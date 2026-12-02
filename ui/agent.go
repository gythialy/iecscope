package ui

// Agent access (F11.13): one group in the settings pane starts a standalone MCP
// endpoint. It owns its own session — an agent connects and configures through
// the tools — so the window's link is never shared and the two ledgers never
// mix. The switch is the start button; there is no Apply.
//
// The layout follows the approved canvas (art_0mx5f4lev8a6cfa5b9b896733): a
// hairline between groups, a two-line label on the left, the control on the
// right, and a state pill that carries a word as well as a colour.

import (
	"os"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/mcp"
)

// agentFailure says why the endpoint is not up, which is what the status chip
// reports. The raw error is kept beside it for the detail line.
type agentFailure uint8

const (
	agentOK agentFailure = iota
	agentTokenFailed
	agentListenFailed
)

// agentPanel is the group's state. It is written by handlers on the frame
// goroutine and read by the frame, so it lives under App.mu with everything else.
type agentPanel struct {
	on      bool
	addr    string
	control bool
	token   string
	rt      *mcp.Runtime
	// started is when the endpoint came up, which the status row reports as an
	// uptime. Zero while it is down.
	started time.Time

	fail agentFailure
	err  string

	// confirm is the one dialog this group opens: commands on, which can move
	// real equipment.
	confirm bool
	// armed is the second press of Regenerate, which drops connected clients.
	armed bool
	// loaded is false when the configuration directory could not be opened, in
	// which case the group says so instead of pretending to save.
	loaded bool
}

// loadAgent reads the stored switches and brings the endpoint up when it was on
// last time. A failure is reported in the group; it never stops the window.
func (a *App) loadAgent() {
	root, ok := a.agentRoot()
	if !ok {
		a.agent.loaded = false
		return
	}
	s, err := config.LoadSettings(root)
	if err != nil {
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
	}
	a.agent.addr = s.MCPAddr
	a.agent.control = s.MCPControl
	a.agent.on = s.MCPEnabled
	a.agent.loaded = true
	if a.agent.on {
		a.startAgent()
	}
}

// agentRoot is the directory settings and the token live in.
func (a *App) agentRoot() (string, bool) {
	if a.Sets == nil {
		return "", false
	}
	return a.Sets.Root(), true
}

// startAgent brings the endpoint up. The switch is only left on when it worked:
// a switch that stays on over a dead port teaches the operator nothing.
func (a *App) startAgent() {
	root, ok := a.agentRoot()
	if !ok {
		a.agent.on = false
		a.agent.fail, a.agent.err = agentTokenFailed, ""
		return
	}
	token, err := config.EnsureToken(root)
	if err != nil {
		a.agent.on = false
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
		return
	}
	rt, err := mcp.StartRuntime(mcp.RuntimeOptions{
		Addr:      a.agent.addr,
		Token:     token,
		Control:   a.agent.control,
		Workspace: workdir(),
		// The trail is what the log pane reads: opening it here is what makes
		// the endpoint's calls visible at all.
		AuditPath: mcp.AuditPath(root),
	})
	if err != nil {
		a.agent.on = false
		a.agent.fail, a.agent.err = agentListenFailed, err.Error()
		return
	}
	a.agent.rt, a.agent.token = rt, token
	a.agent.started = time.Now()
	a.agent.fail, a.agent.err = agentOK, ""
}

// stopAgent closes the endpoint and the session it served.
func (a *App) stopAgent() {
	if a.agent.rt != nil {
		a.agent.rt.Stop()
		a.agent.rt = nil
	}
	a.agent.started = time.Time{}
}

// setAgentEnabled flips the switch and saves it. The endpoint starts before the
// setting is written, so a port that is taken does not come back as "on" on the
// next launch.
func (a *App) setAgentEnabled(on bool) {
	if on == a.agent.on {
		return
	}
	a.agent.armed = false
	if on {
		a.agent.on = true
		a.startAgent()
	} else {
		a.agent.on = false
		a.stopAgent()
	}
	a.saveAgent()
}

// setAgentControl restarts the endpoint when the gate changes: the server reads
// the policy when it is built, so the only way to apply it is a new one.
func (a *App) setAgentControl(on bool) {
	if on == a.agent.control {
		return
	}
	a.agent.control = on
	if a.agent.on {
		a.stopAgent()
		a.startAgent()
	}
	a.saveAgent()
}

// regenerateToken writes a new token and restarts the endpoint, because the
// running server still holds the old one.
func (a *App) regenerateToken() {
	root, ok := a.agentRoot()
	if !ok {
		return
	}
	token, err := config.RegenerateToken(root)
	if err != nil {
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
		return
	}
	a.agent.token = token
	if a.agent.on {
		a.stopAgent()
		a.startAgent()
	}
}

// saveAgent stores the switches. A save that fails is reported in the group: the
// endpoint may still be running, but the next launch would not know.
func (a *App) saveAgent() {
	root, ok := a.agentRoot()
	if !ok {
		return
	}
	err := config.SaveSettings(root, config.Settings{
		MCPEnabled: a.agent.on,
		MCPAddr:    a.agent.addr,
		MCPControl: a.agent.control,
	})
	if err != nil {
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
	}
}

// agentSection draws the group. The address row stays visible when the switch is
// off — it is the only moment it can be edited — and becomes read-only text once
// the endpoint is listening.
func (a *App) agentSection(c *u.Context, p palette) {
	l := a.language()

	settingsRow(c, p, i18n.T(l, i18n.AgentAccess), i18n.T(l, i18n.AgentDesc), func() {
		on := a.agent.on
		sw := u.Switch(c, &on).Label(i18n.T(l, i18n.AgentAccess))
		if sw.Changed() {
			a.setAgentEnabled(on)
		}
		u.Text(c, switchWord(l, a.agent.on)).FontSize(typeCaption).TextColor(p.Text)
		grow(c)
		word := i18n.AgentHintOff
		if a.agent.on {
			word = i18n.AgentHintOn
		}
		hint(c, p, i18n.T(l, word))
	})

	// The row explains the endpoint itself; MCPAddrHint is the trailing line that
	// only makes sense while it is listening and the field is read-only.
	settingsRow(c, p, i18n.T(l, i18n.FieldMCPAddr), i18n.Tf(l, i18n.MCPEndpoint, a.agent.addr), func() {
		if a.agent.on {
			shown := a.agent.addr
			if a.agent.rt != nil {
				shown = a.agent.rt.Addr()
			}
			u.Text(c, shown).FontSize(typeCaption).TextColor(p.Text)
			grow(c)
			hint(c, p, i18n.T(l, i18n.MCPAddrHint))
			return
		}
		field := u.TextInput(c, &a.agent.addr).Width(200).Height(28).
			Label(i18n.T(l, i18n.FieldMCPAddr))
		if field.Submitted() {
			a.saveAgent()
		}
		grow(c)
	})

	if a.agent.on {
		a.agentTokenRow(c, p, l)
		a.agentControlRow(c, p, l)
	}
	if a.agent.on || a.agent.fail != agentOK {
		a.agentStatusRow(c, p, l)
	}

	if msg := a.agentMessage(l); msg != "" {
		u.Row(c).FillWidth().Padding(6, 16).Children(func() {
			u.Text(c, msg).FontSize(typeHint).TextColor(p.Danger).SingleLine().Ellipsis("…")
		})
	}

	// The confirmation is an overlay, so it covers the card it was opened from.
	if a.agent.confirm {
		a.agentDialog(c, p, l)
	}
}

// agentMessage is the one line the group adds when it cannot be trusted: the
// configuration directory could not be opened, or starting failed.
func (a *App) agentMessage(l i18n.Lang) string {
	if !a.agent.loaded {
		return i18n.T(l, i18n.MCPUnavailable)
	}
	return a.agent.err
}

// agentTokenRow shows the token masked, with the two actions that touch it.
func (a *App) agentTokenRow(c *u.Context, p palette, l i18n.Lang) {
	settingsRow(c, p, i18n.T(l, i18n.FieldMCPToken), i18n.T(l, i18n.TokenDesc), func() {
		u.Text(c, maskToken(a.agent.token)).FontSize(typeCaption).TextColor(p.Text)
		if u.Button(c, i18n.T(l, i18n.ActionCopy)).Shrink(0).Clicked() {
			c.Services().WriteClipboard(a.agent.token)
			a.notice = i18n.T(l, i18n.MCPCopied)
		}
		if u.Button(c, i18n.T(l, i18n.ActionRegen)).Shrink(0).Clicked() {
			if a.agent.armed {
				a.agent.armed = false
				a.regenerateToken()
			} else {
				a.agent.armed = true
				a.notice = i18n.T(l, i18n.MCPRegenArm)
			}
		}
		grow(c)
		hint(c, p, i18n.T(l, i18n.MCPRegenHint))
	})
}

// agentControlRow is the gate: off shows read-only, on shows the warning word.
// Turning it on opens the dialog first; the switch itself only reflects the
// committed value, so cancelling leaves it off.
func (a *App) agentControlRow(c *u.Context, p palette, l i18n.Lang) {
	settingsRow(c, p, i18n.T(l, i18n.FieldMCPCtrl), i18n.T(l, i18n.ControlDesc), func() {
		want := a.agent.control
		sw := u.Switch(c, &want).Label(i18n.T(l, i18n.FieldMCPCtrl))
		if sw.Changed() {
			if want {
				a.agent.confirm = true
			} else {
				a.setAgentControl(false)
			}
		}
		word, ink := i18n.MCPReadOnly, p.TextMuted
		if a.agent.control {
			word, ink = i18n.MCPControlOn, p.Warning
		}
		u.Text(c, i18n.T(l, word)).FontSize(typeCaption).TextColor(ink)
		grow(c)
	})
}

// agentStatusRow reports the endpoint: listening and how many clients, or the
// failure that kept it down. The pill carries a word, not only a colour.
func (a *App) agentStatusRow(c *u.Context, p palette, l i18n.Lang) {
	settingsRow(c, p, i18n.T(l, i18n.MCPStatus), i18n.T(l, i18n.StatusDesc), func() {
		switch a.agent.fail {
		case agentListenFailed:
			statusChip(c, i18n.T(l, i18n.MCPPortTaken), p.ErrBG, p.ErrInk, false)
		case agentTokenFailed:
			statusChip(c, i18n.T(l, i18n.MCPTokenBad), p.ErrBG, p.ErrInk, false)
		default:
			statusChip(c, i18n.T(l, i18n.MCPListening), p.OkBG, p.OkInk, true)
		}
		if a.agent.on && a.agent.rt != nil {
			clients := a.agent.rt.Clients()
			word := i18n.T(l, i18n.MCPNoClients)
			if clients > 0 {
				word = i18n.Tf(l, i18n.MCPClients, clients)
			}
			// The three answers the canvas asks for: can it be reached, is
			// anyone using it, how long has it been up.
			line := word
			if !a.agent.started.IsZero() {
				line = word + " · " + i18n.Tf(l, i18n.MCPUptime, uptime(time.Since(a.agent.started)))
			}
			u.Text(c, line).FontSize(typeHint).TextColor(p.TextMuted)
		}
		grow(c)
		if b := u.Button(c, i18n.T(l, i18n.ActionViewAudit)).Shrink(0); b.Clicked() {
			a.panel = panelLogs
			a.loadAudit()
		}
	})
}

// agentDialog is the canvas's confirmation card: title, what will happen, and
// two buttons with the destructive one named. DialogBase is the official
// no-look dialog, so focus, Escape and the dialog role come with it.
func (a *App) agentDialog(c *u.Context, p palette, l i18n.Lang) {
	open := true
	u.DialogBase(c, &open, func(backdrop, panel u.Element) {
		backdrop.Background(u.RGBA(15, 21, 24, 0.42))
		panel.Width(520).Padding(18, 20).Radius(14).Background(p.Panel).
			Border(1, p.Hairline).Gap(10).Children(func() {
			u.Text(c, i18n.T(l, i18n.MCPConfirm)).FontSize(typeTitle).Bold().TextColor(p.Text)
			u.Text(c, i18n.T(l, i18n.MCPConfirmBody)).FontSize(typeCaption).TextColor(p.TextMuted)
			u.Row(c).Justify(u.End).Gap(8).Padding(8, 0).Children(func() {
				if u.Button(c, i18n.T(l, i18n.ActionCancel)).Clicked() {
					a.agent.confirm = false
				}
				allow := u.Button(c, i18n.T(l, i18n.ActionAllow)).Shrink(0)
				allow.BorderColor(p.Danger).TextColor(p.Danger)
				if allow.Clicked() {
					a.agent.confirm = false
					a.setAgentControl(true)
				}
			})
		})
	})
	if !open {
		a.agent.confirm = false
	}
}

// workdir is the root a plan path is resolved against.
func workdir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func switchWord(l i18n.Lang, on bool) string {
	if on {
		return i18n.T(l, i18n.MCPOn)
	}
	return i18n.T(l, i18n.MCPOff)
}

// maskToken is what the pane shows instead of the secret. The length is fixed so
// the row does not reveal how long the token is.
func maskToken(token string) string {
	if token == "" {
		return "—"
	}
	return "••••••••••••••••"
}
