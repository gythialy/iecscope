package ui

// S25 (F7.1): dual-link redundancy from the pane — killing the active plane
// hands the session to the standby inside the window, and losing both planes
// is an explicit failure rather than a silent stall.
//
// The far ends are two real g60870 outstations on ephemeral loopback ports,
// killed the way a dead device dies: listener closed, accepted connections
// closed. The pane opens the dual session the way an operator does, and the
// status line is read off the access tree.

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	gored "github.com/gythialy/g60870/redundancy"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/redundancy"
	"github.com/gythialy/iecscope/internal/session"
)

// s25Station is one plane: an in-process outstation that can be killed the
// way a dead device dies.
type s25Station struct {
	addr string

	mu     sync.Mutex
	ln     *apci.Listener
	conns  []*apci.Conn
	killed bool
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// s25StartStation brings one plane up on an ephemeral loopback port.
func s25StartStation(t *testing.T) *s25Station {
	t.Helper()
	o := &s25Station{}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel

	serveCtx, stopServe := context.WithCancel(ctx)
	_ = stopServe
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		Logger:  slog.New(slog.DiscardHandler),
	}, func(c *apci.Conn) {
		o.wg.Add(1)
		defer o.wg.Done()

		st, stErr := station.NewOutstation(c, station.OutstationOptions{
			CA:      1,
			Profile: profile.IEC104,
			Fields:  profile.IEC104.Fields(),
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		_ = st.Store().Add(station.Point{
			IOA: 100, Kind: station.KindSingle,
			Value: &iec.SinglePoint{IOA: 100}, Group: 1,
		})

		o.mu.Lock()
		if o.killed {
			o.mu.Unlock()
			_ = c.Close()
			return
		}
		o.conns = append(o.conns, c)
		o.mu.Unlock()

		_ = st.Run(serveCtx)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen: %v", err)
	}
	o.addr = ln.Addr().String()
	o.mu.Lock()
	o.ln = ln
	o.mu.Unlock()

	t.Cleanup(func() {
		cancel()
		o.kill()
		o.wg.Wait()
	})
	return o
}

// kill takes the plane off the air: listener stopped, connections closed, so
// the group's plane sees the link drop rather than a silent peer.
func (o *s25Station) kill() {
	o.mu.Lock()
	o.killed = true
	ln := o.ln
	conns := append([]*apci.Conn(nil), o.conns...)
	o.mu.Unlock()

	if ln != nil {
		_ = ln.Close()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	if o.cancel != nil {
		o.cancel()
	}
}

// s25App opens the redundancy pane against two planes and opens the dual
// session from it, the way an operator does.
func s25App(t *testing.T) (*App, *u.Tester, *s25Station, *s25Station) {
	t.Helper()
	primary := s25StartStation(t)
	secondary := s25StartStation(t)

	rows := ledger.New(8192)
	sess := session.New(rows)
	sess.SetParams(session.DefaultParams())
	app := New(rows, sess, nil, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	app.panel.Set(panelRedundancy)

	edit(app, func() {
		app.red.primary = primary.addr
		app.red.secondary = secondary.addr
		app.red.ca = "1"
		app.red.window = "20"
		app.red.antiFlap = "2"
	})

	tt := settle(t, app, app.View)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionOpenDual)); err != nil {
		t.Fatalf("click open dual: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitUntil(t, "the dual session to open", func() bool {
		return state(app, func() bool { return app.dual != nil })
	})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = app.Sess.Disconnect(ctx)
	})
	return app, tt, primary, secondary
}

// s25Dual reads the open dual group under the window lock.
func s25Dual(a *App) *redundancy.Dual {
	return state(a, func() *redundancy.Dual { return a.dual })
}

// s25WaitDual waits until cond holds on the group's status.
func s25WaitDual(t *testing.T, a *App, what string, cond func(redundancy.Status) bool) redundancy.Status {
	t.Helper()
	var st redundancy.Status
	waitUntil(t, what, func() bool {
		d := s25Dual(a)
		if d == nil {
			return false
		}
		st = d.Status()
		return cond(st)
	})
	return st
}

// TestStandbyTakesOver is S25.1: killing the active plane hands the session
// to the standby inside the window, and Redundancy.Active names the plane,
// the reason, and how long it took.
func TestStandbyTakesOver(t *testing.T) {
	a, tt, primary, _ := s25App(t)

	st := s25WaitDual(t, a, "plane A to carry the session", func(st redundancy.Status) bool {
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneA
	})
	_ = st

	start := time.Now()
	primary.kill()

	st = s25WaitDual(t, a, "the standby to take the session", func(st redundancy.Status) bool {
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneB
	})
	if took := time.Since(start); took > st.Window*2 {
		t.Fatalf("the session observed the switchover only after %s, past twice the %s window", took, st.Window)
	}
	if st.Switches != 1 {
		t.Fatalf("the group recorded %d switchovers, want 1", st.Switches)
	}
	if st.Violations != 0 {
		t.Fatalf("%d switchovers took longer than the %s window", st.Violations, st.Window)
	}

	// The newest completed switch is the one the line reports.
	var sw redundancy.Switch
	for i := len(s25Dual(a).Switches()) - 1; i >= 0; i-- {
		entry := s25Dual(a).Switches()[i]
		if entry.OK && !entry.Suppressed {
			sw = entry
			break
		}
	}
	if sw.From != redundancy.PlaneA || sw.To != redundancy.PlaneB {
		t.Fatalf("the switchover went %q→%q, want A→B", sw.From, sw.To)
	}
	if sw.Duration <= 0 || sw.Duration > st.Window {
		t.Fatalf("the switchover took %s, want inside the %s window", sw.Duration, st.Window)
	}

	frame(a, tt)
	info, ok := accessByDescription(t, tt, ObsRedundancyActive)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsRedundancyActive, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsRedundancyActive, info.Bounds)
	}
	want := redActiveLine(i18n.Default, st, s25Dual(a).Switches())
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsRedundancyActive, info.Name, want)
	}
	// The line names the standby plane, the reason that fired, and the time
	// it took — the three things the step asks for.
	for _, part := range []string{"B", sw.Reason.String(), fmt.Sprintf("%.1f s", sw.Duration.Seconds())} {
		if !strings.Contains(info.Name, part) {
			t.Fatalf("%s reads %q, want it to name %q", ObsRedundancyActive, info.Name, part)
		}
	}
	if !strings.Contains(info.Name, "active plane") && !strings.Contains(info.Name, "在运") {
		t.Fatalf("%s reads %q, want the active-plane wording", ObsRedundancyActive, info.Name)
	}
}

// TestBothPlanesDownFails is S25.2: with both planes down the pane's overall
// line is the both-down verdict, and the session says so rather than
// pretending traffic continues.
func TestBothPlanesDownFails(t *testing.T) {
	a, tt, primary, secondary := s25App(t)

	s25WaitDual(t, a, "plane A to carry the session", func(st redundancy.Status) bool {
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneA
	})

	// Kill the standby first, so the active plane's failure has nowhere to
	// go, then kill the active one.
	secondary.kill()
	// The group's reader sees the standby's link close a moment later.
	time.Sleep(100 * time.Millisecond)
	primary.kill()

	st := s25WaitDual(t, a, "the group to report both planes down", func(st redundancy.Status) bool {
		return st.Phase == gored.PhaseDown && st.Active == ""
	})
	if st.Err == nil {
		t.Fatal("the group is down but reports no reason")
	}

	frame(a, tt)
	info, ok := accessByDescription(t, tt, ObsRedundancyOverall)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsRedundancyOverall, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsRedundancyOverall, info.Bounds)
	}
	if want := i18n.T(i18n.Default, i18n.RedBothDown); info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsRedundancyOverall, info.Name, want)
	}
	// The active line agrees: with no plane live it is the same verdict.
	active, ok := accessByDescription(t, tt, ObsRedundancyActive)
	if !ok {
		t.Fatalf("no active line announced %s", ObsRedundancyActive)
	}
	if active.Name != info.Name {
		t.Fatalf("the active line reads %q, want the overall verdict %q", active.Name, info.Name)
	}
}
