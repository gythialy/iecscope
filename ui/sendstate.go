package ui

import (
	"time"

	s "github.com/egoist/mygo/style"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// The send button's four states (S14.15–17). The canvas draws them as one button
// that changes its icon and word in place, keeping its width so the form's
// controls next to it do not jump when it changes.
type sendState uint8

const (
	// sendIdle is the button before anything was pressed: 发送.
	sendIdle sendState = iota
	// sendBusy is while the frame is on its way: 发送中.
	sendBusy
	// sendDone is the moment after the station confirmed: 已发送, for doneLinger.
	sendDone
	// sendFailed is a send that timed out or was refused: 重试, in the danger
	// colour. It stays until the operator presses it again.
	sendFailed
)

// doneLinger is how long 已发送 stays before the button returns to 发送. F3.x
// asks for a moment of confirmation, not a state that has to be cleared.
const doneLinger = 1200 * time.Millisecond

// settleSend moves a finished send back to idle once doneLinger has passed. It
// is called from the frame, so it costs nothing when the button is idle.
func (a *App) settleSend(now time.Time) {
	if a.cmd.sendState == sendDone && now.Sub(a.cmd.sendAt) >= doneLinger {
		a.cmd.sendState = sendIdle
	}
}

// sendButton is the one button S14.15–17 watches: the same width through all
// four states, so the form beside it does not shift when it changes.
//
// 重试 leaves the operator a way back without retyping: it is the same press,
// and the form is untouched.
func (a *App) sendButton(p palette, l i18n.Lang) {
	a.settleSend(time.Now())

	label := i18n.T(l, i18n.ActionSend)
	danger := false
	switch a.cmd.sendState {
	case sendBusy:
		label = i18n.T(l, i18n.ActionSending)
	case sendDone:
		label = i18n.T(l, i18n.ActionSent)
	case sendFailed:
		label = i18n.T(l, i18n.ActionRetry)
		danger = true
	}

	// commandNotReady (below, beside sendButton's own gate) is the one
	// readiness predicate every command control shares; the ribbon above
	// keeps its own label switch and does not re-decide readiness inline.

	// The id rides the tooltip: Label replaces what a leaf draws, so naming the
	// button by its observable would take its words off the button.
	// NoShrink and an explicit minimum: inside a row the cross axis stretches and
	// the main axis squeezes, so a button that asks for its width without a floor
	// comes out zero wide.
	b := btn(label).Style(s.Width(sendButtonW), s.MinWidth(sendButtonW),
		s.TextColor(p.OnAccent), s.Background(p.Accent)).
		Tooltip(observableText(l, ObsCommandSend))
	// A replay is nobody talking: the frames come from a file, so a command
	// pressed over them would be answered by a station that is not there
	// (S18.3). The controls come back when the replay ends.
	b.Disabled(func() bool { return a.commandNotReady() })
	if danger {
		b = b.Style(s.BorderWidth(1), s.BorderColor(p.Danger), s.TextColor(p.Danger))
	}
	b.OnClick(func() {
		if a.cmd.sendState == sendBusy || a.busy || a.replayRunning() {
			return
		}
		a.setBusy(true)
		a.cmd.sendState = sendBusy
		a.cmd.sendAt = time.Now()
		go a.send()
	})
}

// commandNotReady is the one readiness gate every command control shares
// (F4.5/S3.3): not Ready, busy, or replaying means dead. It subscribes to the
// frame counter first — a session's state is not a signal, and a binding
// that never re-runs would keep the first frame's answer forever.
func (a *App) commandNotReady() bool {
	_ = a.tick.Get()
	st, _ := a.link().State()
	return st != session.Ready || a.busyNow() || a.replayRunning()
}
