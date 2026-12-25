// Package sim is F10.1 and F10.2: an outstation that runs inside this process
// with a point table the operator edits, and a headless master that patrols a
// station and writes a log.
//
// The station semantics are g60870's (station.Outstation): this package decides
// what the point table holds, how an edit reaches the live session, and what the
// patrol does with the answers.
package sim

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"
)

// Errors the simulator reports.
var (
	// ErrNoPointTable reports a start without a point table. F10.1's negative
	// path asks for an explicit empty answer rather than silence, so the
	// simulator refuses to start rather than serve nothing.
	ErrNoPointTable = errors.New("sim: the point table is empty")
	// ErrBadRule reports a rule that cannot move its point (S5).
	ErrBadRule = errors.New("sim: the rule cannot run")
	// ErrNoPoint reports a rule naming an address the table does not hold. It is
	// separate from ErrBadRule so the runner can skip that one rule and keep the
	// others going.
	ErrNoPoint = errors.New("sim: the rule names no point")
	// ErrPointValue reports a value that does not match its kind.
	ErrPointValue = errors.New("sim: the value does not match the point kind")
	// ErrClosed reports an edit after Close.
	ErrClosed = errors.New("sim: the outstation is closed")
)

// DefaultAddr is the listen address a simulator uses when none is given.
const DefaultAddr = "127.0.0.1:2404"

// Point is one editable row of the simulated point table.
type Point struct {
	// IOA is the information object address.
	IOA uint32
	// Kind is the monitor kind the point is answered as.
	Kind station.ValueKind
	// Value is the g60870 object: *iec.SinglePoint, *iec.DoublePoint,
	// *iec.StepPosition, *iec.Float, *iec.Normalized, *iec.Scaled, *iec.Counter.
	Value any
	// Group is the interrogation group, 1..16.
	Group int
	// Forced means an operator pinned this value (F5.4, S11). A forced point
	// keeps what it was given and its rule does not run: a 2s flip would
	// otherwise overwrite the value the operator is trying to observe, which is
	// the whole reason a force exists.
	Forced bool
}

// Clone returns a copy of the row whose value the caller owns, so the model and
// the station never share one.
func (p Point) Clone() Point {
	q := station.Point{IOA: p.IOA, Kind: p.Kind, Value: p.Value, Group: p.Group}.Clone()
	return Point{IOA: q.IOA, Kind: q.Kind, Value: q.Value, Group: q.Group, Forced: p.Forced}
}

// String renders one row as the pane lists it.
func (p Point) String() string {
	return fmt.Sprintf("IOA %d · %s · 组 %d · %s", p.IOA, p.Kind, p.Group, ValueString(p.Value))
}

// ValueString renders the value of a point.
func ValueString(v any) string {
	switch o := v.(type) {
	case *iec.SinglePoint:
		if o.Val {
			return "合"
		}
		return "分"
	case *iec.DoublePoint:
		switch o.Val {
		case 1:
			return "通"
		case 2:
			return "断"
		case 0:
			return "中间"
		default:
			return "不确定"
		}
	case *iec.StepPosition:
		return strconv.Itoa(int(o.Val))
	case *iec.Bitstring32:
		return fmt.Sprintf("0x%08X", o.Val)
	case *iec.Normalized:
		return strconv.FormatFloat(float64(o.Val)/32767, 'g', -1, 64)
	case *iec.Scaled:
		return strconv.Itoa(int(o.Val))
	case *iec.Float:
		return strconv.FormatFloat(float64(o.Val), 'g', -1, 32)
	case *iec.Counter:
		return strconv.Itoa(int(o.Count))
	}
	return ""
}

// Value builds the object a typed value describes, so the pane edits the point
// table with the same rule the wire uses. The kind chooses the encoding; the
// text is what the operator typed.
func Value(kind station.ValueKind, ioa uint32, text string) (any, error) {
	text = strings.TrimSpace(text)
	switch kind {
	case station.KindSingle:
		switch strings.ToLower(text) {
		case "合", "1", "on", "true", "通":
			return &iec.SinglePoint{IOA: ioa, Val: true}, nil
		case "分", "0", "off", "false", "断":
			return &iec.SinglePoint{IOA: ioa}, nil
		}
	case station.KindDouble:
		n, err := strconv.Atoi(text)
		if err != nil || n < 0 || n > 3 {
			return nil, fmt.Errorf("%w: 双点需要 0..3", ErrPointValue)
		}
		return &iec.DoublePoint{IOA: ioa, Val: uint8(n)}, nil
	case station.KindStep:
		n, err := strconv.Atoi(text)
		if err != nil || n < -64 || n > 63 {
			return nil, fmt.Errorf("%w: 步位置需要 -64..63", ErrPointValue)
		}
		return &iec.StepPosition{IOA: ioa, Val: int8(n)}, nil
	case station.KindBits:
		n, err := strconv.ParseUint(strings.TrimPrefix(text, "0x"), 16, 32)
		if err != nil {
			n, err = strconv.ParseUint(text, 10, 32)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: 32 位串需要整数或 0x 十六进制", ErrPointValue)
		}
		return &iec.Bitstring32{IOA: ioa, Val: uint32(n)}, nil
	case station.KindNormalized:
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: 归一化需要数字", ErrPointValue)
		}
		// The wire carries a 16-bit fraction: -1..1 maps to -32767..32767.
		v := f * 32767
		if v > 32767 {
			v = 32767
		}
		if v < -32768 {
			v = -32768
		}
		return &iec.Normalized{IOA: ioa, Val: int16(v)}, nil
	case station.KindScaled:
		n, err := strconv.Atoi(text)
		if err != nil || n < -32768 || n > 32767 {
			return nil, fmt.Errorf("%w: 标度化需要 -32768..32767", ErrPointValue)
		}
		return &iec.Scaled{IOA: ioa, Val: int16(n)}, nil
	case station.KindFloat:
		f, err := strconv.ParseFloat(text, 32)
		if err != nil {
			return nil, fmt.Errorf("%w: 短浮点需要数字", ErrPointValue)
		}
		return &iec.Float{IOA: ioa, Val: float32(f)}, nil
	case station.KindCounter:
		n, err := strconv.Atoi(text)
		// A counter is a 32-bit field: an unbounded Atoi would wrap silently and
		// hand the station a value the operator never typed.
		if err != nil || n < -2147483648 || n > 2147483647 {
			return nil, fmt.Errorf("%w: 计数需要 -2147483648..2147483647", ErrPointValue)
		}
		return &iec.Counter{IOA: ioa, Count: int32(n)}, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrPointValue, kind)
}

// Options configures the simulated outstation.
type Options struct {
	// Addr is the listen address. Empty means DefaultAddr; port 0 asks the
	// kernel, which is what a test uses.
	Addr string
	// CA is the common address this station answers.
	CA uint16
	// Profile is the link profile. Zero means profile.IEC104.
	Profile profile.Profile
	// Points is the initial point table.
	Points []Point
	// Files backs file transfer 120-127. Nil answers NO_DATA.
	Files station.FileProvider
	// QueueSize bounds the outbound queue. Zero uses g60870's default, which
	// drops the frames of a large answer: a simulator serving big files needs a
	// queue sized for them.
	QueueSize int
	// SelectBeforeOperate makes a command need select-then-execute. The default
	// is direct execute, which is what a simulation of a simple station wants.
	SelectBeforeOperate bool
	// MaxMasters is how many masters may be connected at once. Zero means no
	// ceiling. A master past it is disconnected on accept, and the sessions
	// already served are left alone: the ceiling refuses the new one, it does
	// not evict an old one.
	MaxMasters int
	// Clock is the served station's clock policy: whether a C_CS_NA_1
	// request adjusts the station clock or only records the deviation, and
	// which clock that deviation is measured on. The zero value records
	// every request against the process's wall clock and never moves it; a
	// test injects a virtual clock here so a three-minute offset is a value
	// it sets, not a wait it sleeps through.
	Clock station.ClockOptions
	// Observe hears every inbound ASDU, tagged with the master that sent it.
	// Nil observes nothing. It runs on the session's goroutine, so a slow
	// observer slows that master and nobody else.
	Observe func(Event)
	// Logger receives protocol chatter. Nil discards it.
	Logger *slog.Logger
}

// Event is one thing a master did, as the window reports it. The master is the
// label of the connection that sent the frame: the order of acceptance, which is
// what an operator watching "master A" and "master B" reads.
type Event struct {
	// Master is A, B, C… in the order the masters were accepted.
	Master string
	// Interrogated is how many objects this ASDU asked for, when it is an
	// interrogation: zero for anything else.
	Interrogated int
	// Written is the point a command set, when this ASDU is an execute: zero
	// otherwise. A select carries the same object and is not a write.
	Written uint32
	// Rule is true for an event a rule caused rather than a master: the parties
	// drawing a source column need the difference, and a frame does not carry it.
	// RuleIOA is the point the rule moved.
	Rule    bool
	RuleIOA uint32
}

// Outstation is the simulator: a listener, the point table the operator edits,
// and the sessions it serves. It is safe for concurrent use: the pane edits the
// table from the UI thread while the station goroutines serve a master.
type Outstation struct {
	opts Options
	fl   iec.FieldLengths
	log  *slog.Logger

	ln     *apci.Listener
	addr   string
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	closed   bool
	points   []Point
	sessions []*station.Outstation
	served   int
	// pending counts the connections accepted but not yet in sessions: the
	// ceiling has to see them, or two masters arriving together both read the
	// same free slot.
	pending int
	// refused counts the masters the ceiling turned away, and refusedAt is the
	// ceiling that did it. The window draws them: a silent refusal is a master
	// that "just does not work".
	refused   int
	refusedAt int
	// labels ties a session to the letter it was accepted under, so an observer
	// and the window name the same master.
	labels map[*station.Outstation]string
	// last is the newest interrogation answer: how many objects it carried.
	last      int
	lastPoint uint32
	// rules counts what the rule runner has done, for the pane's "running" line.
	rules struct {
		fired atomic.Uint64
		ticks atomic.Uint64
		// next is each rule's next turn, by index. It is the schedule the
		// runner keeps: a rule's period is a state, not something recomputed
		// from the wall clock each wake.
		mu   sync.Mutex
		next []time.Time
	}
}

// Listen starts the simulated outstation. The bound address is read back, so a
// caller never assumes the port it asked for.
func Listen(ctx context.Context, opts Options) (*Outstation, error) {
	if len(opts.Points) == 0 {
		return nil, ErrNoPointTable
	}
	if opts.Profile == (profile.Profile{}) {
		opts.Profile = profile.IEC104
	}
	if err := opts.Profile.Validate(); err != nil {
		return nil, err
	}
	if opts.Addr == "" {
		opts.Addr = DefaultAddr
	}
	if opts.CA == 0 {
		opts.CA = 1
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	for _, p := range opts.Points {
		if _, err := preparePoint(p); err != nil {
			return nil, err
		}
	}

	runCtx, cancel := context.WithCancel(ctx)
	o := &Outstation{opts: opts, fl: opts.Profile.Fields(), log: logger, cancel: cancel, points: clonePoints(opts.Points)}

	ln, err := apci.Listen(runCtx, opts.Addr, apci.Options{
		Profile: opts.Profile,
		Fields:  o.fl,
		Logger:  logger,
	}, func(c *apci.Conn) { o.serve(runCtx, c) })
	if err != nil {
		cancel()
		return nil, fmt.Errorf("sim: listen on %s: %w", opts.Addr, err)
	}
	o.ln, o.addr = ln, ln.Addr().String()
	return o, nil
}

// serve wires one accepted master to a station carrying this simulator's point
// table.
func (o *Outstation) serve(ctx context.Context, c *apci.Conn) {
	o.wg.Add(1)
	defer o.wg.Done()

	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		_ = c.Close()
		return
	}
	// The ceiling is judged before the session is made: a master that will not
	// be served should not see a link come up first. The masters already
	// connected are untouched by it.
	if max := o.opts.MaxMasters; max > 0 && len(o.sessions)+o.pending >= max {
		o.refused++
		o.refusedAt = max
		o.mu.Unlock()
		_ = c.Close()
		return
	}
	o.pending++
	// The slot is reserved until the session is in the list; every path out of
	// this function before that has to release it.
	inList := false
	defer func() {
		if inList {
			return
		}
		o.mu.Lock()
		o.pending--
		o.mu.Unlock()
	}()
	points := clonePoints(o.points)
	o.mu.Unlock()

	// The letter belongs to the connection, and it is decided before the
	// session exists: an observer that asked for it later would race the first
	// frame the master sends.
	label := o.acceptLabel()

	var observe func(*iec.ASDU)
	if o.opts.Observe != nil {
		observe = func(a *iec.ASDU) { o.observed(label, a) }
	}
	st, err := station.NewOutstation(c, station.OutstationOptions{
		CA:        o.opts.CA,
		Profile:   o.opts.Profile,
		Fields:    o.fl,
		Files:     o.opts.Files,
		QueueSize: o.opts.QueueSize,
		Command:   station.CommandOptions{Mode: o.commandMode()},
		Clock:     o.opts.Clock,
		OnASDU:    observe,
	})
	if err != nil {
		o.log.Warn("sim: outstation", "error", err)
		_ = c.Close()
		return
	}
	for _, p := range points {
		if err := st.Store().Add(station.Point{IOA: p.IOA, Kind: p.Kind, Value: p.Value, Group: p.Group}); err != nil {
			o.log.Warn("sim: point", "ioa", p.IOA, "error", err)
		}
	}

	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		_ = c.Close()
		return
	}
	o.sessions = append(o.sessions, st)
	o.pending--
	inList = true
	if o.labels == nil {
		o.labels = make(map[*station.Outstation]string)
	}
	o.labels[st] = label
	o.served++
	o.mu.Unlock()

	defer func() {
		o.mu.Lock()
		for i, cur := range o.sessions {
			if cur == st {
				o.sessions = append(o.sessions[:i], o.sessions[i+1:]...)
				break
			}
		}
		delete(o.labels, st)
		o.mu.Unlock()
		_ = st.Close()
	}()
	// Run blocks for the life of the session: Start would return at once and
	// the deferred Close would then tear the link down under the master that
	// just dialled in.
	_ = st.Run(ctx)
}

// acceptLabel gives the arriving connection the next free letter. It is taken
// under the lock that owns the session list, so two masters accepted at once
// never share a letter.
func (o *Outstation) acceptLabel() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	taken := make(map[string]bool, len(o.labels))
	for _, l := range o.labels {
		taken[l] = true
	}
	for i := 1; i <= 26; i++ {
		l := string(rune('A' + (i-1)%26))
		if !taken[l] {
			return l
		}
	}
	// Past 26 masters there is no letter left; the number keeps them apart.
	return fmt.Sprintf("%d", len(o.labels)+1)
}

// observed records what one inbound ASDU asked for and hands it to the caller's
// observer.
//
// An interrogation is counted here rather than read off the answer frames: the
// answer is built from the point table, so the count the operator sees has to
// come from the same table the station answered with.
func (o *Outstation) observed(label string, a *iec.ASDU) {
	ev := Event{Master: label}
	switch {
	case a.Type == iec.CICNA1:
		ev.Interrogated = o.interrogationCount(a)
	case a.Type.IsCommand():
		if ioa, ok := executedIOA(a); ok {
			ev.Written = ioa
		}
	}
	o.mu.Lock()
	if ev.Interrogated > 0 {
		o.last = ev.Interrogated
	}
	if ev.Written != 0 {
		o.lastPoint = ev.Written
	}
	o.mu.Unlock()
	if o.opts.Observe != nil {
		o.opts.Observe(ev)
	}
}

// interrogationCount is how many objects the station will answer this request
// with: every point in the requested group, or the whole table for a station
// interrogation. It reads the same table the answer is built from.
func (o *Outstation) interrogationCount(a *iec.ASDU) int {
	qoi := uint8(0)
	if len(a.Objects) == 1 {
		if in, ok := a.Objects[0].(*iec.Interrogation); ok {
			qoi = in.QOI
		}
	}
	o.mu.Lock()
	points := clonePoints(o.points)
	o.mu.Unlock()
	if qoi == 20 || qoi == 0 {
		return len(points)
	}
	n := 0
	for _, p := range points {
		if qoi >= 20 && uint8(p.Group) == qoi-19 {
			n++
		}
	}
	if n == 0 {
		return len(points)
	}
	return n
}

// executedIOA is the point a command acts on, when the command is an execute. A
// select carries the same object and changes nothing, so it is not a write.
func executedIOA(a *iec.ASDU) (uint32, bool) {
	if len(a.Objects) != 1 {
		return 0, false
	}
	switch obj := a.Objects[0].(type) {
	case *iec.SingleCommand:
		if obj.Qual.Select {
			return 0, false
		}
	case *iec.DoubleCommand:
		if obj.Qual.Select {
			return 0, false
		}
	case *iec.RegulatingStep:
		if obj.Qual.Select {
			return 0, false
		}
	case *iec.Setpoint:
		if obj.Qual.Select {
			return 0, false
		}
	default:
		return 0, false
	}
	return a.Objects[0].Addr(), true
}

// LastInterrogation is how many objects the newest answer carried, and
// LastWrite is the point the newest execute set.
func (o *Outstation) LastInterrogation() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.last
}

// LastWrite is the point the newest execute set, zero when none has.
func (o *Outstation) LastWrite() uint32 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.lastPoint
}

// LastClock is the newest served session's clock exchange: the station's own
// time when the request arrived, the time the master asked for, and the
// deviation between them. Zero when no master has sent C_CS_NA_1 yet.
//
// It is the station side of the answer. A master only sees its own time tag
// echoed back, so a window that wants to say what the station's clock reads
// has to ask the station it runs, which is what this is for.
func (o *Outstation) LastClock() station.ClockResult {
	o.mu.Lock()
	var st *station.Outstation
	if n := len(o.sessions); n > 0 {
		st = o.sessions[n-1]
	}
	o.mu.Unlock()
	if st == nil {
		return station.ClockResult{}
	}
	return st.LastClock()
}

// commandMode maps the select-before-operate switch onto g60870's mode.
func (o *Outstation) commandMode() station.CommandMode {
	if o.opts.SelectBeforeOperate {
		return station.SelectBeforeOperate
	}
	return station.DirectExecute
}

// Addr reports the address the kernel bound.
func (o *Outstation) Addr() string { return o.addr }

// CA reports the common address this station answers.
func (o *Outstation) CA() uint16 { return o.opts.CA }

// Points returns a copy of the point table as the operator authored it.
func (o *Outstation) Points() []Point {
	o.mu.Lock()
	defer o.mu.Unlock()
	return clonePoints(o.points)
}

// Point returns one row of the authored table.
func (o *Outstation) Point(ioa uint32) (Point, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, p := range o.points {
		if p.IOA == ioa {
			return p, true
		}
	}
	return Point{}, false
}

// SetPoint adds or updates one row and pushes the change into every live
// session, so an edit made while a master is connected is answered immediately.
func (o *Outstation) SetPoint(p Point) error {
	prepared, err := preparePoint(p)
	if err != nil {
		return err
	}
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return ErrClosed
	}
	replaced := false
	for i := range o.points {
		if o.points[i].IOA == prepared.IOA {
			o.points[i] = prepared
			replaced = true
			break
		}
	}
	if !replaced {
		o.points = append(o.points, prepared)
		sortPoints(o.points)
	}
	sessions := slices.Clone(o.sessions)
	o.mu.Unlock()

	var errs error
	for _, st := range sessions {
		if _, ok := st.Store().Get(prepared.IOA); ok {
			if err := st.Store().Set(station.Point{
				IOA: prepared.IOA, Kind: prepared.Kind, Value: prepared.Value, Group: prepared.Group,
			}); err != nil {
				errs = errors.Join(errs, err)
			}
			continue
		}
		if err := st.Store().Add(station.Point{
			IOA: prepared.IOA, Kind: prepared.Kind, Value: prepared.Value, Group: prepared.Group,
		}); err != nil {
			errs = errors.Join(errs, err)
		}
	}
	return errs
}

// preparePoint validates one row without needing a live station.
func preparePoint(p Point) (Point, error) {
	if p.Group < 1 || p.Group > station.GroupCount {
		return Point{}, fmt.Errorf("sim: point %d: interrogation group %d is outside 1..%d", p.IOA, p.Group, station.GroupCount)
	}
	if p.Kind == 0 {
		return Point{}, fmt.Errorf("sim: point %d: no kind", p.IOA)
	}
	if p.Value == nil {
		return Point{}, fmt.Errorf("%w: point %d carries no value", ErrPointValue, p.IOA)
	}
	// The store is the authority on whether the pair is usable: it is the same
	// check the station will make when it answers.
	probe := station.NewStore(1)
	if err := probe.Add(station.Point{IOA: p.IOA, Kind: p.Kind, Value: p.Value, Group: p.Group}); err != nil {
		return Point{}, fmt.Errorf("sim: point %d: %w", p.IOA, err)
	}
	got, ok := probe.Get(p.IOA)
	if !ok {
		return Point{}, fmt.Errorf("sim: point %d was rejected", p.IOA)
	}
	// Forced is the caller's flag, not the store's: the probe checks the value,
	// and dropping the flag here would silently un-force a point on its next
	// write, which is exactly when a force matters.
	return Point{IOA: got.IOA, Kind: got.Kind, Value: got.Value, Group: got.Group, Forced: p.Forced}, nil
}

// Sessions reports how many masters are connected right now.
func (o *Outstation) Sessions() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.sessions)
}

// Refusals reports how many masters the ceiling turned away and the ceiling
// that did it (0 when none is configured). The window draws it, because a
// master that is refused without a word looks like a broken address.
func (o *Outstation) Refusals() (count, ceiling int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.refused, o.refusedAt
}

// Served reports how many masters have connected since Listen.
func (o *Outstation) Served() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.served
}

// Stats sums the counters of the live sessions, so the pane can show that a
// master interrogated the table rather than only that the link came up.
func (o *Outstation) Stats() station.Stats {
	o.mu.Lock()
	sessions := slices.Clone(o.sessions)
	o.mu.Unlock()

	var sum station.Stats
	for _, st := range sessions {
		s := st.Stats()
		sum.Recv += s.Recv
		sum.Sent += s.Sent
		sum.Decode += s.Decode
		sum.Send += s.Send
		sum.Unhandled += s.Unhandled
		sum.OtherCA += s.OtherCA
		sum.Changes += s.Changes
		sum.Rejected += s.Rejected
		sum.Dropped += s.Dropped
	}
	return sum
}

// LivePoints returns the table of the newest live session: what the station
// actually holds, after any command a master sent. Empty when nobody is
// connected.
func (o *Outstation) LivePoints() []station.Point {
	o.mu.Lock()
	var st *station.Outstation
	if n := len(o.sessions); n > 0 {
		st = o.sessions[n-1]
	}
	o.mu.Unlock()
	if st == nil {
		return nil
	}
	return st.Store().Snapshot()
}

// Close stops listening and closes every served session.
func (o *Outstation) Close() error {
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return nil
	}
	o.closed = true
	ln := o.ln
	sessions := slices.Clone(o.sessions)
	o.mu.Unlock()

	if ln != nil {
		_ = ln.Close()
	}
	if o.cancel != nil {
		o.cancel()
	}
	for _, st := range sessions {
		_ = st.Close()
	}
	o.wg.Wait()
	return nil
}

// clonePoints copies a table so a caller never shares a value with the model.
func clonePoints(in []Point) []Point {
	out := make([]Point, len(in))
	for i, p := range in {
		out[i] = p.Clone()
	}
	return out
}

// sortPoints keeps the authored order ascending by address, which is the order
// g60870 answers an interrogation in.
func sortPoints(ps []Point) {
	for i := 1; i < len(ps); i++ {
		for j := i; j > 0 && ps[j].IOA < ps[j-1].IOA; j-- {
			ps[j], ps[j-1] = ps[j-1], ps[j]
		}
	}
}

// small delay helper kept out of the patrol file so both files read the same.
func sleepFor(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
