package ui

// P0 收口批 3: the toolbar's 连接 button ate the physical click on the real
// machine while every neighbour in the same row answered — the strip's four
// actions were remade on the frame counter, so the node a press landed on was
// replaced before the press was released and the engine dropped the click
// (mygo pointerUp: flagRemoved, the same cause as the Commands pane's fold
// button, cmdPaneKey).
//
// What a Tester can prove is the mechanism's premise, not the arrival: the
// keys must hold still while only the frame counter moves, and must move when
// the state they draw moves (so nothing freezes on the old state). Whether a
// physical press survives is only observable on a real pointer — that gate is
// the real machine, and these assertions do not stand in for it.
//
//	real machine gate: /tmp/iecscope-p0-fix3/ (screenshots + AX dumps).

import (
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// TestStripKeysHoldStillUntilTheStateMoves is the mechanism the 连接 press needs:
// frames alone must not change either key, and a link coming up must change
// both — and must show up in the tree, so a strip that stopped remaking itself
// would still be a strip that says 断开 once the link is live.
func TestStripKeysHoldStillUntilTheStateMoves(t *testing.T) {
	a := s2App(t, s2Station(t))
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	tt.Frame()

	actions := func() string { return state(a, func() string { return a.stripActionsKey() }) }
	overflow := func() string { return state(a, func() string { return a.stripOverflowKey() }) }

	actionsBefore, overflowBefore := actions(), overflow()
	tickBefore := state(a, func() int { return a.tick.Peek() })

	// Five idle frames, the counter moving the whole time: every frame a strict
	// strip would have remade the four buttons on, and the key must not budge —
	// a key that moved here is a button a physical press cannot finish landing
	// on.
	for i := 0; i < 5; i++ {
		tt.Frame()
	}
	if got := state(a, func() int { return a.tick.Peek() }); got == tickBefore {
		t.Fatalf("the frame counter stayed at %d, so the frames proved nothing", got)
	}
	if got := actions(); got != actionsBefore {
		t.Fatalf("stripActionsKey = %q after five idle frames, want %q: the strip is remade on the frame counter again, which is what ate the 连接 press",
			got, actionsBefore)
	}
	if got := overflow(); got != overflowBefore {
		t.Fatalf("stripOverflowKey = %q after five idle frames, want %q: the overflow anchor is remade on the frame counter again",
			got, overflowBefore)
	}

	// The link comes up: the key moves, and so does what the bar draws. Without
	// this half the key could be a constant and the strip would keep 连接 on
	// screen on a live link — the freeze the frame counter used to be there to
	// prevent.
	connect := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(connect); err != nil {
		t.Fatalf("click %s: %v", connect, err)
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		st, _ := a.link().State()
		return st == session.Ready
	})
	if got := actions(); got == actionsBefore {
		t.Fatalf("stripActionsKey = %q is unchanged on a live link (was %q): 连接 must remake into 断开",
			got, actionsBefore)
	}
	if got := overflow(); got == overflowBefore {
		t.Fatalf("stripOverflowKey = %q is unchanged on a live link (was %q)", got, overflowBefore)
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.ActionDisconnect)) {
		t.Fatalf("a live link drew no %s: the strip was not remade (or rebuilt without the state)",
			i18n.T(i18n.Default, i18n.ActionDisconnect))
	}

	// The record toggle's label is in the key too: the closing line a stop
	// writes remakes the strip, so 停止记录 (n) / the saved-to line are never a
	// label frozen at whatever the strip was built with.
	live := actions()
	edit(a, func() { a.recDone = "saved 12 frames" })
	if got := actions(); got == live {
		t.Fatalf("stripActionsKey = %q ignored the record label moving", got)
	}
}
