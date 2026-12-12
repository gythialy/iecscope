package ui

// S20 of docs/design/contract.json: the clock drawer writes the station clock
// and reads it back (F4.3).
//
// The station is internal/sim's, with a virtual clock injected: a three-minute
// offset is a value the test sets, never a wait it sleeps through, and the
// convergence S20.1 asks for is measured after one or two C_CS_NA_1 exchanges.

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// virtualClock is the station's clock: a value a test moves, never the wall
// clock. Set is the write an accepting station performs through its Setter.
type virtualClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *virtualClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *virtualClock) Set(t time.Time) error {
	c.mu.Lock()
	c.now = t
	c.mu.Unlock()
	return nil
}

// s20App starts a simulated station with an injected clock, connects the
// window's session to it, and puts the window on its workspace. The station's
// clock policy is the caller's: accepting for the write, recording for the read.
func s20App(t *testing.T, mode station.ClockMode) (*App, *sim.Outstation, *virtualClock) {
	t.Helper()
	vc := &virtualClock{now: time.Now()}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	o, err := sim.Listen(ctx, sim.Options{
		Addr: "127.0.0.1:0",
		CA:   1,
		Points: []sim.Point{{
			IOA: 1001, Kind: station.KindSingle,
			Value: &iec.SinglePoint{IOA: 1001, Val: true}, Group: 1,
		}},
		// The station's own clock is the virtual one; a request is judged
		// against it, and an accepting station writes it through Setter.
		Clock: station.ClockOptions{Mode: mode, Now: vc.Now, Setter: vc},
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })

	rows := ledger.New(256)
	sess := session.New(rows)
	p := session.DefaultParams()
	p.Addr = o.Addr()
	sess.SetParams(p)
	// The link outlives the handshake: the context is kept until the test is
	// over, because cancelling it would cancel the master the session runs.
	connectCtx, connectCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := sess.Connect(connectCtx, p); err != nil {
		connectCancel()
		t.Fatalf("connect to the station: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })
	t.Cleanup(connectCancel)

	app := New(rows, sess, nil, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	// The drawer reads the station this window runs to say what its clock is.
	app.sim = o
	return app, o, vc
}

// openClockDrawer presses the toolbar's clock action and fails when the drawer
// does not come up.
func openClockDrawer(t *testing.T, tt *u.Tester) {
	t.Helper()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClockSync)); err != nil {
		t.Fatalf("clock action: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
}

// TestClockSyncConverges is S20.1: a station whose clock is three minutes off
// is written to, and the deviation converges to 500 ms or less within two
// C_CS_NA_1 rounds. ClockSync.Result is the line that reads it.
func TestClockSyncConverges(t *testing.T) {
	app, _, vc := s20App(t, station.ClockAccept)
	// The offset the step is about. It is put back after Connect, whose own
	// start-up clock step already synchronised the station once.
	if err := vc.Set(time.Now().Add(-3 * time.Minute)); err != nil {
		t.Fatalf("set station clock: %v", err)
	}

	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openClockDrawer(t, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClockWrite)); err != nil {
		t.Fatalf("同步: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the clock synchronisation to settle", func() bool {
		return state(app, func() bool { return app.clock.syncLine != "" }) && !app.busyNow()
	})
	tt.Frame()

	rounds := state(app, func() int { return app.clock.rounds })
	dev := state(app, func() time.Duration { return app.clock.syncDev })
	// A three-minute offset cannot be inside 500 ms after one echo, so the
	// loop has to have used its second round, and may not use a third.
	if rounds != clockRounds {
		t.Fatalf("the synchronisation took %d rounds, want %d (line %q)",
			rounds, clockRounds, state(app, func() string { return app.clock.syncLine }))
	}
	// The contract's comparator: the deviation is at most 500 ms.
	if absDuration(dev) > clockSlack {
		t.Fatalf("the deviation settled at %v, want ≤ %v", dev, clockSlack)
	}
	// Converged means the station's clock moved to ours, not that a line says so.
	if off := absDuration(time.Until(vc.Now())); off > clockSlack {
		t.Fatalf("the station clock is still %v off after synchronising", off)
	}
	// And the drawn line is the observable, with the number the comparator reads.
	want := observableText(i18n.Default, ObsClockSyncResult, dev.Milliseconds())
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestClockReadShowsDeviation is S20.2: a read puts the station's time and its
// distance from this machine's clock on the drawer. ClockRead.Result is the
// line, and the station here only records, so the three-minute offset survives
// the read.
func TestClockReadShowsDeviation(t *testing.T) {
	app, _, vc := s20App(t, station.ClockRecord)
	stationAt := time.Now().Add(-3 * time.Minute).Truncate(time.Millisecond)
	if err := vc.Set(stationAt); err != nil {
		t.Fatalf("set station clock: %v", err)
	}

	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openClockDrawer(t, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionClockRead)); err != nil {
		t.Fatalf("读取时钟: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the clock read to settle", func() bool {
		return state(app, func() bool { return app.clock.readLine != "" }) && !app.busyNow()
	})
	tt.Frame()

	gotStation := state(app, func() time.Time { return app.clock.station })
	dev := state(app, func() time.Duration { return app.clock.dev })
	// The station's own time, exactly as injected.
	if !gotStation.Equal(stationAt) {
		t.Fatalf("the drawer says the station is at %v, want %v (line %q)",
			gotStation, stationAt, state(app, func() string { return app.clock.readLine }))
	}
	// The deviation is the injected offset: three minutes, plus the moment
	// between setting the clock and sending the request.
	if off := absDuration(dev - 3*time.Minute); off > 2*time.Second {
		t.Fatalf("the deviation is %v, want about 3m", dev)
	}
	// The drawn line carries both halves, and it is the observable's text.
	want := observableText(i18n.Default, ObsClockReadResult, clockStamp(stationAt), dev.Milliseconds())
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}
