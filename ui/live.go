package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
)

// The live indicator (S14.7–9): a connection that is carrying frames shows a
// pulsing dot; one that has been quiet for liveQuiet shows a static one.
//
// The signal is the ledger's length, not a timestamp: every frame that arrives
// or leaves grows the buffer, so "did it grow since the last look" is the whole
// question and it needs no clock from the session.
//
// An earlier draft read counters off the instance snapshot, which nothing ever
// writes — the dot would have been permanently still and its tests passed on a
// fixture that moved the counters by hand. The ledger is what actually moves.

// liveQuiet is how long without a frame makes a connection "quiet" (S14.8:
// three seconds).
const liveQuiet = 3 * time.Second

// liveDotSize is the canvas's .dot: seven pixels, a circle.
const liveDotSize = 7

// liveTrack remembers one connection's last counter and when it changed. A
// change means frames are moving; no change for liveQuiet means they stopped.
type liveTrack struct {
	// frames is the ledger's length when this connection was last seen moving.
	frames int
	at     time.Time
}

// liveAt reports whether the instance is carrying frames right now.
//
// It is called once per row per frame and keeps its own memory: the ledger only
// ever grows, so "did it grow since the last look" is the whole question.
func (a *App) liveAt(id string, now time.Time) bool {
	// liveMu guards the map on its own: the painter and a read operation both ask
	// about the same connection, and a.mu is the frame's while it draws.
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	if a.liveTrackd == nil {
		a.liveTrackd = make(map[string]*liveTrack)
	}
	frames := a.Rows.Len()
	t := a.liveTrackd[id]
	if t == nil {
		t = &liveTrack{frames: frames, at: now}
		a.liveTrackd[id] = t
	}
	moved := frames != t.frames
	if moved {
		t.frames, t.at = frames, now
	}
	// Reduced motion (S14.9) stops the pulse whatever the frames are doing: an
	// animation is motion, and a window that ignores the setting is a window that
	// ignores the operator. It is checked before the frames are considered, or a
	// moving ledger would answer true on the way past it.
	if a.reduceMotion {
		return false
	}
	return moved || now.Sub(t.at) < liveQuiet
}

// pulsePhase is the live dot's breathing, made once with the window: a loop
// made inside a row would restart every time the row is rebuilt.
func (a *App) pulsePhase() *u.Animated {
	if a.pulse == nil {
		a.pulse = u.Loop(pulseCycle, u.EaseInOut)
	}
	return a.pulse
}

// liveDot is the pulse on the link row (S14.7–9). The id goes on the dot itself:
// the step asks whether that one is animating, not whether the row has one.
//
// It is remade on the frame counter, not once with the row: "quiet for three
// seconds" is a fact about time, and a dot built once would keep the answer of
// the moment the rail was last rebuilt.
func (a *App) liveDot(p palette, l i18n.Lang, id string) {
	u.DynamicOn(func() int { return a.tick.Get() }, func(int) {
		// The desktop's setting is read here, per frame: a preference is a
		// value, not a signal, and the row outlives the frame that made it.
		// Untracked on purpose: there is nothing to subscribe to.
		a.reduceMotion = u.Untrack(func() bool {
			return u.Current().Preferences().ReduceMotion
		})
		live := a.liveAt(id, u.Current().Now())
		dot := u.Row().Style(
			s.Width(liveDotSize), s.Height(liveDotSize), s.NoShrink(true),
			s.Radius(liveDotSize/2),
			s.Background(liveInk(p, live)),
		)
		dot.Label(ObsSidebarConnLive)
		if live {
			dot.Tooltip(i18n.T(l, i18n.InstancesColState))
			// The pulse itself: the dot breathes while frames are moving. Live
			// opacity paints without a binding or a layout, and the loop is
			// skipped entirely when the desktop asks for less motion (S14.9).
			if !a.reduceMotion {
				dot.Style(u.LiveOpacity(func() float32 { return 0.45 + 0.55*a.pulsePhase().Get() }))
			}
		}
	})
}

// liveInk is the dot's colour: the success ink while frames are moving, the
// muted one when they have stopped.
func liveInk(p palette, live bool) s.Color {
	if live {
		return p.Success
	}
	return p.TextMuted
}
