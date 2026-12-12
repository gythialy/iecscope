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
	"errors"
	"os"
	"time"

	s "github.com/egoist/mygo/style"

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
	// agentRemoteRefused is a non-loopback bind. It is not a port problem and
	// must not be reported as one: the endpoint has no TLS, so it refuses to
	// leave the machine unless the caller says so out loud.
	agentRemoteRefused
)

// agentPanel is the group's state. It is written by handlers on the frame
// goroutine and read by the frame, so it lives under App.mu with everything else.
// newAgentPanel makes the three cells the group's controls bind to. The App
// holds them from construction: loadAgent writes them before the first frame,
// and a nil cell there is a panic rather than a default.
func newAgentPanel() agentPanel {
	return agentPanel{
		on:   u.NewSignal(false),
		addr: u.NewSignal(config.DefaultMCPAddr),
		// The gate starts closed: a switch that can move equipment is opened
		// by the operator, not by a default.
		control: u.NewSignal(false),
	}
}

type agentPanel struct {
	// on, addr and control are signals because v1 binds Switch and TextInput to
	// one: the control reads and writes the same cell, so the panel's copy and
	// the control's cannot drift apart.
	on      *u.Signal[bool]
	addr    *u.Signal[string]
	control *u.Signal[bool]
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
	a.agent.addr.Set(s.MCPAddr)
	a.agent.control.Set(s.MCPControl)
	a.agent.on.Set(s.MCPEnabled)
	a.agent.loaded = true
	if a.agent.on.Get() {
		a.startAgent()
	}
}

// agentRoot is the directory settings and the token live in: the same
// settingsRoot every other writer uses (M2), so the token, settings.json
// and appearance can never split across two trees.
func (a *App) agentRoot() (string, bool) {
	root := a.settingsRoot()
	if root == "" {
		return "", false
	}
	return root, true
}

// startAgent brings the endpoint up. The switch is only left on when it worked:
// a switch that stays on over a dead port teaches the operator nothing.
func (a *App) startAgent() {
	root, ok := a.agentRoot()
	if !ok {
		a.agent.on.Set(false)
		a.agent.fail, a.agent.err = agentTokenFailed, ""
		return
	}
	token, err := config.EnsureToken(root)
	if err != nil {
		a.agent.on.Set(false)
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
		return
	}
	rt, err := mcp.StartRuntime(mcp.RuntimeOptions{
		Addr:      a.agent.addr.Get(),
		Token:     token,
		Control:   a.agent.control.Get(),
		Workspace: workdir(),
		// The trail is what the log pane reads: opening it here is what makes
		// the endpoint's calls visible at all.
		AuditPath: mcp.AuditPath(root),
	})
	if err != nil {
		a.agent.on.Set(false)
		if errors.Is(err, mcp.ErrRemoteBind) {
			// Not a port problem: the bind itself is refused, and the hint
			// beside the switch already says what would allow it.
			a.agent.fail, a.agent.err = agentRemoteRefused, ""
			return
		}
		a.agent.fail, a.agent.err = agentListenFailed, err.Error()
		return
	}
	a.agent.rt, a.agent.token = rt, token
	a.agent.started = time.Now()
	a.agent.fail, a.agent.err = agentOK, ""
}

// boundAddr is the address the endpoint answers on: the one the kernel chose
// while it is listening, the configured one while it is not. Port 0 in the
// field means "ask the kernel", so the field alone is not an address a client
// could use.
func (a *App) boundAddr() string {
	if a.agent.rt != nil {
		return a.agent.rt.Addr()
	}
	return a.agent.addr.Peek()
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
	if on == a.agent.on.Get() {
		return
	}
	a.agent.armed = false
	if on {
		a.agent.on.Set(true)
		a.startAgent()
	} else {
		a.agent.on.Set(false)
		a.stopAgent()
	}
	a.saveAgent()
}

// setAgentControl restarts the endpoint when the gate changes: the server reads
// the policy when it is built, so the only way to apply it is a new one.
func (a *App) setAgentControl(on bool) {
	if on == a.agent.control.Get() {
		return
	}
	a.agent.control.Set(on)
	if a.agent.on.Get() {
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
	if a.agent.on.Get() {
		a.stopAgent()
		a.startAgent()
	}
}

// saveAgent stores the switches through the single locked entry (M2): Load,
// change only the three MCP fields, Save — so Language/Theme on disk are
// preserved instead of being reset to zero by a whole-file rewrite. A save
// that fails is reported in the group: the endpoint may still be running,
// but the next launch would not know.
func (a *App) saveAgent() {
	root, ok := a.agentRoot()
	if !ok {
		return
	}
	enabled, addr, control := a.agent.on.Get(), a.agent.addr.Get(), a.agent.control.Get()
	if _, err := config.UpdateSettings(root, func(s *config.Settings) {
		s.MCPEnabled = enabled
		s.MCPAddr = addr
		s.MCPControl = control
	}); err != nil {
		a.agent.fail, a.agent.err = agentTokenFailed, err.Error()
	}
}

// agentSection draws the group. The address row stays visible when the switch is
// off — it is the only moment it can be edited — and becomes read-only text once
// the endpoint is listening.
func (a *App) agentSection(p palette) {
	l := a.language()

	settingsRow(p, i18n.T(l, i18n.AgentAccess), i18n.T(l, i18n.AgentDesc), func() {
		// v1 binds the switch to the signal: the control writes the cell and the
		// handler starts or stops the endpoint, so a press is one path.
		sw := u.Switch(a.agent.on, i18n.T(l, i18n.AgentAccess))
		sw.OnChange(func() { a.setAgentEnabled(a.agent.on.Peek()) })
		// The word and the hint follow the switch: a Get in this body would be
		// read once, as the page was made, and a press would change nothing on
		// screen.
		u.Dynamic(func() {
			on := a.agent.on.Get()
			u.Text(switchWord(l, on)).Style(s.FontSize(typeCaption), s.TextColor(p.Text))
			grow()
			word := i18n.AgentHintOff
			if on {
				word = i18n.AgentHintOn
			}
			hint(p, i18n.T(l, word))
		})
	})

	// The row explains the endpoint itself; MCPAddrHint is the trailing line that
	// only makes sense while it is listening and the field is read-only.
	settingsRow(p, i18n.T(l, i18n.FieldMCPAddr), i18n.Tf(l, i18n.MCPEndpoint, a.agent.addr.Peek()), func() {
		if a.agent.on.Peek() {
			u.Text(a.boundAddr()).Style(s.FontSize(typeCaption), s.TextColor(p.Text))
			grow()
			hint(p, i18n.T(l, i18n.MCPAddrHint))
			return
		}
		// OnSubmit returns the input itself, so it is called before Style: a
		// style returns a plain Element and the method is gone after it.
		field := u.TextInput(a.agent.addr).OnSubmit(func() { a.saveAgent() }).
			Style(s.Width(200), s.Height(28))
		field.Label(i18n.T(l, i18n.FieldMCPAddr))
		grow()
	})

	// Two Shows rather than two ifs: the switch is pressed after this body ran,
	// and a plain read here would decide once, while it was off.
	u.Show(func() bool { return a.agent.on.Get() }, func() {
		a.agentTokenRow(p, l)
		a.agentControlRow(p, l)
	})
	u.Show(func() bool { return a.agent.on.Get() || a.agent.fail != agentOK }, func() {
		a.agentStatusRow(p, l)
	})

	if msg := a.agentMessage(l); msg != "" {
		u.Row().Style(s.Width(s.Percent(100)), s.Padding(6, 16)).Children(func() {
			u.Text(msg).Style(s.FontSize(typeHint), s.TextColor(p.Danger))
		})
	}

	// The confirmation is an overlay, so it covers the card it was opened from.
	if a.agent.confirm {
		a.agentDialog(p, l)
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
func (a *App) agentTokenRow(p palette, l i18n.Lang) {
	settingsRow(p, i18n.T(l, i18n.FieldMCPToken), i18n.T(l, i18n.TokenDesc), func() {
		u.Text(maskToken(a.agent.token)).Style(s.FontSize(typeCaption), s.TextColor(p.Text))
		copy := btn(i18n.T(l, i18n.ActionCopy)).Style(s.NoShrink(true))
		copy.OnClick(func() {
			u.Current().Clipboard().SetText(a.agent.token)
			a.notice = i18n.T(l, i18n.MCPCopied)
		})
		regen := btn(i18n.T(l, i18n.ActionRegen)).Style(s.NoShrink(true),
			s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
		regen.OnClick(func() {
			if a.agent.armed {
				a.agent.armed = false
				a.regenerateToken()
			} else {
				a.agent.armed = true
				a.notice = i18n.T(l, i18n.MCPRegenArm)
			}
		})
		grow()
		hint(p, i18n.T(l, i18n.MCPRegenHint))
	})
}

// agentControlRow is the gate: off shows read-only, on shows the warning word.
// Turning it on opens the dialog first; the switch itself only reflects the
// committed value, so cancelling leaves it off.
func (a *App) agentControlRow(p palette, l i18n.Lang) {
	settingsRow(p, i18n.T(l, i18n.FieldMCPCtrl), i18n.T(l, i18n.ControlDesc), func() {
		// The switch writes the signal; the handler opens the dialog or clears
		// the gate. A local copy would be written and then discarded, which is
		// what the old Changed() shape did here.
		sw := u.Switch(a.agent.control, i18n.T(l, i18n.FieldMCPCtrl))
		sw.OnChange(func() {
			if a.agent.control.Get() {
				a.agent.confirm = true
				// The dialog is mounted by its cell, so arming the gate opens it.
				a.dialogCell("agent").Set(true)
			} else {
				a.setAgentControl(false)
			}
		})
		// The word follows the control: it is toggled after this row was made.
		u.Dynamic(func() {
			word, ink := i18n.MCPReadOnly, p.TextMuted
			if a.agent.control.Get() {
				word, ink = i18n.MCPControlOn, p.Warning
			}
			u.Text(i18n.T(l, word)).Style(s.FontSize(typeCaption), s.TextColor(ink))
			grow()
		})
	})
}

// agentStatusRow reports the endpoint: listening and how many clients, or the
// failure that kept it down. The pill carries a word, not only a colour.
func (a *App) agentStatusRow(p palette, l i18n.Lang) {
	settingsRow(p, i18n.T(l, i18n.MCPStatus), i18n.T(l, i18n.StatusDesc), func() {
		// The chip is the contract's AgentSwitch.Status: the word for what the
		// endpoint is doing, then the address it is doing it on. A failure
		// replaces the word with the reason, in the error's colour.
		switch a.agent.fail {
		case agentListenFailed:
			statusChip(i18n.T(l, i18n.MCPPortTaken), p.ErrBG, p.ErrInk, false)
		case agentTokenFailed:
			statusChip(i18n.T(l, i18n.MCPTokenBad), p.ErrBG, p.ErrInk, false)
		case agentRemoteRefused:
			statusChip(i18n.T(l, i18n.AgentHintOn), p.WarnBG, p.WarnInk, false)
		default:
			statusChip(observableText(l, ObsAgentSwitchStatus)+" · "+a.boundAddr(), p.OkBG, p.OkInk, true)
		}
		if a.agent.on.Peek() && a.agent.rt != nil {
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
			u.Text(line).Style(s.FontSize(typeHint), s.TextColor(p.TextMuted))
		}
		grow()
		audit := btn(i18n.T(l, i18n.ActionViewAudit)).Style(s.NoShrink(true))
		audit.OnClick(func() {
			a.panel.Set(panelLogs)
			a.viewCellSync()
			a.loadAudit()
		})
	})
}

// agentDialogCell is the gate's dialog state, made once with the window along
// with the watch that clears the gate as it closes. Registered here, never in
// the paint that draws it: a watch in a painter is added again every frame.
func (a *App) agentDialogCell() *u.Signal[bool] {
	if a.agentDialogSig == nil {
		a.agentDialogSig = a.dialogCell("agent")
		// The gate is what the dialog is *about*: the dialog shows while it is
		// armed, and arming it opens the dialog.
		u.Watch(func() bool { return a.agent.confirm }, func(v, prev bool) {
			if v != prev {
				a.agentDialogSig.Set(v)
			}
		})
		u.Watch(func() bool { return a.agentDialogSig.Get() }, func(v, prev bool) {
			if v == prev {
				return
			}
			if !v {
				a.agent.confirm = false
			}
		})
	}
	return a.agentDialogSig
}

// agentDialog is the canvas's confirmation card: title, what will happen, and
// two buttons with the destructive one named. DialogBase is the official
// no-look dialog, so focus, Escape and the dialog role come with it.
func (a *App) agentDialog(p palette, l i18n.Lang) {
	// The dialog owns its own open cell, and its handler clears the gate on the
	// panel: reading the cell after DialogBase returned always read true,
	// because the overlay's backdrop writes it on the next press.
	// The dialog is mounted by its cell, and the press that arms the gate sets
	// it: a write here would be a write in a body, which v1 reports.
	open := a.agentDialogCell()
	u.DialogBase(open, func(backdrop, panel u.Element) {
		backdrop.Style(s.Background(s.RGBA(15, 21, 24, 0.42)))
		panel.Style(s.Width(520), s.Padding(18, 20), s.Radius(cardRadius),
			s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Hairline),
			s.Gap(10)).Children(func() {
			u.Text(i18n.T(l, i18n.MCPConfirm)).Style(s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			u.Text(i18n.T(l, i18n.MCPConfirmBody)).Style(s.FontSize(typeCaption), s.TextColor(p.TextMuted))
			u.Row().Style(s.Justify(s.End), s.Gap(8), s.Padding(8, 0)).Children(func() {
				cancel := btn(i18n.T(l, i18n.ActionCancel)).Style(s.NoShrink(true))
				cancel.OnClick(func() {
					a.agent.confirm = false
					open.Set(false)
				})
				on := btn(i18n.T(l, i18n.MCPControlOn)).Style(s.NoShrink(true), s.BorderWidth(1), s.BorderColor(p.Danger),
					s.TextColor(p.Danger))
				on.OnClick(func() {
					a.setAgentControl(true)
					open.Set(false)
				})
			})
		})
	})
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
