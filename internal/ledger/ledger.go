// Package ledger holds the telegram list: a bounded ring of rows that the wire
// feeds and the view reads. It knows nothing about protocol decoding — rows are
// already summarised when they arrive.
package ledger

import (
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
	Seq     uint64
	At      time.Time
	Dir     Dir
	Type    string
	Cause   string
	CA      string
	IOA     string
	Length  int
	Summary string
	Raw     []byte
}

// DefaultCapacity is the row ceiling when the caller does not choose one.
const DefaultCapacity = 50_000

// Buffer is a bounded list: past its capacity the oldest row is dropped and
// counted, so the view can say how much it is not showing.
type Buffer struct {
	mu      sync.RWMutex
	cap     int
	rows    []Row
	dropped uint64
}

// New returns a buffer holding at most capacity rows.
func New(capacity int) *Buffer {
	if capacity <= 0 {
		capacity = DefaultCapacity
	}
	return &Buffer{cap: capacity, rows: make([]Row, 0, min(capacity, 4096))}
}

// Append adds one row, dropping the oldest when full.
func (b *Buffer) Append(r Row) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.rows) == b.cap {
		copy(b.rows, b.rows[1:])
		b.rows[len(b.rows)-1] = r
		b.dropped++
		return
	}
	b.rows = append(b.rows, r)
}

// Snapshot returns a copy of the rows; the caller may keep it.
func (b *Buffer) Snapshot() []Row {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Row, len(b.rows))
	copy(out, b.rows)
	return out
}

// Len returns the number of retained rows.
func (b *Buffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.rows)
}

// Dropped returns how many rows the ceiling has discarded.
func (b *Buffer) Dropped() uint64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.dropped
}

// Clear empties the list but keeps the ceiling and the drop counter.
func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rows = b.rows[:0]
}
