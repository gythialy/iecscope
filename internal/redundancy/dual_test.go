package redundancy_test

// The acceptance of #16 is tested with two in-process outstations, one of which
// is killed deliberately: two apci listeners on ephemeral loopback ports, two
// station.Outstations behind them, the app's own redundant session in front. The
// ledger is the witness for which connection a frame came through, and the
// switchover log is the witness for what the group did and refused to do.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	gored "github.com/gythialy/g60870/redundancy"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/redundancy"
	"github.com/gythialy/iecscope/internal/session"
)

const (
	// testCA is the common address both stations answer.
	testCA uint16 = 1
	// ioaPoint is the single point each station serves.
	ioaPoint uint32 = 100
	// waitLimit bounds every wait: a loopback switchover takes milliseconds, so
	// the limit only turns a stuck condition into a diagnosis.
	waitLimit = 15 * time.Second
	// pollGrain re-checks a condition that no event announces.
	pollGrain = 5 * time.Millisecond
)

func fields() iec.FieldLengths { return profile.IEC104.Fields() }

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

// outstation is one in-process controlled station with a single point.
type outstation struct {
	addr string

	mu       sync.Mutex
	ln       *apci.Listener
	conns    []*apci.Conn
	killed   bool
	stations []*station.Outstation

	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// startStation brings one station up on an ephemeral loopback port.
func startStation(t *testing.T, ctx context.Context) *outstation {
	t.Helper()
	o := &outstation{}
	serveCtx, cancel := context.WithCancel(ctx)
	o.cancel = cancel

	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  fields(),
		Logger:  quiet(),
	}, func(c *apci.Conn) {
		o.wg.Add(1)
		defer o.wg.Done()

		st, err := station.NewOutstation(c, station.OutstationOptions{
			CA:      testCA,
			Profile: profile.IEC104,
			Fields:  fields(),
		})
		if err != nil {
			_ = c.Close()
			return
		}
		_ = st.Store().Add(station.Point{
			IOA: ioaPoint, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaPoint}, Group: 1,
		})

		o.mu.Lock()
		if o.killed {
			o.mu.Unlock()
			_ = c.Close()
			return
		}
		o.conns = append(o.conns, c)
		o.stations = append(o.stations, st)
		o.mu.Unlock()

		_ = st.Run(serveCtx)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on loopback port 0: %v", err)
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

// kill takes the station off the air the way a dead device does: the listener
// stops and every accepted connection is closed, so the master's plane sees the
// link drop rather than a silent peer.
func (o *outstation) kill() {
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

// harness is one app session: the ledger the redundant taps fill, plus the
// session that folds the objects out of them.
type harness struct {
	rows *ledger.Buffer
	sess *session.Session
}

func newHarness() *harness {
	rows := ledger.New(8192)
	return &harness{rows: rows, sess: session.New(rows)}
}

// paths counts the ledger rows per plane.
func (h *harness) paths() map[string]int {
	out := map[string]int{}
	for _, r := range h.rows.Snapshot() {
		out[r.Path]++
	}
	return out
}

// open starts the redundant session over two stations.
func (h *harness) open(t *testing.T, ctx context.Context, a, b *outstation, opts redundancy.Options) *redundancy.Dual {
	t.Helper()
	opts.Primary, opts.Secondary = a.addr, b.addr
	opts.CA = testCA
	opts.Profile = profile.IEC104
	opts.Tap = h.sess.TapOn
	opts.Logger = quiet()
	if opts.Window == 0 {
		opts.Window = redundancy.DefaultWindow
	}
	if opts.AntiFlap == 0 {
		opts.AntiFlap = 2 * time.Second
	}
	if opts.Tprobe == 0 {
		opts.Tprobe = 20 * time.Millisecond
	}
	// The failover below is driven by the link dropping, not by silence, so the
	// stale check is out of the way and the test cannot pass because of it.
	opts.Tstale = -1

	dual, err := redundancy.Open(ctx, opts)
	if err != nil {
		t.Fatalf("open the redundant session on %s + %s: %v", a.addr, b.addr, err)
	}
	t.Cleanup(func() { _ = dual.Close(context.WithoutCancel(ctx)) })
	return dual
}

// waitFor blocks until cond reports true, then returns. A timeout fails the
// test with the condition and the current state in the message.
func waitFor(t *testing.T, what string, state func() string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %s waiting for %s; state: %s", waitLimit, what, state())
		}
		time.Sleep(pollGrain)
	}
}

// lastSwitch returns the newest entry of the switchover log.
func lastSwitch(t *testing.T, d *redundancy.Dual) redundancy.Switch {
	t.Helper()
	all := d.Switches()
	if len(all) == 0 {
		t.Fatal("the switchover log is empty")
	}
	return all[len(all)-1]
}

// lastCompleted returns the newest completed switchover. A kill produces more
// than one request — the link drop itself, and whatever the master had in flight
// on the plane that died — so the log can hold a suppressed entry after the
// switch that succeeded.
func lastCompleted(t *testing.T, d *redundancy.Dual) redundancy.Switch {
	t.Helper()
	all := d.Switches()
	for i := len(all) - 1; i >= 0; i-- {
		if all[i].OK && !all[i].Suppressed {
			return all[i]
		}
	}
	t.Fatalf("the switchover log holds no completed switchover: %v", all)
	return redundancy.Switch{}
}

// TestFailoverMarksTheConnectionAndResumesTraffic is the acceptance of #16: the
// active plane is killed, the standby takes over inside the configured window,
// the ledger names the connection each frame came through, and data flows again.
func TestFailoverMarksTheConnectionAndResumesTraffic(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()

	a := startStation(t, ctx)
	b := startStation(t, ctx)
	h := newHarness()
	dual := h.open(t, ctx, a, b, redundancy.Options{Window: 20 * time.Second})

	// 1. The preferred plane is active and its frames are in the ledger, tagged
	// with the plane they came through.
	waitFor(t, "plane A to carry the session", func() string {
		st := dual.Status()
		return fmt.Sprintf("phase %s, active %q, switches %d", st.Phase, st.Active, st.Switches)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneA
	})
	waitFor(t, "the ledger to hold plane A frames", func() string {
		return fmt.Sprintf("%v", h.paths())
	}, func() bool { return h.paths()[redundancy.PlaneA] > 0 })
	if got := h.paths()[""]; got != 0 {
		t.Fatalf("%d ledger rows carry no plane; every frame of a redundant session came through one", got)
	}

	// 2. Kill the active station. This is a link failure, not a silence.
	start := time.Now()
	a.kill()

	// 3. The standby takes over: within the configured window, and the log says
	// which criterion fired and how long it took.
	waitFor(t, "the standby to take the session", func() string {
		st := dual.Status()
		return fmt.Sprintf("phase %s, active %q, switches %d, err %v", st.Phase, st.Active, st.Switches, st.Err)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneB
	})
	took := time.Since(start)
	st := dual.Status()
	if st.Switches != 1 {
		t.Fatalf("the group recorded %d switchovers, want 1", st.Switches)
	}
	if st.Violations != 0 {
		t.Fatalf("%d switchovers took longer than the %s window", st.Violations, st.Window)
	}
	sw := lastCompleted(t, dual)
	if !sw.OK || sw.Suppressed {
		t.Fatalf("the newest log entry is not a completed switchover: %+v", sw)
	}
	if sw.From != redundancy.PlaneA || sw.To != redundancy.PlaneB {
		t.Fatalf("the switchover went %q→%q, want A→B", sw.From, sw.To)
	}
	if sw.Reason != gored.ReasonSendFailure && sw.Reason != gored.ReasonProbeFailures {
		t.Fatalf("the switchover reason is %q, want a link-failure criterion", sw.Reason)
	}
	if sw.Duration <= 0 {
		t.Fatalf("the switchover duration is %s", sw.Duration)
	}
	if sw.Duration > st.Window {
		t.Fatalf("the switchover took %s, past the %s window", sw.Duration, st.Window)
	}
	if took > st.Window*2 {
		t.Fatalf("the session observed the switchover only after %s", took)
	}

	// 4. Data flows again, through the other connection, and the ledger says so.
	before := h.paths()[redundancy.PlaneB]
	if err := dual.Master().Interrogate(ctx, station.QOIStation); err != nil {
		t.Fatalf("interrogation over the standby: %v", err)
	}
	waitFor(t, "plane B frames in the ledger", func() string {
		return fmt.Sprintf("paths %v", h.paths())
	}, func() bool { return h.paths()[redundancy.PlaneB] > before })
	if got := h.paths()[redundancy.PlaneB]; got < 2 {
		t.Fatalf("the standby carried %d frames, want the interrogation answer at least", got)
	}
	// The object table is filled by the same tap, so the point the standby
	// serves is visible as a master's data. The tap runs on the recorder
	// goroutine, so this is a wait, not an assertion on the instant.
	waitFor(t, "the standby's point in the object table", func() string {
		return fmt.Sprintf("objects %d, paths %v", h.sess.Objects().Len(), h.paths())
	}, func() bool { return h.sess.Objects().Len() > 0 })

	// 5. Anti-flap: a second switch inside the interval is not attempted and is
	// reported as suppressed.
	switchesBefore := dual.Status().Switches
	suppressedBefore := dual.Status().Suppressed
	err := dual.Force(ctx)
	if !errors.Is(err, redundancy.ErrSuppressed) {
		t.Fatalf("a forced switch inside the anti-flap interval = %v, want %v", err, redundancy.ErrSuppressed)
	}
	after := dual.Status()
	if after.Switches != switchesBefore {
		t.Fatalf("the suppressed switch was attempted anyway: switches %d → %d", switchesBefore, after.Switches)
	}
	if after.Suppressed <= suppressedBefore {
		t.Fatalf("the suppressed switch was not counted: %d → %d", suppressedBefore, after.Suppressed)
	}
	last := lastSwitch(t, dual)
	if !last.Suppressed {
		t.Fatalf("the newest log entry is not the suppressed switch: %+v", last)
	}
	if after.Active != redundancy.PlaneB {
		t.Fatalf("the suppressed switch moved the session to %q", after.Active)
	}
}

// TestRepeatedSwitchesAreCapped is F7.1's flapping half: switching repeatedly
// must not produce more than three switchovers per minute. With a two-second
// anti-flap interval every attempt inside it is refused, so the count stays put.
func TestRepeatedSwitchesAreCapped(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()

	a := startStation(t, ctx)
	b := startStation(t, ctx)
	h := newHarness()
	dual := h.open(t, ctx, a, b, redundancy.Options{AntiFlap: 60 * time.Second})

	waitFor(t, "plane A to carry the session", func() string {
		st := dual.Status()
		return fmt.Sprintf("phase %s, active %q", st.Phase, st.Active)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneA
	})

	a.kill()
	waitFor(t, "the standby to take the session", func() string {
		return fmt.Sprintf("phase %s, active %q", dual.Status().Phase, dual.Status().Active)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneB
	})

	// Three more requests inside the interval: none of them may switch.
	for i := range 3 {
		if err := dual.Force(ctx); !errors.Is(err, redundancy.ErrSuppressed) {
			t.Fatalf("forced switch %d = %v, want a suppressed switchover", i+1, err)
		}
	}
	st := dual.Status()
	if st.Switches != 1 {
		t.Fatalf("the group performed %d switchovers in under a minute, want 1", st.Switches)
	}
	if st.Suppressed < 3 {
		t.Fatalf("the group counts %d suppressed switchovers, want 3", st.Suppressed)
	}
	// The log holds one record per refusal, so the pane can say what happened
	// instead of only that nothing happened.
	refusals := 0
	for _, sw := range dual.Switches() {
		if sw.Suppressed {
			refusals++
		}
	}
	if refusals < 3 {
		t.Fatalf("the switchover log holds %d refusals, want 3", refusals)
	}
}

// TestBothPlanesDownIsAnExplicitFailure is F7.1's negative path: when neither
// plane is usable the session says so, it does not pretend the data flow
// continues.
func TestBothPlanesDownIsAnExplicitFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()

	a := startStation(t, ctx)
	b := startStation(t, ctx)
	h := newHarness()
	dual := h.open(t, ctx, a, b, redundancy.Options{})

	waitFor(t, "plane A to carry the session", func() string {
		return fmt.Sprintf("phase %s, active %q", dual.Status().Phase, dual.Status().Active)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseActive && st.Active == redundancy.PlaneA
	})

	// Kill the standby first, so the failure of the active plane has nowhere to
	// go, then kill the active one.
	b.kill()
	// The group's own reader sees the standby's link close and marks it broken;
	// give it a moment before taking the active plane away.
	time.Sleep(100 * time.Millisecond)
	a.kill()

	waitFor(t, "the group to report both planes down", func() string {
		st := dual.Status()
		return fmt.Sprintf("phase %s, active %q, err %v", st.Phase, st.Active, st.Err)
	}, func() bool {
		st := dual.Status()
		return st.Phase == gored.PhaseDown && st.Active == ""
	})
	if err := dual.Master().Interrogate(ctx, station.QOIStation); err == nil {
		t.Fatal("an interrogation with both planes down reported success")
	}
	if st := dual.Status(); st.Err == nil {
		t.Fatal("the group is down but reports no reason")
	}
}
