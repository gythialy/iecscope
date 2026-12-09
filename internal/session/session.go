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

// Connect dials and runs the initialisation sequence. It returns once the
// session is ready or has failed; the frames arrive on the recorder goroutine.
func (s *Session) Connect(ctx context.Context, p Params) error {
	if s.Master() != nil {
		return errors.New("session: already connected")
	}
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
	opts, err := p.Carrier.masterOptions(runCtx, p, rec)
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
	s.master, s.cancel = m, cancel
	s.mu.Unlock()
	s.set(Ready, "")
	return nil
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
// the station answered with). onPhase may be nil. It runs on the recorder
// goroutine, so a caller that draws must hand the work to its own frame.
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
	s.rows.Append(r)
	if asdu != nil {
		s.points.Observe(asdu)
		// Provenance is read off the cause of transmission: an answer to an
		// interrogation, a change the station volunteered, or the echo of a
		// command. Only received frames say where the value came from.
		if r.Dir == ledger.Rx {
			s.recordSources(asdu)
		}
		// The milestones of an interrogation (ACT_CON, each data ASDU,
		// ACT_TERM) only exist as frames, so the operation watching the answer
		// reads them here. Only received frames count: the request's own
		// ACT_CON-shaped header would otherwise confirm itself.
		if f := s.observer.Load(); f != nil && r.Dir == ledger.Rx {
			(*f)(asdu)
		}
	}
	s.ping()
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
	if len(e.PDU) < 6 || e.PDU[0] != 0x68 {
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
		r.Type = a.Type.String()
		r.Cause = a.Cause.String()
		r.CA = fmt.Sprint(a.CA)
		if n := len(a.Objects); n > 0 {
			r.IOA = fmt.Sprint(a.Objects[0].Addr())
			if n > 1 {
				r.Summary = fmt.Sprintf("%d 个对象", n)
			}
		}
		if r.Summary == "" {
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
