// Package session owns the g60870 side of one connection: it dials, runs the
// initialisation sequence, taps every frame into the ledger and exposes the
// command helpers the UI calls.
package session

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/objects"
)

// State is the connection state the connection bar paints.
type State uint8

// Connection states.
const (
	Idle State = iota
	Connecting
	Ready
	Degraded
	Closed
)

// String returns the state as the UI names it.
func (s State) String() string {
	switch s {
	case Connecting:
		return "连接中"
	case Ready:
		return "就绪"
	case Degraded:
		return "降级"
	case Closed:
		return "已断开"
	default:
		return "未连接"
	}
}

// Phase is one milestone of a station interrogation. It is reported while the
// request runs, so a window can say what the request is doing instead of going
// quiet for as long as the answer takes.
//
// The protocol gives the milestones their meaning: the station answers with an
// activation confirmation (ACT_CON) before the data and an activation
// termination (ACT_TERM) after it. A caller that only learns "done" cannot draw
// the difference between a request that was refused and one that is streaming,
// which is what F3's interrogation pane exists to show.
type Phase uint8

// The milestones of one interrogation, in the order they arrive.
const (
	// PhaseSent is the request leaving the link.
	PhaseSent Phase = iota
	// PhaseConfirmed is ACT_CON: the station took the job and the data follows.
	PhaseConfirmed
	// PhaseDone is ACT_TERM: the answer ended and the object count is known.
	PhaseDone
)

// String names the phase for a log line. The window draws its own words through
// the catalogue, so this is the diagnostic spelling, not the label.
func (p Phase) String() string {
	switch p {
	case PhaseSent:
		return "sent"
	case PhaseConfirmed:
		return "confirmed"
	case PhaseDone:
		return "done"
	default:
		return "unknown"
	}
}

// Params is what the connect panel collects. Zero values fall back to the
// 104 defaults from profile.IEC104.
type Params struct {
	Addr    string
	CA      uint16
	Profile profile.Profile
	Timeout time.Duration
	// Carrier says how the octets travel: a plain socket, a TLS session or a
	// serial port. The zero value is plain 104 over TCP.
	Carrier Carrier
}

// DefaultParams returns the 104 defaults the boards show.
func DefaultParams() Params {
	return Params{Addr: "127.0.0.1:2404", CA: 1, Profile: profile.IEC104, Timeout: 30 * time.Second}
}

// Session is one connection plus the ledger it fills.
type Session struct {
	rows   *ledger.Buffer
	points *objects.Store

	mu       sync.Mutex
	state    State
	reason   string
	results  []Result
	errors   uint64
	timeouts uint64
	profile  profile.Profile
	fl       iec.FieldLengths
	params   Params
	master   *sdk.Master
	cancel   context.CancelFunc

	// reconnectOn and reconnectGap are the window's auto-reconnect policy
	// (S23.3). manualClose is set by Disconnect so a deliberate close is
	// never read as a drop; timer is the pending re-dial it cancels.
	reconnectOn   bool
	reconnectGap  time.Duration
	replayInit    bool
	replayInitSet bool
	manualClose   bool
	timer         *time.Timer
	// stopper is how Disconnect tears down a master this session did not dial.
	// It is set by Attach and nil for a master Connect built.
	stopper func(context.Context) error

	// notify is called from the recorder goroutine whenever a frame lands.
	// The window turns it into a repaint.
	notify atomic.Pointer[func()]

	// observer is the operation watching the answer it just asked for, if any.
	// The milestones of an interrogation are frames, not return values, so the
	// only place they can be counted is where the frames arrive.
	observer atomic.Pointer[func(*iec.ASDU)]

	// protocolErr is the newest refusal the station sent, as one line, and
	// protocolHandler is who hears about it. A refusal arrives on the frame
	// reader's goroutine, which is why the handler is told there rather than
	// the window polling for it between frames.
	protocolErr     atomic.Pointer[string]
	protocolHandler atomic.Pointer[func(string)]

	// sources is where each point's current value came from. It has its own
	// lock because the recorder goroutine writes it on every frame while a
	// command path writes it after an answer, and neither may wait on the other.
	srcMu   sync.Mutex
	sources map[uint32]Source
}

// New returns an idle session writing into rows and folding every received
// object into its own table.
func New(rows *ledger.Buffer) *Session {
	return &Session{rows: rows, points: objects.New()}
}

// Objects returns the information object table this session maintains.
func (s *Session) Objects() *objects.Store { return s.points }

// Rows returns the ledger this session fills: the one counter source the
// status surfaces read, so 收发 cannot disagree between panes.
func (s *Session) Rows() *ledger.Buffer { return s.rows }

// Source is where one point's value came from: an interrogation answer, a
// spontaneous change, a read, or the value this window last sent. The panel shows
// it because "12.5" means different things depending on whether the station said
// it or this window asked for it, and an operator who cannot tell has to guess
// which side is wrong.
type Source string

// The sources a point's value can have.
const (
	SourceUnknown Source = ""
	// SourceInterrogated is a value the station answered an interrogation with.
	SourceInterrogated Source = "interrogated"
	// SourceSpontaneous is a change the station reported by itself.
	SourceSpontaneous Source = "spontaneous"
	// SourceRead is a value returned by a read request.
	SourceRead Source = "read"
	// SourceSent is the value of the last command this window sent, shown when
	// the station would not read it back.
	SourceSent Source = "sent"
)

// Source reports where the current value of one IOA came from.
func (s *Session) Source(ioa uint32) Source {
	s.srcMu.Lock()
	defer s.srcMu.Unlock()
	return s.sources[ioa]
}

// MarkSent records that this window just sent a value for one point. The panel
// shows it until the station answers, which is the difference between "this is
// what the station says" and "this is what I asked for".
func (s *Session) MarkSent(ioa uint32) { s.setSource(ioa, SourceSent) }

// setSource records one point's provenance. It is called from the recorder
// goroutine and from the command path, so it holds its own lock rather than the
// session's.
func (s *Session) setSource(ioa uint32, src Source) {
	s.srcMu.Lock()
	defer s.srcMu.Unlock()
	if s.sources == nil {
		s.sources = make(map[uint32]Source)
	}
	s.sources[ioa] = src
}

// Fields returns the field lengths the session decodes with, so a caller can
// trace a frame with exactly the rules it was read under.
func (s *Session) Fields() iec.FieldLengths {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fl == (iec.FieldLengths{}) {
		return profile.IEC104.Fields()
	}
	return s.fl
}

// OnFrame registers the repaint hook. Safe to call once, before Connect.
func (s *Session) OnFrame(fn func()) { s.notify.Store(&fn) }

// SetParams stores the parameters the connect panel shows and Connect uses.
func (s *Session) SetParams(p Params) {
	if p.Profile == (profile.Profile{}) {
		p.Profile = profile.IEC104
	}
	s.mu.Lock()
	s.params, s.profile, s.fl = p, p.Profile, p.Profile.Fields()
	s.mu.Unlock()
}

// Params returns the current parameters.
func (s *Session) Params() Params {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.params
}

func (s *Session) ping() {
	if fn := s.notify.Load(); fn != nil {
		(*fn)()
	}
}

// State reports the state and, when not ready, the reason.
func (s *Session) State() (State, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state, s.reason
}

func (s *Session) set(st State, reason string) {
	s.mu.Lock()
	s.state, s.reason = st, reason
	s.mu.Unlock()
	s.ping()
}

// Master returns the live master, or nil when there is no connection.
func (s *Session) Master() *sdk.Master {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.master
}

// SetReconnect installs the window's reconnect policy on this session: while
// enabled, a link that drops on its own is re-dialled after the backoff, so
// the operator does not have to. replayInit says whether that re-dial
// replays the initialisation sequence or skips to a live link. Disconnect
// stops it, because a deliberate close is not a drop. A zero backoff is a
// minute, the sheet's own default.
func (s *Session) SetReconnect(enabled bool, backoff time.Duration, replayInit ...bool) {
	if backoff <= 0 {
		backoff = time.Minute
	}
	ri := true
	if len(replayInit) > 0 {
		ri = replayInit[0]
	}
	s.mu.Lock()
	s.reconnectOn, s.reconnectGap, s.replayInit, s.replayInitSet = enabled, backoff, ri, true
	if !enabled && s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.mu.Unlock()
}

// Connect dials and runs the initialisation sequence. It returns once the
// session is ready or has failed; the frames arrive on the recorder goroutine.
// A failed dial leaves the session closed and no watcher running. A
// successful dial starts the watcher, which only acts when the reconnect
// policy is on: a first connect's own drop must still be named.
func (s *Session) Connect(ctx context.Context, p Params) error {
	return s.dial(ctx, p, false)
}

// dial is Connect with the reconnect policy's one difference: a redialed
// dial's initialisation is the one the policy asked for (replayInit), while
// a first connect always runs the full sequence — the switch says
// 重连后重放初始化， and a first connect that skipped its interrogation
// would come up with an empty point table.
func (s *Session) dial(ctx context.Context, p Params, redialed bool) error {
	if s.Master() != nil {
		return errors.New("session: already connected")
	}
	// A manual Connect after a Disconnect is the operator asking for a link
	// again: the close guard left by that Disconnect (manualClose) would
	// otherwise abort this handshake as "closed during connect" before it is
	// cleared on success. A Disconnect that lands during this dial sets it
	// again, and the post-handshake check still honours it.
	s.mu.Lock()
	s.manualClose = false
	s.mu.Unlock()
	if p.Profile == (profile.Profile{}) {
		p.Profile = profile.IEC104
	}
	if p.Timeout <= 0 {
		p.Timeout = 30 * time.Second
	}
	if p.CA == 0 {
		p.CA = 1
	}

	s.set(Connecting, "")
	s.SetParams(p)

	rec, err := capture.NewRecorder(capture.Options{Capacity: 8192}, &sink{tx: s.tap})
	if err != nil {
		s.set(Closed, err.Error())
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	// replayInit is a tri-state in disguise: the zero session never had the
	// policy installed, and its dials must replay like every dial before
	// the switch existed. Only a redial with an explicit
	// SetReconnect(..., false) skips. The snapshot is taken under the lock:
	// SetReconnect writes these fields under mu, and an unlocked read here
	// is a data race the moment the sheet is saved mid-dial.
	s.mu.Lock()
	replay := true
	if redialed && s.replayInitSet {
		replay = s.replayInit
	}
	s.mu.Unlock()
	opts, err := p.Carrier.masterOptions(runCtx, p, rec, replay)
	// The dispatcher hands every decoded ASDU here before waking the waiter
	// an exchange is blocked on, so the milestone observer sees ACT_CON and
	// ACT_TERM in wire order — the recorder's drain could deliver them
	// after InterrogatePhases had already returned and cleared it.
	opts.OnASDU = s.observeASDU
	if err != nil {
		cancel()
		_ = rec.Close()
		s.set(Closed, describe(err))
		return err
	}
	m, err := sdk.NewMaster(runCtx, p.Addr, opts)
	if err != nil {
		cancel()
		_ = rec.Close()
		s.set(Closed, describe(err))
		return err
	}
	if err := m.Start(runCtx); err != nil {
		cancel()
		_ = m.Stop(context.Background())
		_ = rec.Close()
		s.set(Closed, describe(err))
		return err
	}

	s.mu.Lock()
	if s.manualClose {
		// The operator closed during the handshake: honour it instead of
		// installing a master nobody asked to keep.
		s.mu.Unlock()
		cancel()
		_ = m.Stop(context.Background())
		_ = rec.Close()
		s.set(Closed, "link closed")
		return errors.New("session: closed during connect")
	}
	s.manualClose = false
	s.master, s.cancel = m, cancel
	s.mu.Unlock()
	s.set(Ready, "")
	// Every dial is watched, first or redialed: the watcher only acts when
	// the policy is on, and a first connect's drop inside a later switch-on
	// must still be named. The manualClose/head guards keep it from
	// re-dialling a deliberate close.
	go s.watchLink(m, runCtx)
	return nil
}

// watchLink waits for one master's dispatcher to end and, when the link died
// on its own rather than through Disconnect, names the drop and — while the
// reconnect policy is on — re-dials after the backoff. The caller's context
// is not the watcher: Connect's caller bounds the handshake, then lets go,
// so a cancelled handshake context must not read as a deliberate close.
// manualClose, set only by Disconnect, is the one witness of that.
func (s *Session) watchLink(m *sdk.Master, runCtx context.Context) {
	_ = runCtx
	// The dispatcher is the one consumer of Recv, and it ends when the link
	// closes or the context is cancelled; the link state is the only public
	// witness of the first, so poll it rather than steal Recv from it.
	for {
		s.mu.Lock()
		manual := s.manualClose
		head := s.master
		s.mu.Unlock()
		if manual || head != m {
			return
		}
		if c := m.Conn(); c == nil || c.State() == link.StateDown {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	s.mu.Lock()
	if s.master != m {
		s.mu.Unlock()
		return
	}
	s.master, s.cancel = nil, nil
	enabled, backoff, manual := s.reconnectOn, s.reconnectGap, s.manualClose
	if manual || !enabled || backoff <= 0 {
		s.mu.Unlock()
		s.set(Closed, "link closed")
		return
	}
	// The timer is armed under the lock, so a Disconnect racing this cannot
	// miss the cancel: it either stops this timer or has already set
	// manualClose, which the callback re-checks before dialling.
	s.timer = time.AfterFunc(backoff, func() { s.redial() })
	s.mu.Unlock()
	s.set(Closed, "link closed")
}

// redial is one reconnect attempt. A failed dial is not the end: the station
// may simply still be down, and the policy's promise is that the network
// coming back within the backoff window leaves the session ready again —
// so a miss re-arms the same backoff until the operator closes manually or
// turns the switch off.
func (s *Session) redial() {
	s.mu.Lock()
	if s.manualClose || !s.reconnectOn || s.master != nil {
		s.timer = nil
		s.mu.Unlock()
		return
	}
	backoff := s.reconnectGap
	s.timer = nil
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	err := s.dial(ctx, s.Params(), true)
	cancel()
	if err == nil {
		return // dial started its own watcher for the new master
	}
	// Still down: re-arm, unless something stopped us meanwhile.
	s.mu.Lock()
	if s.manualClose || !s.reconnectOn || s.master != nil {
		s.mu.Unlock()
		return
	}
	s.timer = time.AfterFunc(backoff, func() { s.redial() })
	s.mu.Unlock()
	s.set(Closed, describe(err))
}

// Attach installs a master this session did not dial, so a link built by another
// layer — the redundant pair, for instance — serves the same state bar, command
// panel and ledger as a single-plane one. stop is what Disconnect calls; nil
// means the master's own Stop.
//
// The frame taps stay the caller's business: a redundant session taps each plane
// through TapOn, which is what lets the ledger name the connection.
func (s *Session) Attach(m *sdk.Master, stop func(context.Context) error) error {
	if m == nil {
		return errors.New("session: attach needs a master")
	}
	if s.Master() != nil {
		return errors.New("session: already connected")
	}
	s.mu.Lock()
	s.master, s.stopper = m, stop
	s.mu.Unlock()
	s.set(Ready, "")
	return nil
}

// Disconnect stops the session. The ledger keeps every frame it already has.
func (s *Session) Disconnect(ctx context.Context) error {
	s.mu.Lock()
	s.manualClose = true
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	m, cancel, stop := s.master, s.cancel, s.stopper
	s.master, s.cancel, s.stopper = nil, nil, nil
	s.mu.Unlock()

	if m == nil {
		s.set(Idle, "")
		return nil
	}
	var err error
	if stop != nil {
		err = stop(ctx)
	} else {
		err = m.Stop(ctx)
	}
	if cancel != nil {
		cancel()
	}
	s.set(Closed, "")
	return err
}

// Interrogate sends a station interrogation and returns how long the answer
// took. A negative confirmation leaves the session degraded rather than closed
// — the link is still usable.
func (s *Session) Interrogate(ctx context.Context) (time.Duration, error) {
	took, _, err := s.InterrogatePhases(ctx, nil)
	return took, err
}

// InterrogatePhases is Interrogate with the milestones reported as they arrive:
// ACT_CON (PhaseConfirmed) and ACT_TERM (PhaseDone, carrying how many objects
// the station answered with). onPhase may be nil. It runs on the master's
// dispatcher goroutine, so a caller that draws must hand the work to its own
// frame.
//
// The count is the number of information objects across the answer's data
// ASDUs, not the number of frames: one ASDU can carry many objects, and S2.5
// says "N objects" for that reason.
func (s *Session) InterrogatePhases(ctx context.Context, onPhase func(Phase, int)) (time.Duration, int, error) {
	m := s.Master()
	if m == nil {
		return 0, 0, errors.New("session: not connected")
	}

	var (
		objects int
		done    bool
	)
	if onPhase != nil {
		watch := func(asdu *iec.ASDU) {
			switch asdu.Cause.Reason {
			case iec.COTActivationConfirm:
				onPhase(PhaseConfirmed, objects)
			case iec.COTActivationTerminated:
				done = true
				onPhase(PhaseDone, objects)
			default:
				// Data frames: type IDs below 100 are monitoring information and
				// carry the answered points. A system or parameter type is not
				// part of this count.
				if asdu.Type < 100 {
					objects += len(asdu.Objects)
				}
			}
		}
		s.observer.Store(&watch)
		defer s.observer.Store(nil)
	}

	start := time.Now()
	err := m.Interrogate(ctx, 20)
	if err != nil {
		s.set(Degraded, describe(err))
		return time.Since(start), objects, err
	}
	s.set(Ready, "")
	if onPhase != nil && !done {
		// A station that answered without ACT_TERM still finished as far as the
		// caller is concerned; report it rather than leaving the last phase out.
		onPhase(PhaseDone, objects)
	}
	return time.Since(start), objects, nil
}

// ClockSync writes the local clock to the outstation.
func (s *Session) ClockSync(ctx context.Context) error {
	m := s.Master()
	if m == nil {
		return errors.New("session: not connected")
	}
	if err := m.ClockSync(ctx, time.Now()); err != nil {
		s.set(Degraded, describe(err))
		return err
	}
	return nil
}

// ReadClock asks the station for its clock and returns its answer.
//
// C_CS_NA_1 is the only clock message the protocol has: the request carries a
// time tag and the station answers it with a confirmation. The tag sent here
// is t, so a station that only echoes the request still has its own reading
// compared with ours on its side; a station that fills the answer in with its
// clock tells us directly. Either way the exchange is the read: a station that
// never answers leaves the caller with a timeout rather than a locked window.
func (s *Session) ReadClock(ctx context.Context, t time.Time) (*iec.ASDU, error) {
	m := s.Master()
	if m == nil {
		return nil, errors.New("session: not connected")
	}
	req := &iec.ASDU{
		Type:    iec.CCSNA1,
		Cause:   iec.Cause{Reason: iec.COTRequest},
		CA:      s.commonAddress(),
		Objects: []iec.Object{&iec.ClockSync{IOA: 0, T: iec.CP56From(t)}},
	}
	got, err := m.Exchange(ctx, req, func(a *iec.ASDU) bool { return a.Type == iec.CCSNA1 })
	if err != nil {
		s.set(Degraded, describe(err))
		return nil, err
	}
	return got, nil
}

// describe keeps the first line of a wrapped protocol error: the UI has one
// line for it and the rest belongs in the log.
func describe(err error) string {
	if err == nil {
		return ""
	}
	line := strings.SplitN(err.Error(), "\n", 2)[0]
	return line
}

// tap turns one recorded frame into a ledger row and folds its objects into the
// table. The frame is decoded once here, not twice.
func (s *Session) tap(e capture.Entry) { s.TapOn("", e) }

// TapOn is tap with the connection the frame came through named. A redundant
// session taps each plane through its own recorder, so the ledger says which
// link carried a frame instead of presenting two links as one.
func (s *Session) TapOn(plane string, e capture.Entry) {
	r, asdu := s.recorded(e)
	r.Path = plane
	if asdu != nil {
		// The table says whether this frame changed a value; the ledger row
		// carries that answer so a repeat is counted without being marked.
		r.Changed = s.points.Observe(asdu)
		// Provenance is read off the cause of transmission: an answer to an
		// interrogation, a change the station volunteered, or the echo of a
		// command. Only received frames say where the value came from.
		if r.Dir == ledger.Rx {
			s.recordSources(asdu)
		}
		// A refusal is the station's answer about the link, not about the row:
		// it goes to the log as well, where it outlives the ledger's buffer.
		if r.Dir == ledger.Rx {
			if line, refused := ProtocolError(asdu.Cause); refused {
				s.noteProtocolError(line)
			}
		}
	}
	s.rows.Append(r)
	s.ping()
}

// observeASDU feeds one decoded inbound ASDU to the operation watching for
// it, if any. It is called from the master's OnASDU, which the dispatcher
// runs before it wakes the waiter an exchange is blocked on — so a
// milestone is never lost to the waiter's own return, the way it was when
// the tap (fed by the recorder's drain goroutine) raced the waiter and
// delivered ACT_CON and ACT_TERM after InterrogatePhases had already
// cleared the observer.
func (s *Session) observeASDU(a *iec.ASDU) {
	if f := s.observer.Load(); f != nil {
		(*f)(a)
	}
}

// OnProtocolError installs what hears about a negative answer. It is called on
// the goroutine that read the frame, so a handler must not touch the frame's
// tree; writing to a log is what it is for.
func (s *Session) OnProtocolError(fn func(string)) {
	if fn == nil {
		s.protocolHandler.Store(nil)
		return
	}
	s.protocolHandler.Store(&fn)
}

// LastProtocolError is the newest refusal line, or "" before the first one.
func (s *Session) LastProtocolError() string {
	if p := s.protocolErr.Load(); p != nil {
		return *p
	}
	return ""
}

// noteProtocolError keeps the line and tells the handler, if one is installed.
func (s *Session) noteProtocolError(line string) {
	s.protocolErr.Store(&line)
	if f := s.protocolHandler.Load(); f != nil {
		(*f)(line)
	}
}

// recordSources stamps every object of one received ASDU with where its value
// came from.
//
// The cause of transmission is the only thing that says it: COT 20 is an answer
// to an interrogation, COT 3 a change the station volunteered, and COT 7 the
// station confirming a command it just applied. Anything else (periodic,
// background, initialised) is a change the window did not ask for, so it reads
// as spontaneous — the operator still needs to know it was not an answer.
func (s *Session) recordSources(asdu *iec.ASDU) {
	var src Source
	switch {
	case asdu.Cause.Reason == iec.COTInterrogatedStation ||
		(asdu.Cause.Reason >= iec.COTInterrogatedGroup1 && asdu.Cause.Reason <= 36):
		src = SourceInterrogated
	case asdu.Cause.Reason == iec.COTRequest:
		// The answer to a read carries COT 5 (request), not 20: the station is
		// saying the value on demand, which is what "读回" means.
		src = SourceRead
	case asdu.Cause.Reason == iec.COTSpontaneous:
		src = SourceSpontaneous
	case asdu.Cause.Reason == iec.COTActivationConfirm:
		// The station applied a command: the value is now the station's, and
		// the panel should stop saying "sent".
		src = SourceRead
	default:
		src = SourceSpontaneous
	}
	for _, obj := range asdu.Objects {
		if ioa, ok := objectIOA(obj); ok {
			s.setSource(ioa, src)
		}
	}
}

// objectIOA reports the address an object carries. The Object interface already
// carries Addr, so there is no kind to enumerate here: a system object answers 0
// and gets no source, which the panel draws as an unknown provenance rather than
// as a wrong one.
func objectIOA(obj iec.Object) (uint32, bool) {
	if ioa := obj.Addr(); ioa != 0 {
		return ioa, true
	}
	return 0, false
}

// sink adapts the recorder to the ledger.
type sink struct {
	tx func(capture.Entry)
}

func (k *sink) Write(e capture.Entry) error { k.tx(e); return nil }
func (k *sink) Close() error                { return nil }

// row summarises one frame. It never fails: a frame that does not decode is
// still worth showing, so the raw bytes and the reason go in the row. When the
// frame carries an ASDU it is returned too, so the caller folds it into the
// object table without decoding a second time.
func row(e capture.Entry, fl iec.FieldLengths) (ledger.Row, *iec.ASDU) {
	r := ledger.Row{
		Seq:    e.Seq,
		At:     e.Time,
		Dir:    ledger.Rx,
		Length: len(e.PDU),
		Raw:    bytes.Clone(e.PDU),
	}
	if e.Dir == capture.DirOut {
		r.Dir = ledger.Tx
	}
	if len(e.PDU) < 2 || e.PDU[0] != 0x68 {
		r.Type, r.Cause = "非 104 帧", fmt.Sprintf("%d 字节", len(e.PDU))
		r.Summary = hexHead(e.PDU)
		return r, nil
	}
	if want, cut := truncated(e.PDU); cut {
		r.Truncated = true
		if len(e.PDU) > 6 {
			r.Type = typeLabel(iec.TypeID(e.PDU[6]))
		} else {
			r.Type = "截断帧"
		}
		r.Summary = fmt.Sprintf("长度不符 · 声明 %d 字节，实收 %d 字节", want, len(e.PDU))
		return r, nil
	}
	if len(e.PDU) < 6 {
		r.Type, r.Cause = "非 104 帧", fmt.Sprintf("%d 字节", len(e.PDU))
		r.Summary = hexHead(e.PDU)
		return r, nil
	}

	// An I frame's first control octet is N(S)<<1, so its low two bits are 0x00
	// or 0x02 depending on the sequence number: test bit 0, never the pair.
	// Classifying on `& 0x03` drops every frame whose N(S) ≡ 2 (mod 4).
	switch head := e.PDU[2]; {
	case head&0x01 == 0: // I frame: APCI is 6 bytes, the ASDU starts at 6
		a, err := iec.Decode(e.PDU[6:], fl)
		if err != nil {
			r.Type, r.Cause = "解析失败", describe(err)
			r.Summary = hexHead(e.PDU[6:])
			return r, nil
		}
		r.Type = typeLabel(a.Type)
		r.Cause = a.Cause.String()
		r.CA = fmt.Sprint(a.CA)
		if n := len(a.Objects); n > 0 {
			r.IOA = fmt.Sprint(a.Objects[0].Addr())
			if n > 1 {
				r.Summary = fmt.Sprintf("%d 个对象", n)
			}
		}
		if unknownType(a.Type) {
			// An unassigned type has no known object shape, so the
			// decoder's reading of it is a guess. The bytes are the fact:
			// the summary is the ASDU's first eight, as an operator
			// compares them with a device's manual.
			r.Summary = hexHead(e.PDU[6:])
		} else if r.Summary == "" {
			r.Summary = summarize(a)
		}
		return r, a
	case head&0x03 == 0x03: // U frame
		r.Type = "U · " + uName(head)
		r.Cause = "—"
	case head&0x03 == 0x01: // S frame
		r.Type = "S · 确认"
		// An S frame carries N(R) in control octets 3 and 4; octets 1 and 2 are
		// the format marker and zero, so reading from index 2 always yields 0.
		r.Cause = fmt.Sprintf("N(R) %d", binary.LittleEndian.Uint16(e.PDU[4:6])>>1)
	}
	return r, nil
}

// unknownType reports whether the standard assigns the type identifier no
// meaning. g60870 names such a type TYPE_NN; the ledger shows the byte instead.
func unknownType(t iec.TypeID) bool {
	return strings.HasPrefix(t.String(), "TYPE_")
}

// typeLabel names an ASDU type the way the ledger shows it: the standard
// mnemonic when one exists, the hex identifier when it does not. 0xNN is what
// an operator matches against a device's manual; TYPE_NN is the decoder's
// private numbering.
func typeLabel(t iec.TypeID) string {
	if !unknownType(t) {
		return t.String()
	}
	return fmt.Sprintf("0x%02X", uint8(t))
}

// truncated reports whether the frame's own length octet claims more bytes
// than arrived, and how many it claimed. A short frame is still kept: its
// header and the bytes that did arrive are what an operator has.
func truncated(pdu []byte) (want int, cut bool) {
	if len(pdu) < 2 || pdu[0] != 0x68 {
		return 0, false
	}
	want = int(pdu[1]) + 2
	return want, len(pdu) < want
}

// doublePointName names the two-bit state; 0 and 3 are not a position.
func doublePointName(v uint8) string {
	switch v {
	case 1:
		return "断"
	case 2:
		return "通"
	case 0:
		return "中间"
	default:
		return "不确定"
	}
}

func uName(head byte) string {
	switch head {
	case 0x07:
		return "STARTDT act"
	case 0x0b:
		return "STARTDT con"
	case 0x13:
		return "STOPDT act"
	case 0x23:
		return "STOPDT con"
	case 0x43:
		return "TESTFR act"
	case 0x83:
		return "TESTFR con"
	default:
		return fmt.Sprintf("0x%02x", head)
	}
}

// summarize renders the first object in one line: the value where the type has
// an obvious one, otherwise the object count.
func summarize(a *iec.ASDU) string {
	if len(a.Objects) == 0 {
		return "无对象"
	}
	switch o := a.Objects[0].(type) {
	case *iec.SinglePoint:
		if o.Val {
			return "合"
		}
		return "分"
	case *iec.DoublePoint:
		return "双点 · " + doublePointName(o.Val)
	case *iec.Float:
		return fmt.Sprintf("%g", o.Val)
	case *iec.Normalized:
		return fmt.Sprintf("%.3f", float64(o.Val)/32767)
	case *iec.Scaled:
		return fmt.Sprintf("%d", o.Val)
	case *iec.Counter:
		return fmt.Sprintf("%d", o.Count)
	default:
		return fmt.Sprintf("%d 个对象", len(a.Objects))
	}
}

func hexHead(b []byte) string {
	const maxBytes = 8
	if len(b) > maxBytes {
		b = b[:maxBytes]
	}
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = fmt.Sprintf("%02X", v)
	}
	return strings.Join(parts, " ")
}
