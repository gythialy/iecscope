// Package ledger holds the telegram list: a bounded ring of rows that the wire
// feeds and the view reads. It knows nothing about protocol decoding — rows are
// already summarised when they arrive.
package ledger

import (
	"slices"
	"sort"
	"sync"
	"time"
)

// Dir is the direction of a frame relative to this app.
type Dir uint8

// Directions. The zero value is invalid so an unset row is never mistaken for
// a real one.
const (
	Tx Dir = iota + 1
	Rx
)

// String returns TX or RX.
func (d Dir) String() string {
	switch d {
	case Tx:
		return "TX"
	case Rx:
		return "RX"
	default:
		return "—"
	}
}

// Row is one line in the list.
type Row struct {
	Seq uint64
	At  time.Time
	Dir Dir
	// Path names the connection the frame came through: "A" or "B" on a
	// redundant session, empty when the session has one link and there is
	// nothing to tell apart.
	Path    string
	Type    string
	Cause   string
	CA      string
	IOA     string
	Length  int
	Summary string
	Raw     []byte
	// Changed says the frame carried a value the object table did not
	// already hold. The ledger marks it, so ten identical repeats read as
	// one change and nine repeats rather than ten changes.
	Changed bool
	// Truncated says the frame's length octet claimed more bytes than
	// arrived. The row is drawn as an error and its summary says so.
	Truncated bool
}

// DefaultCapacity is the row ceiling when the caller does not choose one.
const DefaultCapacity = 50_000

// Buffer is a bounded list: past its capacity the oldest row is dropped and
// counted, so the view can say how much it is not showing.
//
// A filter hides rows; it never removes them. Every row that arrived is still
// here — the status bar's total and drop count keep counting it — and clearing
// the filter puts it back on screen.
type Buffer struct {
	mu      sync.RWMutex
	cap     int
	rows    []Row
	hidden  []bool // parallel to rows: the filter hides row i
	visible int
	filter  *compiled
	dropped uint64
	tx      uint64
	rx      uint64
	// tap receives every appended row, hidden or not. It is how a recording
	// sees the frames the list is showing.
	tap func(Row)
}

// New returns a buffer holding at most capacity rows.
func New(capacity int) *Buffer {
	if capacity <= 0 {
		capacity = DefaultCapacity
	}
	return &Buffer{
		cap:    capacity,
		rows:   make([]Row, 0, min(capacity, 4096)),
		hidden: make([]bool, 0, min(capacity, 4096)),
	}
}

// Append adds one row, dropping the oldest when full.
//
// The filter is judged here, while the row is appended, so a frame costs one
// decision at the moment it arrives and no frame re-judges the ones already
// listed.
func (b *Buffer) Append(r Row) {
	hidden := false
	b.mu.Lock()
	if b.filter != nil {
		hidden = !b.filter.match(r)
	}
	if len(b.rows) == b.cap {
		if !b.hidden[0] {
			b.visible--
		}
		// The counters follow the retained rows, not the whole session: the
		// status bar says what the window is holding, and the drop count says
		// what left it.
		switch b.rows[0].Dir {
		case Tx:
			b.tx--
		case Rx:
			b.rx--
		}
		copy(b.rows, b.rows[1:])
		copy(b.hidden, b.hidden[1:])
		b.rows[len(b.rows)-1] = r
		b.hidden[len(b.hidden)-1] = hidden
		b.dropped++
	} else {
		b.rows = append(b.rows, r)
		b.hidden = append(b.hidden, hidden)
	}
	if !hidden {
		b.visible++
	}
	switch r.Dir {
	case Tx:
		b.tx++
	case Rx:
		b.rx++
	}
	tap := b.tap
	b.mu.Unlock()
	// The tap runs outside the lock so a recording can never deadlock the list,
	// and it runs for hidden rows too: the filter is a way of looking, not a way
	// of keeping.
	if tap != nil {
		tap(r)
	}
}

// Snapshot returns a copy of the rows the filter lets through; the caller may
// keep it.
func (b *Buffer) Snapshot() []Row {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Row, 0, b.visible)
	for i, r := range b.rows {
		if !b.hidden[i] {
			out = append(out, r)
		}
	}
	return out
}

// Len returns the number of retained rows, filter or no filter.
func (b *Buffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.rows)
}

// Visible returns how many retained rows the filter lets through.
func (b *Buffer) Visible() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.visible
}

// Dropped returns how many rows the ceiling has discarded.
func (b *Buffer) Dropped() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.dropped
}

// Clear empties the list but keeps the ceiling, the drop counter and the filter.
func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rows = b.rows[:0]
	b.hidden = b.hidden[:0]
	b.visible = 0
	b.tx, b.rx = 0, 0
}

// Tx and Rx return how many retained rows went each way. They follow the rows
// the list holds, so Clear zeroes them and a dropped row leaves its count.
// Cap is how many rows the buffer holds before the oldest is dropped. The
// overview reads it as the denominator of 账本 4 812 / 50 000, so it is a reading
// of the buffer's configuration rather than of its contents.
func (b *Buffer) Cap() int { return b.cap }

func (b *Buffer) Tx() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.tx
}

func (b *Buffer) Rx() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.rx
}

// SetFilter narrows the list to the rows f accepts. It re-judges what is already
// retained — that is the one full pass a filter costs, paid when the filter
// changes rather than on every frame. An empty filter shows everything again.
func (b *Buffer) SetFilter(f Filter) {
	c := f.compile()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.filter = c
	b.visible = 0
	for i, r := range b.rows {
		b.hidden[i] = c != nil && !c.match(r)
		if !b.hidden[i] {
			b.visible++
		}
	}
}

// Since returns the retained rows whose sequence is above seq, oldest first.
// It exists for the callers that follow the wire rather than the screen: a
// waiter that copies the whole ring on every tick would spend more time in the
// copy than in the wait, and the ring is already ordered by sequence.
func (b *Buffer) Since(seq uint64) []Row {
	b.mu.RLock()
	defer b.mu.RUnlock()
	i := sort.Search(len(b.rows), func(i int) bool { return b.rows[i].Seq > seq })
	if i == len(b.rows) {
		return nil
	}
	return slices.Clone(b.rows[i:])
}

// Newest returns the sequence of the last retained row, or zero when the ring
// is empty. It is the cursor a waiter starts from when it only cares about what
// arrives next.
func (b *Buffer) Newest() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if len(b.rows) == 0 {
		return 0
	}
	return b.rows[len(b.rows)-1].Seq
}

// OnAppend registers the tap that receives every appended row, hidden or not;
// nil removes it. A recording is built on this: what is written is exactly what
// the list holds.
//
// The tap is called from the appending goroutine, after the lock is released, so
// it must not block: capture's own recorder never does.
func (b *Buffer) OnAppend(fn func(Row)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tap = fn
}
