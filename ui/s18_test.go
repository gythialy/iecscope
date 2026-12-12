package ui

// S18 (F2.9): a recording writes the frames the ledger carries, a replay
// plays them back through the same tap a live frame takes, and the command
// controls are refused while a replay holds the ledger.
//
// The recording is driven through the window's own toggle, so what lands on
// disk is what the append hook saw. The replay is driven through the files
// pane's controls, at a speed that empties the file before the assertion.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/record"
	"github.com/gythialy/iecscope/internal/session"
)

// s18Frame is one recorded frame: a decodable C_SC_NA_1, so the replay decodes
// it through the session's tap exactly as a live one would.
func s18Frame(seq uint64, at time.Time) ledger.Row {
	return ledger.Row{
		Seq: seq, At: at, Dir: ledger.Tx, Type: "C_SC_NA_1", CA: "1",
		IOA: "5001", Length: 16, Raw: cscna1(5001),
	}
}

// s18Meta is the header a recording of this app carries.
func s18Meta() capture.Metadata {
	return capture.Metadata{
		Proto:    "iec104",
		Profile:  "IEC 60870-5-104",
		LinkName: "127.0.0.1:2404",
		Fields:   iec.IEC104Fields(),
	}
}

// s18Record writes n frames through a recorder at dir and returns the file.
func s18Record(t *testing.T, dir string, n int) string {
	t.Helper()
	return s18RecordGap(t, dir, n, time.Second)
}

// s18RecordGap is s18Record with the gap between recorded frames chosen: the
// recorder stamps each record when it takes it, so the gap is a real wait
// here and the replay's pace is what the wait bought.
func s18RecordGap(t *testing.T, dir string, n int, gap time.Duration) string {
	t.Helper()
	rec, err := record.New(record.Options{Dir: dir, Metadata: s18Meta()})
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	base := time.Now()
	for i := 0; i < n; i++ {
		if i > 0 {
			time.Sleep(gap)
		}
		rec.RecordRow(s18Frame(uint64(i+1), base.Add(time.Duration(i)*gap)))
	}
	stats, err := rec.Stop()
	if err != nil {
		t.Fatalf("stop the recorder: %v", err)
	}
	if stats.Frames != uint64(n) || len(stats.Files) != 1 {
		t.Fatalf("recorded %+v, want %d frames in one file", stats, n)
	}
	return stats.Files[0]
}

// TestRecordingWritesCapture is S18.1: the window's record toggle writes the
// frames the ledger appends to a capture file, and stopping names the file
// and the count on Recording.Status.
func TestRecordingWritesCapture(t *testing.T) {
	// Its own manager and root: panelApp shares one for the whole process,
	// and a recording left open in it is a second window's second instance.
	mgr := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = mgr.Close() })
	a := New(ledger.New(256), session.New(ledger.New(256)), nil, mgr)
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	// The toggle reads the open link's parameters for the file header, and a
	// window with no instance has none: open a master the way the list does.
	inst, err := a.instances.Create(instance.Spec{
		Name: "RTU-1", Role: instance.Master, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: 2404, CA: 1,
	})
	if err != nil {
		t.Fatalf("create the master: %v", err)
	}
	a.mu.Lock()
	a.openID.Set(inst.ID)
	a.link().SetParams(session.DefaultParams())
	a.mu.Unlock()
	p := paletteFor(false)
	// The toggle writes under the home directory; point HOME at a temp dir so
	// the test proves the file landed without touching the real one.
	home := t.TempDir()
	t.Setenv("HOME", home)

	tt := settle(t, a, paneFrame(a, func() { a.recordAction(p, a.language()) }))
	label := i18n.T(i18n.Default, i18n.ActionRecord)
	if err := tt.Click(label); err != nil {
		t.Fatalf("click the record toggle %q: %v\n%s", label, err, strings.Join(tt.Texts(), "\n"))
	}
	if state(a, func() bool { return a.rec != nil }) != true {
		t.Fatal("the record toggle did not start a recording")
	}

	// Three frames through the ledger, the path a live frame takes.
	base := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		a.Rows.Append(s18Frame(uint64(i+1), base.Add(time.Duration(i)*time.Second)))
	}
	// The sink drains on its own goroutine, so the count lands a frame later
	// than the append did.
	waitUntil(t, "the recorder to accept the frames", func() bool {
		return state(a, func() uint64 {
			if a.rec == nil {
				return 0
			}
			return a.rec.Frames()
		}) == 3
	})
	// The label now counts what was written. The pane remakes on the frame
	// counter, so bump it the way a redraw from the sink path would.
	stopLabel := i18n.Tf(i18n.Default, i18n.ActionStopRecord, 3)
	edit(a, func() { a.bump() })
	tt.Frame()
	if !tt.HasText(stopLabel) {
		t.Fatalf("the toggle does not count the frames:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	if err := tt.Click(stopLabel); err != nil {
		t.Fatalf("click stop: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the recording to stop", func() bool {
		return state(a, func() string { return a.recDone }) != ""
	})
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsRecordingStatus)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsRecordingStatus, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsRecordingStatus, info.Bounds)
	}
	// The line names the count and the directory the file went into.
	done := state(a, func() string { return a.recDone })
	if !strings.Contains(info.Name, "3") || !strings.Contains(info.Name, "iecscope-recordings") {
		t.Fatalf("%s reads %q, want the frame count and the recording directory (line %q)", ObsRecordingStatus, info.Name, done)
	}
	if info.Name != done {
		t.Fatalf("%s reads %q, want the finished line %q", ObsRecordingStatus, info.Name, done)
	}

	// The file is really there, and replays to the same three frames.
	entries, err := os.ReadDir(filepath.Join(home, "iecscope-recordings"))
	if err != nil {
		t.Fatalf("read the recordings dir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("the recordings dir holds %d entries, want one recording", len(entries))
	}
	dir := filepath.Join(home, "iecscope-recordings", entries[0].Name())
	files, err := filepath.Glob(filepath.Join(dir, "*.cap"))
	if err != nil || len(files) != 1 {
		t.Fatalf("the recording holds %v files, want one .cap", files)
	}
	player, err := record.Open(record.PlayOptions{Path: dir})
	if err != nil {
		t.Fatalf("open the recording: %v", err)
	}
	defer func() { _ = player.Close() }()
	played, err := player.Run(t.Context(), sessionTap{sess: a.Sess})
	if err != nil {
		t.Fatalf("replay the recording: %v", err)
	}
	if played.Frames != 3 {
		t.Fatalf("the recording replays %d frames, want the 3 written", played.Frames)
	}
}

// TestReplayFrameCountMatches is S18.2: opening a recording and replaying it χ
// restores every frame to the ledger, and Replay.FrameCount names the count.
func TestReplayFrameCountMatches(t *testing.T) {
	// Its own ledger and session: panelApp gives the window one buffer and
	// the session another, and the replay taps into the session's.
	rows := ledger.New(256)
	a := New(rows, session.New(rows), nil, testManager())
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	p := paletteFor(false)
	path := s18Record(t, t.TempDir(), 5)

	a.panel.Set(panelFiles)
	tt := settle(t, a, a.View)

	edit(a, func() {
		a.replay.path = path
		a.replay.speed = "1000"
	})
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStart)); err != nil {
		t.Fatalf("click replay start: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	// The finish lands through the window queue, so the wait draws frames:
	// waitUntil alone would poll state the queue never gets to run.
	waitFrame(t, tt, "the replay to finish", func() bool {
		return state(a, func() bool { return a.replay.done && !a.replay.running() })
	})
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsReplayFrameCount)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsReplayFrameCount, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsReplayFrameCount, info.Bounds)
	}
	want := observableText(i18n.Default, ObsReplayFrameCount, uint64(5))
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsReplayFrameCount, info.Name, want)
	}
	// Every recorded frame reached the ledger: the replay is the path a live
	// frame takes, not a side channel.
	if got := a.Rows.Len(); got != 5 {
		t.Fatalf("the ledger holds %d rows, want the 5 replayed frames", got)
	}
	_ = p
}

// TestCommandRefusedDuringReplay is S18.3: while a replay holds the ledger,
// the command send control is disabled, and usable again once it ends.
func TestCommandRefusedDuringReplay(t *testing.T) {
	// A ready link first (Q3: send is gated on readiness as well as replay),
	// so the replay gate is distinguishable from the not-ready gate.
	addr := s2Station(t)
	a := s2App(t, addr)
	p := paletteFor(false)
	{
		tt0 := u.NewTester(a.View, 1440, 900)
		tt0.Frame()
		if err := tt0.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
			t.Fatalf("connect: %v", err)
		}
		waitFrame(t, tt0, "the link to become ready", func() bool {
			st, _ := a.link().State()
			return st == session.Ready
		})
	}
	// A slow replay: the recorder stamps each frame when it takes it, so a
	// half-second gap recorded at speed 1 holds the ledger for about four
	// seconds — long enough to assert inside, stopped before the test ends.
	path := s18RecordGap(t, t.TempDir(), 8, 500*time.Millisecond)

	edit(a, func() {
		a.replay.path = path
		a.replay.speed = "1"
	})

	// The send button's visible label is 发送, and its SBE neighbours are
	// gated too. The form opens with SBE on, so the pane carries 选择/执行
	// beside 发送; all three are the command controls the replay refuses.
	edit(a, func() { a.cmd.sbe = false })
	a.panel.Set(panelCommands)
	tt := settle(t, a, a.View)

	send := i18n.T(i18n.Default, i18n.ActionSend)
	// Drawn first, then the replay starts over it: the gate has to land on a
	// pane that already exists, which is the operator's case.
	info, ok := accessByRole(t, tt, u.RoleButton, send)
	if !ok {
		t.Fatalf("no send control named %q:\n%s", send, strings.Join(tt.Texts(), "\n"))
	}
	if info.Disabled {
		t.Fatalf("Command.Send starts disabled, want enabled before the replay")
	}

	a.startReplay()
	t.Cleanup(func() { a.stopReplay() })
	if !state(a, func() bool { return a.replay.running() }) {
		t.Fatalf("the replay did not start: %s", state(a, func() string { return a.replay.msg }))
	}
	// The button is remade by the pane key, and the framework binds input
	// state to an element drawn in the previous frame: draw until the
	// access tree carries the gate, as every other run does here. frame()
	// drains the window's queue first, so the redraw startReplay posted
	// lands before the frame that draws it.
	waitFrame(t, tt, "the send control to be disabled", func() bool {
		frame(a, tt)
		if !state(a, func() bool { return a.replay.running() }) {
			t.Fatalf("the replay stopped before the gate landed: %s", state(a, func() string { return a.replay.msg }))
		}
		in, ok := accessByRole(t, tt, u.RoleButton, send)
		return ok && in.Disabled
	})
	info, ok = accessByRole(t, tt, u.RoleButton, send)
	if !ok {
		t.Fatalf("no send control named %q:\n%s", send, strings.Join(tt.Texts(), "\n"))
	}
	if !info.Disabled {
		t.Fatalf("Command.Send is enabled during a replay, want disabled")
	}

	// Ending the replay hands the controls back. The stop lands through the
	// window queue, so this wait draws frames too.
	a.stopReplay()
	waitFrame(t, tt, "the replay to stop", func() bool {
		return !state(a, func() bool { return a.replay.running() })
	})
	waitFrame(t, tt, "the send control to be enabled again", func() bool {
		frame(a, tt)
		in, ok := accessByRole(t, tt, u.RoleButton, send)
		return ok && !in.Disabled
	})
	info, ok = accessByRole(t, tt, u.RoleButton, send)
	if !ok {
		t.Fatalf("no send control after the replay: %q", send)
	}
	if info.Disabled {
		t.Fatalf("Command.Send is still disabled after the replay ended")
	}
	_ = p
}
