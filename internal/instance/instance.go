// Package instance owns the protocol endpoints the window runs: the list, the
// lifecycle, and the reservation of the port or serial line behind each one.
//
// One instance is one endpoint — a role fixed at creation, a protocol, a carrier
// and a data directory — and no mutable state is shared between two of them
// (F12.2). A 104 slave serves the simulator behind its port (S4); a 104 master
// dials and hands the link to the session; a 101 line opens its serial node. The
// point table and the frames stay the simulator's and the session's business, so
// no protocol code lives here.
package instance

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/iecscope/internal/sim"
)

// The ceiling's bounds: F12.3 fixes 10 as the default and 50 as the hard top. A
// configured value outside them falls back to the default rather than refusing
// to start, which is what the breakdown asks for.
const (
	DefaultCeiling = 10
	MinCeiling     = 1
	MaxCeiling     = 50
)

// Parities a 101 line can carry, in the order the form draws them.
const (
	ParityNone = iota
	ParityEven
	ParityOdd
)

// dialTimeout bounds a master's first connection attempt. It is the only call in
// this package that waits, and the window runs it off the frame.
const dialTimeout = 3 * time.Second

// Role is what an instance is on the wire. F12.4 fixes it at creation: there is
// no runtime switch, because a role change is a different endpoint.
type Role string

// The two roles.
const (
	Master Role = "master"
	Slave  Role = "slave"
)

// Proto is the transmission an instance speaks.
type Proto string

// The two protocols.
const (
	Proto104 Proto = "104"
	Proto101 Proto = "101"
)

// Block is one type block of the instance's own point table, as the dataset
// described it. It is a copy: nothing here points into the library.
type Block struct {
	Type   string  `json:"type"`
	From   uint32  `json:"from"`
	To     uint32  `json:"to"`
	Points []Point `json:"points"`
}

// Point is one information object of an instance's table.
type Point struct {
	IOA     uint32  `json:"ioa"`
	Name    string  `json:"name,omitempty"`
	Value   string  `json:"value,omitempty"`
	Quality uint8   `json:"quality,omitempty"`
	Rule    *Rule   `json:"rule,omitempty"`
	Fixed   float64 `json:"fixed,omitempty"`
}

// Rule is one rule the dataset configured: the point it moves, how often, and
// what it does. It mirrors sim.Rule, which is what runs it.
type Rule struct {
	IOA   uint32  `json:"ioa"`
	Every int64   `json:"every"` // nanoseconds
	Op    string  `json:"op"`
	Step  float64 `json:"step,omitempty"`
	Fixed float64 `json:"fixed,omitempty"`
}

// State is one word of the lifecycle vocabulary the contract declares (F12.1).
// The strings are the contract's, verbatim, because the list draws them as they
// are: they are machine words, not prose, and read the same in both languages.
type State string

// The states an instance can be in.
const (
	Idle       State = "idle"
	Starting   State = "starting"
	Listening  State = "listening"
	Connecting State = "connecting"
	Ready      State = "ready"
	Degraded   State = "degraded"
	Paused     State = "paused"
	Failed     State = "failed"
	Closed     State = "closed"
)

// Running reports whether the state holds the endpoint: exactly the states in
// which this instance has the port or the serial line open. Two running
// instances may not share either (F14.2).
func (s State) Running() bool {
	switch s {
	case Starting, Listening, Connecting, Ready, Degraded, Paused:
		return true
	default:
		return false
	}
}

// transitions is the lifecycle the contract draws, plus the edges Stop needs to
// take an instance in any state back to idle. Anything else is refused: a state
// that could be reached from anywhere would let the window claim a listening
// station that never listened.
var transitions = map[State][]State{
	Idle:       {Starting, Connecting},
	Starting:   {Listening, Failed, Closed},
	Connecting: {Ready, Failed, Closed},
	Listening:  {Closed},
	Ready:      {Closed},
	Degraded:   {Closed},
	Paused:     {Closed},
	Failed:     {Idle},
	Closed:     {Idle},
}

// Errors a caller can tell apart without reading the message.
var (
	ErrNotFound  = errors.New("instance: no such instance")
	ErrCeiling   = errors.New("instance: the ceiling is reached")
	ErrDuplicate = errors.New("instance: that name is taken")
	ErrReserved  = errors.New("instance: the endpoint is in use")
	ErrRunning   = errors.New("instance: it is running")
	ErrSpec      = errors.New("instance: the specification is not valid")
)

// Spec is what an instance is made of: everything the wizard asks for, in the
// terms the carrier uses.
type Spec struct {
	Name  string
	Role  Role
	Proto Proto

	// The 104 carrier: a station listens on Host:Port, a master dials it. OA is
	// the originator a master sends in its frames; F12.4 asks for it on the form,
	// so it is kept with the instance rather than dropped on the floor.
	Host string
	Port int
	OA   int

	// The 101 line. DataBits is on the form even though the profile the link
	// procedures run with is fixed at eight: the field is what the operator
	// reads, and a form that hides it would be lying about the line.
	Device   string
	Baud     int
	DataBits int
	Parity   int
	Stop     int
	LinkAddr int
	Balanced bool

	CA uint16
	// Dataset is the dataset's name — slice 1 stores the name and nothing else;
	// F13.4 copies the point table when it lands.
	Dataset string
	// Rules are what the dataset configured for this instance (S5). Empty means
	// the points only change when a master writes them — an instance that grew
	// rules nobody configured would take away the operator's ability to say
	// whether a rule or a master moved a value.
	Rules []Rule
	// Blocks is the point table the dataset carried, copied at creation (S6.4).
	// A copy, not a reference: the library may change afterwards and this
	// instance keeps the device it was built as.
	Blocks []Block
}

// Instance is one row of the list. It is a snapshot: List and Get hand out
// copies, so a pane reads a value the manager has stopped writing.
type Instance struct {
	ID       string
	Spec     Spec
	State    State
	Endpoint string
	Points   int
	Masters  int
	// Rules is how many rules this instance's dataset configured and the station
	// is running (S5.1). Zero means the points only move when a master writes.
	Rules   int
	DataDir string
	// StartedAt is when the current run began: the overview reads it as 启动时间,
	// and it is zero for an instance that has not started since it was created.
	// It is stamped by move, not by the caller, so every path that starts an
	// instance records the same thing.
	StartedAt time.Time
	// LastError is why the last start failed; empty while the instance is fine.
	LastError string
}

// clone is the copy List and Get return.
func (i *Instance) clone() *Instance {
	c := *i
	return &c
}

// runtime is the endpoint an instance holds while it runs: the listener, the
// serial node, or nothing for a master whose link is the session's to keep.
type runtime struct {
	sim   *sim.Outstation
	file  *os.File
	rules int
}

func (r *runtime) close() {
	if r.sim != nil {
		_ = r.sim.Close()
	}
	if r.file != nil {
		_ = r.file.Close()
	}
}

// masters is how many masters the station currently answers. It is read on every
// list frame, so it takes the simulator's lock rather than a cached copy: a count
// that only moved when someone remembered to refresh it is a count the operator
// cannot trust.
func (r *runtime) masters() int {
	if r == nil || r.sim == nil {
		return 0
	}
	return r.sim.Sessions()
}

// points is how many information objects the station holds. Read from the
// simulator for the same reason as masters: the station's table is the truth,
// and a copy of its size goes stale the moment a point is added.
func (r *runtime) points() int {
	if r == nil || r.sim == nil {
		return 0
	}
	return len(r.sim.Points())
}

// Manager owns the list. It is the only writer of an instance's state, and every
// read the window makes goes through it under its own lock, so a pane never has
// to think about the goroutine that is opening a port.
type Manager struct {
	mu      sync.Mutex
	root    string
	ceiling int
	nextID  int
	list    []*Instance
	run     map[string]*runtime
	// loadErr is why the last restore found nothing usable, if it did (S12).
	loadErr error
	// observe hears what a station's masters did (S4.2, S4.3). It is set by the
	// window, which is the only party that can draw the answer.
	observe func(OutstationEvent)
	// lastOpen is the instance the window left on, so the next launch reopens
	// there instead of asking the operator to find their place again. It is the
	// list's state, not an instance's: an instance deleted between runs simply
	// stops being the answer.
	lastOpen string
}

// LastOpen names the instance the window was on when it last closed. An empty
// answer means there is nothing to reopen.
func (m *Manager) LastOpen() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastOpen
}

// SetLastOpen remembers the instance the window is on. A name that is not in the
// list is dropped rather than stored: the next launch would otherwise reopen a
// row that is gone.
func (m *Manager) SetLastOpen(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastOpen == id {
		return
	}
	if id != "" && m.findByID(id) == nil {
		id = ""
	}
	m.lastOpen = id
	_ = m.persist()
}

// NewManager returns the list of one data root. An empty root keeps the
// instances in memory only; the window always passes the directory the
// configuration lives in, and a manager built without one is for tests.
func NewManager(root string, ceiling int) *Manager {
	if ceiling < MinCeiling || ceiling > MaxCeiling {
		ceiling = DefaultCeiling
	}
	m := &Manager{root: root, ceiling: ceiling, nextID: 1, run: map[string]*runtime{}}
	// The list is on disk from the previous run: restore it before the window
	// exists, so a caller never sees a half-filled manager.
	m.restore()
	return m
}

// Root is the data root the instances' directories live under.
func (m *Manager) Root() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.root
}

// SetRoot points the list at another data root (F9.6). Instances that already
// exist keep the directory they were made in: it is stored with the row, not
// recomputed from the root, so a root change reaches the next create only.
// The list itself moves to the new root, so the next start reads it there.
//
// An unusable root is refused and the old one kept: a settings file that points
// at a directory the app cannot write would otherwise lose the list.
func (m *Manager) SetRoot(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("%w: the data root cannot be empty", ErrSpec)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("instance: %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.root
	m.root = dir
	if err := m.persist(); err != nil {
		m.root = old
		return err
	}
	return nil
}

// Ceiling is how many instances may exist at once.
func (m *Manager) Ceiling() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ceiling
}

// SetCeiling changes the ceiling. Lowering it below the current count kills
// nothing: the instances that exist keep running and stopping, and only the next
// create is refused (F12.3).
func (m *Manager) SetCeiling(n int) error {
	if n < MinCeiling || n > MaxCeiling {
		return fmt.Errorf("%w: the ceiling is %d–%d, not %d", ErrSpec, MinCeiling, MaxCeiling, n)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ceiling = n
	return m.persist()
}

// NextDir is the data directory the next instance will get, so the wizard can
// show it before the instance exists.
func (m *Manager) NextDir() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.root == "" {
		return ""
	}
	return filepath.Join(m.root, "inst-"+strconv.Itoa(m.nextID))
}

// Create adds an instance in idle. The directory is named after the ID, not the
// display name, so renaming never moves a byte.
func (m *Manager) Create(spec Spec) (*Instance, error) {
	spec, err := normalize(spec)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.find(spec.Name) != nil {
		return nil, fmt.Errorf("%w: %q", ErrDuplicate, spec.Name)
	}
	id := "inst-" + strconv.Itoa(m.nextID)
	m.nextID++

	dir := ""
	if m.root != "" {
		dir = filepath.Join(m.root, id)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("instance: %w", err)
		}
	}
	inst := &Instance{ID: id, Spec: spec, State: Idle, Endpoint: endpoint(spec), DataDir: dir}
	m.list = append(m.list, inst)
	// A create that is not written down is a create the next start forgets, so
	// the write is part of the create rather than a step after it.
	if err := m.persist(); err != nil {
		m.list = m.list[:len(m.list)-1]
		m.nextID--
		return nil, err
	}
	return inst.clone(), nil
}

// Duplicate copies an instance's specification into a new idle row. The role is
// fixed at creation (F12.4), so a copy is the only way to get a second instance
// of the same shape: the copy gets a name of its own, and a station's listening
// port moves to one no other instance holds, so both can run at once. A master
// keeps its host and port — it dials the same station.
//
// The ceiling is the window's to enforce, as it is for the plus and the wizard.
func (m *Manager) Duplicate(id string) (*Instance, error) {
	m.mu.Lock()
	src := m.findByID(id)
	if src == nil {
		m.mu.Unlock()
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	spec := copySpec(src.Spec)
	spec.Name = m.uniqueName(src.Spec.Name)
	if spec.Proto == Proto104 && spec.Role == Slave {
		spec.Port = m.freePortFrom(src.Spec.Port)
	}
	m.mu.Unlock()
	return m.Create(spec)
}

// copySpec copies the slices: two instances may not share a point table, or an
// edit of one would change the other behind the manager's back.
func copySpec(spec Spec) Spec {
	spec.Rules = slices.Clone(spec.Rules)
	blocks := spec.Blocks
	spec.Blocks = make([]Block, len(blocks))
	for i, b := range blocks {
		b.Points = slices.Clone(b.Points)
		spec.Blocks[i] = b
	}
	return spec
}

// uniqueName is name, or the first "name N" no instance has. The caller holds
// m.mu.
func (m *Manager) uniqueName(name string) string {
	if m.find(name) == nil {
		return name
	}
	for n := 2; ; n++ {
		cand := name + " " + strconv.Itoa(n)
		if m.find(cand) == nil {
			return cand
		}
	}
}

// freePortFrom is the first port above from that no instance holds, wrapping
// once. It only knows the list: a port another program holds is refused at
// start, with its own message. The caller holds m.mu.
func (m *Manager) freePortFrom(from int) int {
	for off := 1; off < 65536; off++ {
		p := (from+off-1)%65535 + 1
		taken := false
		for _, inst := range m.list {
			if inst.Spec.Proto == Proto104 && inst.Spec.Port == p {
				taken = true
				break
			}
		}
		if !taken {
			return p
		}
	}
	return from
}

// List is the whole list in creation order, as snapshots.
func (m *Manager) List() []*Instance {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Instance, len(m.list))
	for i, inst := range m.list {
		out[i] = m.snapshot(inst)
	}
	return out
}

// Get is one instance, as a snapshot.
func (m *Manager) Get(id string) (*Instance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	inst := m.findByID(id)
	if inst == nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return m.snapshot(inst), nil
}

// snapshot copies one row and fills the counts that live on its endpoint rather
// than on the row. The master count is the station's, read while the manager's
// lock is held so the copy is consistent: a count read after the copy could name
// a master the row no longer has.
func (m *Manager) snapshot(inst *Instance) *Instance {
	c := inst.clone()
	if rt := m.run[inst.ID]; rt != nil {
		c.Masters = rt.masters()
		c.Rules = rt.rules
		// The point count lives on the running station, not on the row: a
		// snapshot that left it zero made the overview read "0 点" for a
		// station answering with a full table.
		c.Points = rt.points()
	}
	return c
}

// Rename changes the display name. The name is what the list shows; the
// directory stays where the ID put it.
func (m *Manager) Rename(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: a name is required", ErrSpec)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	inst := m.findByID(id)
	if inst == nil {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if other := m.find(name); other != nil && other.ID != id {
		return fmt.Errorf("%w: %q", ErrDuplicate, name)
	}
	inst.Spec.Name = name
	// The name is in the file; the directory is not touched, because it was
	// named after the ID when the instance was created (S12).
	return m.persist()
}

// Remove drops an instance. A running one is refused rather than stopped
// silently: the operator asked to delete a row, not to close an endpoint.
func (m *Manager) Remove(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inst := m.findByID(id)
	if inst == nil {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if inst.State.Running() {
		return fmt.Errorf("%w: %s is %s", ErrRunning, inst.Spec.Name, inst.State)
	}
	if _, ok := m.run[id]; ok {
		return fmt.Errorf("%w: %s is %s", ErrRunning, inst.Spec.Name, inst.State)
	}
	m.list = slices.DeleteFunc(m.list, func(other *Instance) bool { return other.ID == id })
	// A removed row cannot stay the remembered one: LastOpen must never name a
	// row Get cannot return, in this run or the next (restore drops it too).
	if m.lastOpen == id {
		m.lastOpen = ""
	}
	return m.persist()
}

// Start opens the endpoint: a station listens, a master dials, a 101 line opens
// its node. A refusal from another instance is reported without touching the
// state; a refusal from the operating system leaves the row failed with the
// reason (F14.2 draws that line).
func (m *Manager) Start(ctx context.Context, id string) error {
	m.mu.Lock()
	inst := m.findByID(id)
	if inst == nil {
		m.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if inst.State != Idle {
		state, name := inst.State, inst.Spec.Name
		m.mu.Unlock()
		return fmt.Errorf("%w: %s is %s", ErrRunning, name, state)
	}
	if owner, ok := m.conflict(inst); ok {
		held := held(inst.Spec)
		m.mu.Unlock()
		return fmt.Errorf("%w: %s is held by %s", ErrReserved, held, owner)
	}
	// A station goes idle → starting → listening; a master idle → connecting →
	// ready. The two roads are the contract's, and neither passes through the
	// other's states.
	first, next := Starting, Listening
	if inst.Spec.Role == Master {
		first, next = Connecting, Ready
	}
	if err := move(inst, first); err != nil {
		m.mu.Unlock()
		return err
	}
	m.mu.Unlock()

	// The call that waits happens outside the lock: a dial may take the three
	// seconds of dialTimeout, and the frame must keep drawing.
	rt, err := openEndpoint(ctx, inst.Spec, func() func(OutstationEvent) { return m.observeFn(inst.ID) })

	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		inst.LastError = err.Error()
		_ = move(inst, Failed)
		return fmt.Errorf("instance: %s: %w", inst.Spec.Name, err)
	}
	inst.LastError = ""
	m.run[id] = rt
	if err := move(inst, next); err != nil {
		rt.close()
		delete(m.run, id)
		_ = move(inst, Failed)
		return err
	}
	return nil
}

// StationPoints is the table a running station holds now, after any command a
// master sent. An instance that is not a running station answers nil, which the
// points pane draws as its empty state.
func (m *Manager) StationPoints(id string) []sim.Point {
	m.mu.Lock()
	rt := m.run[id]
	m.mu.Unlock()
	if rt == nil || rt.sim == nil {
		return nil
	}
	return rt.sim.Points()
}

// StationPoint is one point of a running station, by address. The points pane
// reads one row per frame to keep its values live, and a whole-table copy per
// row would be the table's size against itself; the second return is false when
// the instance is not a running station or holds no such address.
func (m *Manager) StationPoint(id string, ioa uint32) (sim.Point, bool) {
	m.mu.Lock()
	rt := m.run[id]
	m.mu.Unlock()
	if rt == nil || rt.sim == nil {
		return sim.Point{}, false
	}
	return rt.sim.Point(ioa)
}

// observeFn binds the manager's observer to one instance, so the window receives
// events already tagged with the row they belong to.
//
// It is read at event time, not captured at start time: a window that installs
// its observer after the instance is running still hears every later event.
func (m *Manager) observeFn(id string) func(OutstationEvent) {
	m.mu.Lock()
	fn := m.observe
	m.mu.Unlock()
	if fn == nil {
		return nil
	}
	return func(e OutstationEvent) {
		e.InstanceID = id
		fn(e)
	}
}

// SetObserver installs the callback that hears what a station's masters did
// (S4.2, S4.3). Nil turns it off. It is safe to call before any instance starts.
func (m *Manager) SetObserver(fn func(OutstationEvent)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.observe = fn
}

// Stop closes the endpoint and returns the instance to idle. Stopping an idle
// instance is not an error: a repeated press has nothing left to do.
func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	inst := m.findByID(id)
	if inst == nil {
		m.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	rt := m.run[id]
	delete(m.run, id)
	state := inst.State
	m.mu.Unlock()

	if rt != nil {
		rt.close()
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if state == Idle {
		return nil
	}
	if state != Failed && state != Closed {
		if err := move(inst, Closed); err != nil {
			return err
		}
	}
	return move(inst, Idle)
}

// PortTaken names the running instance holding a TCP port (F14.2).
func (m *Manager) PortTaken(port int) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inst := range m.list {
		if inst.Spec.Proto == Proto104 && inst.Spec.Port == port && inst.State.Running() {
			return inst.Spec.Name, true
		}
	}
	return "", false
}

// DeviceTaken names the running instance holding a serial node. A master and a
// station both count: one cable is one endpoint.
func (m *Manager) DeviceTaken(dev string) (string, bool) {
	dev = strings.TrimSpace(dev)
	if dev == "" {
		return "", false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, inst := range m.list {
		if inst.Spec.Proto == Proto101 && inst.Spec.Device == dev && inst.State.Running() {
			return inst.Spec.Name, true
		}
	}
	return "", false
}

// Close releases every endpoint the manager holds, for the window on its way
// out.
func (m *Manager) Close() error {
	m.mu.Lock()
	ids := make([]string, 0, len(m.run))
	for _, inst := range m.list {
		if _, ok := m.run[inst.ID]; ok {
			ids = append(ids, inst.ID)
		}
	}
	m.mu.Unlock()

	var errs []error
	for _, id := range ids {
		if err := m.Stop(id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// find is the name lookup; the caller holds the lock.
func (m *Manager) find(name string) *Instance {
	for _, inst := range m.list {
		if inst.Spec.Name == name {
			return inst
		}
	}
	return nil
}

// findByID is the row lookup; the caller holds the lock.
func (m *Manager) findByID(id string) *Instance {
	for _, inst := range m.list {
		if inst.ID == id {
			return inst
		}
	}
	return nil
}

// conflict names the running instance, other than this one, holding what this
// one needs.
func (m *Manager) conflict(inst *Instance) (string, bool) {
	for _, other := range m.list {
		if other.ID == inst.ID || !other.State.Running() {
			continue
		}
		if other.Spec.Proto != inst.Spec.Proto {
			continue
		}
		// A 104 master dials the port; a station takes it. Two masters may face
		// the same station, and a station beside a master on one port is the
		// loopback case — the pair that cannot coexist is two stations, which
		// would both try to bind.
		if inst.Spec.Proto == Proto104 && binds(inst.Spec) && binds(other.Spec) &&
			other.Spec.Port == inst.Spec.Port {
			return other.Spec.Name, true
		}
		// A serial node has no roles to split: opening it takes the cable, so a
		// master and a station conflict there as much as two of either.
		if inst.Spec.Proto == Proto101 && other.Spec.Device == inst.Spec.Device {
			return other.Spec.Name, true
		}
	}
	return "", false
}

// binds reports whether the instance binds the port rather than dialling it. A
// 104 station takes it; a 104 master only reaches for the far end's.
func binds(spec Spec) bool {
	return spec.Role == Slave
}

// move takes one edge of the lifecycle, or says which edge it refused.
func move(inst *Instance, to State) error {
	if slices.Contains(transitions[inst.State], to) {
		// A run's start is stamped where the edge is taken: every caller that
		// starts an instance gets the same answer, and a stop clears it so an
		// idle instance does not claim to have started at some past moment.
		switch to {
		case Starting, Connecting:
			inst.StartedAt = time.Now()
		case Idle:
			inst.StartedAt = time.Time{}
		}
		inst.State = to
		return nil
	}
	return fmt.Errorf("instance: %s cannot go from %s to %s", inst.Spec.Name, inst.State, to)
}

// held names the resource a start would take, for the refusal's message.
func held(spec Spec) string {
	if spec.Proto == Proto101 {
		return spec.Device
	}
	return endpoint(spec)
}

// endpoint is what the list shows and what the carrier opens: host:port for 104,
// the node for 101.
func endpoint(spec Spec) string {
	if spec.Proto == Proto101 {
		return spec.Device
	}
	host := spec.Host
	if host == "" {
		host = "0.0.0.0"
	}
	return net.JoinHostPort(host, strconv.Itoa(spec.Port))
}

// openEndpoint is the real open behind Start. A 104 station listens, a 104
// master dials and drops the link — the session of F1 owns the connection from
// slice 2 on — and a 101 line opens its node and keeps it, which is what stops a
// second instance from taking the same cable.
func openEndpoint(ctx context.Context, spec Spec, observe func() func(OutstationEvent)) (*runtime, error) {
	if spec.Proto == Proto101 {
		f, err := os.OpenFile(spec.Device, os.O_RDWR, 0)
		if err != nil {
			return nil, err
		}
		return &runtime{file: f}, nil
	}
	if spec.Role == Slave {
		// A station that only accepts and closes is a port nobody answers on:
		// the master dials in, sees a link, and every request times out. The
		// simulated outstation behind it is what makes the row's "listening" true.
		// The manager forwards each event; a row opened without one (a test that
		// only wants a listener) observes nothing.
		return openStation(ctx, spec, observe)
	}
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", endpoint(spec))
	if err != nil {
		return nil, err
	}
	// Slice 1 proves the master's target answers. Keeping the link would mean
	// owning a session here, which is F1's and the station's work.
	_ = conn.Close()
	return &runtime{}, nil
}

// normalize trims what a form may leave padded and fills what the carrier has a
// default for, then refuses the combinations that cannot run.
func normalize(spec Spec) (Spec, error) {
	spec.Name = strings.TrimSpace(spec.Name)
	spec.Host = strings.TrimSpace(spec.Host)
	spec.Device = strings.TrimSpace(spec.Device)
	spec.Dataset = strings.TrimSpace(spec.Dataset)

	if spec.Name == "" {
		return spec, fmt.Errorf("%w: a name is required", ErrSpec)
	}
	switch spec.Role {
	case Master, Slave:
	default:
		return spec, fmt.Errorf("%w: role %q", ErrSpec, spec.Role)
	}
	switch spec.Proto {
	case Proto104, Proto101:
	default:
		return spec, fmt.Errorf("%w: protocol %q", ErrSpec, spec.Proto)
	}
	if spec.CA < 1 {
		return spec, fmt.Errorf("%w: CA %d", ErrSpec, spec.CA)
	}

	switch spec.Proto {
	case Proto104:
		if spec.Port < 1 || spec.Port > 65535 {
			return spec, fmt.Errorf("%w: port %d", ErrSpec, spec.Port)
		}
		if spec.Role == Slave {
			// The canvas has a station listening on every interface; a master's
			// host is the station it was pointed at.
			spec.Host = "0.0.0.0"
		} else if spec.Host == "" {
			return spec, fmt.Errorf("%w: a master needs a host", ErrSpec)
		}
	case Proto101:
		if spec.Device == "" {
			return spec, fmt.Errorf("%w: a line needs a device", ErrSpec)
		}
		if spec.Baud <= 0 {
			spec.Baud = 9600
		}
		if spec.DataBits < 5 || spec.DataBits > 8 {
			spec.DataBits = 8
		}
		if spec.Parity < ParityNone || spec.Parity > ParityOdd {
			spec.Parity = ParityNone
		}
		if spec.Stop != 1 && spec.Stop != 2 {
			spec.Stop = 1
		}
		if spec.LinkAddr < 0 || spec.LinkAddr > 254 {
			return spec, fmt.Errorf("%w: link address %d", ErrSpec, spec.LinkAddr)
		}
		if spec.Balanced && spec.LinkAddr < 1 {
			return spec, fmt.Errorf("%w: balanced mode needs a link address of 1–254", ErrSpec)
		}
	}
	return spec, nil
}
