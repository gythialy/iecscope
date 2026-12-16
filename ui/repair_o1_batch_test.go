package ui

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// accept26 O1: once a recording stopped, the record toggle carried the whole
// closing line (a frame count and the directory it wrote), 551pt wide on the
// real machine, and the NoShrink button pushed 断开 to x=1586.9 in a 1440
// window — outside the frame, so the press meant for it landed on the status
// line. What a Tester can prove is the geometry the press needs (the row's
// arithmetic and the trailing action inside the window, clickable at its
// middle); that the glyphs read as "…" on the bar and that a physical press
// arrives is the real-machine gate: /tmp/iecscope-p0-fix4/.

// o1DoneLine is the line the real machine wrote: the count, then the whole
// path of the recording directory. It is the string that made the button 551pt.
const o1DoneLine = "Recorded 10 frames · /Users/gythialy/iecscope-recordings/rec-20261216-184053"

// o1Connected is a window on a live link with a finished recording's line on
// the toggle: the state accept26 found the strip overflowing in.
func o1Connected(t *testing.T, width, height float32) (*App, *u.Tester) {
	t.Helper()
	a := s2App(t, s2Station(t))
	tt := u.NewTester(a.View, width, height)
	tt.Frame()
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click %s: %v\n%s", i18n.T(i18n.Default, i18n.ActionConnect), err, strings.Join(tt.Texts(), "\n"))
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		st, _ := a.link().State()
		return st == session.Ready
	})
	// The stop's line, planted the way the recorder's goroutine writes it.
	edit(a, func() { a.recDone = o1DoneLine })
	tt.Frame()
	tt.Frame()
	return a, tt
}

// TestRecordDoneLineKeepsDisconnectInsideTheWindow is O1 at 1440: the closing
// line stays on the toggle (S18.1 reads it there, whole), the toggle is held to
// recordDoneWidth, and 断开 stays inside the frame where a press reaches it.
func TestRecordDoneLineKeepsDisconnectInsideTheWindow(t *testing.T) {
	a, tt := o1Connected(t, 1440, 900)

	// S18.1 still reads the whole line off the toggle: the cap is on the button's
	// width, not on what it announces.
	info, ok := accessByDescription(t, tt, ObsRecordingStatus)
	if !ok {
		t.Fatalf("no element announces %s:\n%s", ObsRecordingStatus, strings.Join(tt.Texts(), "\n"))
	}
	if info.Name != o1DoneLine {
		t.Fatalf("%s reads %q, want the whole closing line %q", ObsRecordingStatus, info.Name, o1DoneLine)
	}

	// The toggle keeps the width the row can give it, not the width its words
	// ask for.
	done, ok := tt.Find(o1DoneLine)
	if !ok {
		t.Fatalf("the closing line is not on the bar:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if done.W > recordDoneWidth {
		t.Fatalf("the record toggle is %v wide with the closing line on it, want at most %v: an unbounded label is what pushed 断开 out of the window",
			done.W, recordDoneWidth)
	}
	if done.X+done.W > 1440 {
		t.Fatalf("the record toggle reaches %v, past the 1440 window", done.X+done.W)
	}
	t.Logf("record toggle with the closing line: x=%v w=%v (right=%v)", done.X, done.W, done.X+done.W)

	// 断开 is the assertion: inside the window, and reachable — Click goes
	// through the Tester's own reachability rule, which refuses a target whose
	// middle is outside the frame.
	disconnect := i18n.T(i18n.Default, i18n.ActionDisconnect)
	rect, ok := tt.Find(disconnect)
	if !ok {
		t.Fatalf("no %s on the bar:\n%s", disconnect, strings.Join(tt.Texts(), "\n"))
	}
	t.Logf("%s: x=%v w=%v right=%v (window 1440)", disconnect, rect.X, rect.W, rect.X+rect.W)
	if rect.X+rect.W > 1440 {
		t.Fatalf("%s reaches %v in a 1440 window, want x+width ≤ 1440: the trailing action is outside the frame and a press cannot reach it",
			disconnect, rect.X+rect.W)
	}
	if err := tt.Click(disconnect); err != nil {
		t.Fatalf("click %s: %v", disconnect, err)
	}
	// And the press it takes: the link goes down. A press that landed on the
	// status line instead would start a second recording.
	waitFrame(t, tt, "the link to drop", func() bool {
		st, _ := a.link().State()
		return st == session.Closed || st == session.Idle
	})
	if rec := state(a, func() func() any {
		if a.rec != nil {
			return func() any { return a.rec.Frames() }
		}
		return nil
	}); rec != nil {
		t.Fatal("the press meant for 断开 started a recording instead: the status line took it")
	}
}

// TestRecordDoneLineFitsAtOverflowFloor is the same row where it is tightest,
// the wide form's floor (overflowAt): the closing line must not push 断开 out
// there either.
func TestRecordDoneLineFitsAtOverflowFloor(t *testing.T) {
	_, tt := o1Connected(t, overflowAt, 900)

	done, ok := tt.Find(o1DoneLine)
	if !ok {
		t.Fatalf("the closing line is not on the bar:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if done.W > recordDoneWidth {
		t.Fatalf("the record toggle is %v wide at the overflow floor, want at most %v", done.W, recordDoneWidth)
	}
	disconnect := i18n.T(i18n.Default, i18n.ActionDisconnect)
	rect, ok := tt.Find(disconnect)
	if !ok {
		t.Fatalf("no %s at the overflow floor:\n%s", disconnect, strings.Join(tt.Texts(), "\n"))
	}
	if rect.X+rect.W > overflowAt {
		t.Fatalf("%s reaches %v at the %v window, want x+width ≤ %v", disconnect, rect.X+rect.W, overflowAt, float32(overflowAt))
	}
	if err := tt.Click(disconnect); err != nil {
		t.Fatalf("click %s at the overflow floor: %v", disconnect, err)
	}
}
