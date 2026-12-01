// Package redundancy is F7.1: a session over two connections, with the active
// link, the switch reason and the switch duration on display.
//
// The switching itself is g60870's: two planes are wrapped by
// g60870/redundancy, whose group supervisor promotes the standby when the
// active plane fails, freezes the outbound queue during the switch, and refuses
// a second switch inside the anti-flap interval (TminGap). This package adds
// the observation points the feature asks for and nothing else:
//
//   - every frame is tapped per plane, so the ledger says which connection it
//     came through instead of presenting two links as one;
//   - every transition the group publishes becomes a record with its reason and
//     duration, which is what the pane lists;
//   - a switchover that took longer than the configured window, or one the
//     anti-flap interval suppressed, is counted rather than hidden.
//
// The session is TCP: the two planes are plain 104 links. TLS and the 101
// carrier are outside this layer.
package redundancy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	gored "github.com/gythialy/g60870/redundancy"
	"github.com/gythialy/g60870/sdk"
)

// DefaultWindow is the switchover window F7.1 states: the standby takes over
// within 20 s of the active plane dropping.
const DefaultWindow = 20 * time.Second

// Plane names the two connections. They are the labels the ledger column and the
// pane show.
const (
	PlaneA = "A"
	PlaneB = "B"
)

// Errors this package reports.
var (
	// ErrNoAddresses reports a session without both endpoints.
	ErrNoAddresses = errors.New("redundancy: two addresses are required")
	// ErrNotRedundant reports an operation on a link that is not a dual group.
	ErrNotRedundant = errors.New("redundancy: the link is not a redundant group")
	// ErrSuppressed reports a switchover the anti-flap interval refused. The
	// switch was not attempted, and the reason says how long the interval is.
	ErrSuppressed = errors.New("redundancy: switchover suppressed by the anti-flap interval")
)

// Options configures a dual-plane session.
type Options struct {
	// Primary and Secondary are the two outstations, host:port. The primary is
	// the preferred plane.
	Primary   string
	Secondary string
	// CA is the common address both stations answer.
	CA uint16
	// Profile is the link profile. Zero means profile.IEC104.
	Profile profile.Profile
	// Timeout bounds one request. Zero means the master default.
	Timeout time.Duration
	// Mode selects cold or warm standby handling. Zero is cold.
	Mode gored.StandbyMode
	// Window is the switchover window. Zero means DefaultWindow.
	Window time.Duration
	// AntiFlap is the minimum interval between two switchovers: the anti-flap
	// interval of F7.1. Zero means g60870's default.
	AntiFlap time.Duration
	// Failures is how many consecutive failure signals promote the standby.
	// Zero means g60870's default.
	Failures int
	// Tprobe is how often the group evaluates the criteria. Zero means
	// g60870's default.
	Tprobe time.Duration
	// Tstale is how long the active plane may stay silent. Zero means g60870's
	// default; a negative value disables the check.
	Tstale time.Duration
	// Tdwell is the minimum stay on a plane before switching back. Zero means
	// g60870's default.
	Tdwell time.Duration
	// Tap receives every frame with the plane it came through. The window wires
	// it to the ledger and the object table; a test wires it to an assertion.
	Tap func(plane string, e capture.Entry)
	// Logger receives protocol chatter. Nil discards it.
	Logger *slog.Logger
}

// Switch is one entry of the switchover log: a completed switchover, a
// suppressed one, or a failure the group reported.
type Switch struct {
	At time.Time
	// From and To name the planes; From is empty for the first activation.
	From string
	To   string
	// Reason is the criterion that fired, in g60870's own words.
	Reason gored.Reason
	// Duration is how long the switch took: from the failing criterion to the
	// new plane carrying traffic. Zero for a suppressed switch, which never
	// started.
	Duration time.Duration
	// Suppressed marks a switchover the anti-flap interval refused.
	Suppressed bool
	// OK is false for a transition that did not leave the group active.
	OK bool
	// Note carries the event name for the transitions that are not switches.
	Note string
}

// String renders one entry as the pane lists it.
func (s Switch) String() string {
	switch {
	case s.Suppressed:
		return fmt.Sprintf("%s · 已抑制 · %s · 防抖 %s", s.At.Format("15:04:05.000"), s.Reason, s.Note)
	case !s.OK:
		return fmt.Sprintf("%s · 失败 · %s · %s", s.At.Format("15:04:05.000"), s.Reason, s.Note)
	case s.From == "":
		return fmt.Sprintf("%s · 首连 %s · %s · %s", s.At.Format("15:04:05.000"), s.To, s.Reason, roundMs(s.Duration))
	default:
		return fmt.Sprintf("%s · %s→%s · %s · %s", s.At.Format("15:04:05.000"), s.From, s.To, s.Reason, roundMs(s.Duration))
	}
}

func roundMs(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d ms", d.Milliseconds())
}

// Status is a snapshot of the group, in the terms the pane shows it.
type Status struct {
	// Phase is the group's state machine phase.
	Phase gored.Phase
	// Active names the plane carrying traffic, empty when none is.
	Active string
	// Switches is how many switchovers completed.
	Switches int
	// Suppressed is how many switchovers the anti-flap interval refused.
	Suppressed int
	// Initialisations is how many times the group re-ran its hook.
	Initialisations int
	// LastSwitch is when the last switchover completed.
	LastSwitch time.Time
	// Err is the group's last fault, nil while it is healthy.
	Err error
	// Window is the configured switchover window.
	Window time.Duration
	// Violations is how many completed switchovers took longer than Window.
	Violations int
}

// Dual is one redundant session: two planes, one master over them, and the
// switchover log.
type Dual struct {
	opts   Options
	master *sdk.Master
	conn   link.Conn
	logger *slog.Logger

	mu          sync.Mutex
	recorders   []*capture.Recorder
	pending     time.Time // when the failing criterion fired
	pendingFrom string    // plane the switch leaves
	records     []Switch  // newest last
	violations  int       // switches past the window
	suppressed  int       // suppressed switches, from the log
	done        bool      // Close has run
}

// Open dials both planes, starts the group and returns the session ready to
// carry commands. The frames of each plane reach opts.Tap with the plane name.
func Open(ctx context.Context, opts Options) (*Dual, error) {
	primary := strings.TrimSpace(opts.Primary)
	secondary := strings.TrimSpace(opts.Secondary)
	if primary == "" || secondary == "" {
		return nil, ErrNoAddresses
	}
	if opts.Profile == (profile.Profile{}) {
		opts.Profile = profile.IEC104
	}
	if opts.Window <= 0 {
		opts.Window = DefaultWindow
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	d := &Dual{opts: opts, logger: logger}

	policy := gored.Policy{
		Mode:         opts.Mode,
		Failures:     opts.Failures,
		Tstale:       opts.Tstale,
		Tprobe:       opts.Tprobe,
		Tdwell:       opts.Tdwell,
		TminGap:      opts.AntiFlap,
		OnTransition: d.observe,
	}

	m, err := sdk.NewMaster(ctx, primary, sdk.MasterOptions{
		CA:      opts.CA,
		Profile: opts.Profile,
		Fields:  opts.Profile.Fields(),
		Timeout: opts.Timeout,
		Logger:  logger,
		Dialer:  d.dial,
		Redundancy: &sdk.RedundancyOptions{
			SecondaryAddr: secondary,
			Policy:        policy,
		},
	})
	if err != nil {
		d.closeRecorders()
		return nil, err
	}
	d.master = m
	d.conn = m.Conn()

	if err := m.Start(ctx); err != nil {
		_ = m.Stop(ctx)
		d.closeRecorders()
		return nil, err
	}
	return d, nil
}

// dial establishes one plane. The recorder is per plane, which is what makes the
// ledger able to name the connection a frame came through: the tap is a sink on
// this plane's own wire, not on a shared one.
func (d *Dual) dial(ctx context.Context, addr string, o apci.Options) (*apci.Conn, error) {
	plane := PlaneB
	if strings.TrimSpace(addr) == strings.TrimSpace(d.opts.Primary) {
		plane = PlaneA
	}
	rec, err := capture.NewRecorder(capture.Options{Capacity: 4096}, &planeSink{plane: plane, tap: d.opts.Tap})
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	if d.done {
		d.mu.Unlock()
		_ = rec.Close()
		return nil, link.ErrClosed
	}
	d.recorders = append(d.recorders, rec)
	d.mu.Unlock()

	o.Recorder = rec
	c, err := apci.Dial(ctx, addr, o)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// planeSink tags every frame of one plane with the plane's name.
type planeSink struct {
	plane string
	tap   func(plane string, e capture.Entry)
}

func (s *planeSink) Write(e capture.Entry) error {
	if s.tap != nil {
		s.tap(s.plane, e)
	}
	return nil
}

func (s *planeSink) Close() error { return nil }

// observe turns one group transition into a log record. It is called from the
// group's goroutines, so it never blocks and never touches the group.
func (d *Dual) observe(t gored.Transition) {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch t.Event {
	case gored.EventStart, gored.EventPromote, gored.EventFailover:
		// The failing criterion (or the first activation) starts the clock the
		// switch duration is measured from.
		if d.pending.IsZero() {
			d.pending = t.At
			d.pendingFrom = d.activePlanLocked()
		}
	case gored.EventSwitched:
		rec := Switch{At: t.At, From: d.pendingFrom, To: t.Plane, Reason: t.Reason, OK: true}
		if !d.pending.IsZero() {
			rec.Duration = t.At.Sub(d.pending)
		}
		if d.opts.Window > 0 && rec.Duration > d.opts.Window {
			d.violations++
		}
		d.pending, d.pendingFrom = time.Time{}, ""
		d.records = append(d.records, rec)
	case gored.EventSuppressed:
		d.suppressed++
		d.records = append(d.records, Switch{
			At: t.At, Reason: t.Reason, Suppressed: true,
			Note: d.opts.AntiFlap.String(),
		})
	case gored.EventAborted, gored.EventPlanesDown, gored.EventInitFailed, gored.EventStopFailed:
		d.records = append(d.records, Switch{At: t.At, Reason: t.Reason, Note: t.Event.String()})
	}
}

// activePlanLocked reads the plane the group had when the current switch began.
// The group is the only owner of that state and it is frozen while the hook
// runs, so reading it through Status is safe.
func (d *Dual) activePlanLocked() string {
	if g, ok := d.conn.(group); ok {
		return g.Status().Active
	}
	return ""
}

// group is the part of g60870's redundancy group this package drives beyond
// link.Conn: the forced switchover and the status snapshot.
type group interface {
	link.Conn
	Force(ctx context.Context) error
	Status() gored.Status
}

// Master returns the master the command panel drives, over the group. It is nil
// until Open has returned and after Close.
func (d *Dual) Master() *sdk.Master {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.master
}

// Conn returns the group as the link the master writes through.
func (d *Dual) Conn() link.Conn { return d.conn }

// Status reports the group as the pane shows it, with this package's own counts
// added.
func (d *Dual) Status() Status {
	st := Status{Window: d.opts.Window}
	if g, ok := d.conn.(group); ok {
		gs := g.Status()
		st.Phase, st.Active, st.Switches = gs.Phase, gs.Active, gs.Switches
		st.Suppressed, st.Initialisations = gs.Suppressed, gs.Initialisations
		st.LastSwitch, st.Err = gs.LastSwitch, gs.Err
	}
	d.mu.Lock()
	st.Violations = d.violations
	if st.Suppressed < d.suppressed {
		st.Suppressed = d.suppressed
	}
	d.mu.Unlock()
	return st
}

// Switches returns the switchover log, oldest first.
func (d *Dual) Switches() []Switch {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]Switch, len(d.records))
	copy(out, d.records)
	return out
}

// Force asks the group to switch to the standby and waits for it. Inside the
// anti-flap interval the switch is not attempted: the group refuses it and this
// method reports that as ErrSuppressed, which is the behaviour F7.1 asks for
// instead of a second switch.
func (d *Dual) Force(ctx context.Context) error {
	g, ok := d.conn.(group)
	if !ok {
		return ErrNotRedundant
	}
	err := g.Force(ctx)
	if err != nil && errors.Is(err, gored.ErrRateLimited) {
		return fmt.Errorf("%w: %w", ErrSuppressed, err)
	}
	return err
}

// Close stops the group and every per-plane recorder. Frames already in the
// ledger are kept.
func (d *Dual) Close(ctx context.Context) error {
	d.mu.Lock()
	if d.done {
		d.mu.Unlock()
		return nil
	}
	d.done = true
	m := d.master
	d.master = nil
	d.mu.Unlock()

	var err error
	if m != nil {
		err = m.Stop(ctx)
	}
	d.closeRecorders()
	return err
}

// closeRecorders closes the per-plane taps once.
func (d *Dual) closeRecorders() {
	d.mu.Lock()
	recorders := d.recorders
	d.recorders = nil
	d.mu.Unlock()
	for _, r := range recorders {
		_ = r.Close()
	}
}

// Fields is the ASDU header width the session decodes with, so a caller can
// summarise a tapped frame exactly as it was read.
func (d *Dual) Fields() iec.FieldLengths { return d.opts.Profile.Fields() }
