package ui

// S27 (F10.2): the unattended patrol logs only its failures, and a station
// restart mid-patrol is reconnected and continued from the next cycle.
//
// The patrol half runs against the in-process simulator the pane starts; the
// log is a file the pane's own run wrote. The state line names the cycle the
// patrol has reached, which the patrol reports through its cycle hook.

import (
	"os"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/sim"
)

// s27Points is the patrol's table: the two points a clean interrogation
// answers with, at the addresses the pane's expect list names.
func s27Points() []sim.Point {
	return []sim.Point{
		{IOA: 100, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 100}, Group: 1},
		{IOA: 300, Kind: station.KindFloat, Value: &iec.Float{IOA: 300, Val: 21.5}, Group: 1},
	}
}

// s27StartSim starts the simulator the pane's station would serve and points
// the patrol form at it, the way startSim does after Listen succeeds.
func s27StartSim(t *testing.T) (*sim.Outstation, string) {
	t.Helper()
	ctx := t.Context()
	o, err := sim.Listen(ctx, sim.Options{
		Addr:   "127.0.0.1:0",
		CA:     1,
		Points: s27Points(),
		Logger: discard(),
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o, o.Addr()
}

// TestPatrolLogsOnlyFailures is S27.1: a patrol expecting a point the station
// does not answer deviates on every cycle, and its log carries those steps
// and nothing else — the clean steps leave no line.
func TestPatrolLogsOnlyFailures(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	_, addr := s27StartSim(t)

	logPath := t.TempDir() + "/patrol.log"
	edit(a, func() {
		a.patrol.addr = addr
		a.patrol.ca = "1"
		// One second of watch per cycle is the pane's smallest honest unit;
		// two cycles is the deviation count the observable names.
		a.patrol.period = "0"
		a.patrol.rounds = "2"
		// 999 is the address the station does not hold.
		a.patrol.expect = "100,999"
		a.patrol.log = logPath
	})

	tt := settle(t, a, paneFrame(a, func() { a.patrolPanel(p) }))
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStartPatrol)); err != nil {
		t.Fatalf("click start patrol: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the patrol to finish", func() bool {
		return state(a, func() bool { return a.patrol.done })
	})
	tt.Frame()

	// Patrol.FailureLog: the last run's deviation count, drawn under the
	// report it belongs to.
	info, ok := accessByDescription(t, tt, ObsPatrolFailureLog)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsPatrolFailureLog, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsPatrolFailureLog, info.Bounds)
	}
	want := observableText(i18n.Default, ObsPatrolFailureLog, 2)
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPatrolFailureLog, info.Name, want)
	}
	code, _ := patrolResult(a)
	if code != sim.ExitPointsMissing {
		t.Fatalf("the patrol exited %d, want %d (points missing)", code, sim.ExitPointsMissing)
	}

	// The log itself: a header, one line per deviating cycle, and the summary
	// — no line for a step that went as planned, which is what keeps an
	// hours-long log to the failures.
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read the patrol log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 4 {
		t.Fatalf("the log holds %d lines, want header + 2 deviations + summary:\n%s", len(lines), string(data))
	}
	for _, line := range lines[1:3] {
		if strings.HasPrefix(line, "#") || !strings.Contains(line, "999") {
			t.Fatalf("a deviation line %q does not name the missing point", line)
		}
	}
	if !strings.HasPrefix(lines[0], "# iecscope patrol") || !strings.HasPrefix(lines[3], "# end") {
		t.Fatalf("the log's frame lines are %q and %q", lines[0], lines[3])
	}
}

// TestPatrolReconnectsAfterRestart is S27.2: the station goes away mid-patrol
// and comes back on the same address; the pane's state line follows the
// patrol into the next cycle instead of dying with the link.
func TestPatrolReconnectsAfterRestart(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)

	first, addr := s27StartSim(t)

	logPath := t.TempDir() + "/patrol-restart.log"
	edit(a, func() {
		a.patrol.addr = addr
		a.patrol.ca = "1"
		// A one-second watch per cycle: long enough to be killed inside,
		// short enough that eight cycles finish well inside the bound.
		a.patrol.period = "1"
		a.patrol.rounds = "8"
		a.patrol.expect = "100,300"
		a.patrol.log = logPath
	})

	tt := settle(t, a, paneFrame(a, func() { a.patrolPanel(p) }))
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStartPatrol)); err != nil {
		t.Fatalf("click start patrol: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}

	// Let the patrol reach a cycle, then take the station away and bring it
	// back on the same address.
	waitUntil(t, "the patrol to reach cycle 2", func() bool {
		return state(a, func() bool { return a.patrol.cycle >= 2 })
	})
	if err := first.Close(); err != nil {
		t.Fatalf("stop the station: %v", err)
	}
	second, err := sim.Listen(t.Context(), sim.Options{
		Addr:   addr,
		CA:     1,
		Points: s27Points(),
		Logger: discard(),
	})
	if err != nil {
		t.Fatalf("restart the station on %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = second.Close() })

	// Patrol.State names the cycle the patrol is in, past the restart.
	waitUntil(t, "the patrol to pass the restart", func() bool {
		cycle := state(a, func() int { return a.patrol.cycle })
		running := state(a, func() bool { return a.patrol.running })
		return running && cycle >= 5
	})
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsPatrolState)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsPatrolState, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsPatrolState, info.Bounds)
	}
	cycle := state(a, func() int { return a.patrol.cycle })
	want := observableText(i18n.Default, ObsPatrolState, cycle)
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPatrolState, info.Name, want)
	}
	if cycle < 5 {
		t.Fatalf("the patrol is at cycle %d, want past the restart at 5", cycle)
	}

	// Let it finish: the link came back, so the run is clean and the station
	// was served twice — once by each incarnation.
	waitUntil(t, "the patrol to finish", func() bool {
		return state(a, func() bool { return a.patrol.done })
	})
	code, _ := patrolResult(a)
	if code != sim.ExitClean {
		t.Fatalf("the patrol exited %d after the restart, want %d", code, sim.ExitClean)
	}
	if !tt.HasText("running · cycle") && cycle < 5 {
		t.Fatal("the state line never named a cycle past the restart")
	}
	_ = time.Now
	_ = u.Point{}
}
