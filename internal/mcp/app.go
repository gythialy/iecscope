package mcp

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/record"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// Options is what the command line and a test both set.
type Options struct {
	// Control allows the tools that put bytes on the wire. It is off by
	// default: a server that can move a breaker should say so out loud.
	Control bool
	// Workspace is the root a path argument must stay under.
	Workspace string
	// Capacity is the ledger ceiling. Zero takes the app default.
	Capacity int
	// Logger receives the failures worth a human's attention. Nil discards
	// them; a server never writes to stdout, which carries the protocol.
	Logger *slog.Logger
	// Audit receives one line per call. Nil disables the trail.
	Audit io.Writer
	// Session and Ledger attach the server to a session someone else owns,
	// which is what the desktop window hands over. Both or neither.
	Session *session.Session
	Ledger  *ledger.Buffer
}

// App owns everything one server exposes: the session, the ledger it fills and
// the policy that decides what may transmit.
//
// mu serialises the calls that change connection state, so a second connect or
// a command cannot interleave with a dial that is still running. The reads do
// not take it: the ledger and the object store are already safe for concurrent
// use, and a read that queued behind a dial would make a status call as slow as
// the station.
type App struct {
	sess *session.Session
	rows *ledger.Buffer

	control   bool
	workspace string
	ceiling   int
	log       *slog.Logger
	audit     *auditor
	attached  bool

	mu sync.Mutex
	// The long-lived things one server owns at most one of. They live under mu
	// because starting and stopping them is a state change, not a read.
	planRunning bool
	planCancel  context.CancelFunc
	sim         *sim.Outstation
	rec         *record.Recorder
	simListen   string
	// recorder is the same recorder as rec, in the form the append tap reads
	// without taking mu on the frame goroutine.
	recorder atomic.Pointer[record.Recorder]

	// One waiter and one replay at a time: both change what a second call would
	// observe, so a second one is refused rather than queued.
	waiting   atomic.Bool
	replaying atomic.Bool

	// notify receives the resources whose content just changed. It is nil until
	// a client subscribes.
	notify atomic.Pointer[func(uri string)]

	tx atomic.Uint64
	rx atomic.Uint64
}

// NewApp wires a session to its own ledger and counts the frames it carries.
func NewApp(opts Options) *App {
	capacity := opts.Capacity
	if capacity <= 0 {
		capacity = ledger.DefaultCapacity
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	rows := ledger.New(capacity)
	a := &App{
		sess:      session.New(rows),
		rows:      rows,
		control:   opts.Control,
		workspace: opts.Workspace,
		ceiling:   capacity,
		log:       logger,
	}
	if opts.Session != nil && opts.Ledger != nil {
		// An attached server observes a session it did not build, so it must
		// not replace the owner's append tap or its parameters.
		a.sess, a.rows, a.attached = opts.Session, opts.Ledger, true
		a.ceiling = 0
	} else {
		a.sess.SetParams(session.DefaultParams())
	}
	if opts.Audit != nil {
		a.audit = newAuditor(opts.Audit)
	}
	// The counts are kept here rather than recomputed from the ledger: a status
	// call must not walk 50 000 rows, and a dropped row must not make the count
	// smaller than the traffic that caused it.
	if a.attached {
		return a
	}
	rows.OnAppend(func(r ledger.Row) {
		if r.Dir == ledger.Tx {
			a.tx.Add(1)
		} else {
			a.rx.Add(1)
		}
		if p := a.notify.Load(); p != nil {
			(*p)(fmt.Sprintf("iecscope://ledger/%d", r.Seq))
		}
		if rec := a.recorder.Load(); rec != nil {
			rec.RecordRow(r)
		}
	})
	return a
}

// OnResourceChange registers the hook a subscription uses to hear about a new
// frame. It is one hook because the server has one resource set; nil removes it.
func (a *App) OnResourceChange(fn func(uri string)) { a.notify.Store(&fn) }

// Session returns the connection the tools drive.
func (a *App) Session() *session.Session { return a.sess }

// Ledger returns the buffer the session fills.
func (a *App) Ledger() *ledger.Buffer { return a.rows }

// Close releases the link, the recording and the simulation. The server calls
// it when stdin closes, so a client that goes away does not leave a station
// talking to nothing.
func (a *App) Close(ctx context.Context) {
	a.mu.Lock()
	rec, simu := a.rec, a.sim
	a.rec, a.sim = nil, nil
	if a.planCancel != nil {
		a.planCancel()
		a.planCancel = nil
	}
	a.mu.Unlock()

	if rec != nil {
		_, _ = rec.Stop()
	}
	if simu != nil {
		_ = simu.Close()
	}
	_ = a.sess.Disconnect(ctx)
}
