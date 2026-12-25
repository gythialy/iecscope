// Package objects keeps the latest state of every information object the
// master has seen. g60870's point store belongs to the outstation side, so the
// master builds its own table from the ASDUs that arrive.
package objects

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/iec"
)

// Entry is one row of the information object view.
type Entry struct {
	CA      uint16
	IOA     uint32
	Type    iec.TypeID
	Value   string
	Quality iec.Quality
	Time    time.Time
	COT     iec.Cause
	Updates int
	// Changed says the latest observation carried a different value from
	// the one before it. A first sighting counts as a change: the row went
	// from nothing to a value.
	Changed bool
}

// QualityString renders the set flags, or "—" when the value is clean.
func (e Entry) QualityString() string {
	var parts []string
	for _, f := range []struct {
		name string
		set  bool
	}{{"OV", e.Quality.OV}, {"BL", e.Quality.BL}, {"SB", e.Quality.SB}, {"NT", e.Quality.NT}, {"IV", e.Quality.IV}} {
		if f.set {
			parts = append(parts, f.name)
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, "|")
}

// Store is the table itself. It is written from the recorder goroutine and read
// from the UI thread, so every access takes the lock.
type Store struct {
	mu   sync.RWMutex
	byID map[uint32]Entry
}

// New returns an empty table.
func New() *Store { return &Store{byID: make(map[uint32]Entry)} }

// Observe folds one monitor ASDU into the table: every object it carries
// becomes the current value for its IOA. A command or a system ASDU is not a
// point value — folding one in would blank the address it names, which is how
// a table lost its state the moment the operator sent a command.
//
// It reports whether any row's value changed: the ledger marks a frame with
// that, so a repeat of the same value is counted but not highlighted.
func (s *Store) Observe(a *iec.ASDU) bool {
	if a == nil || a.Type.Category() != iec.CatMonitor {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for _, o := range a.Objects {
		ioa := o.Addr()
		prev, seen := s.byID[ioa]
		e := Entry{CA: a.CA, IOA: ioa, Type: a.Type, COT: a.Cause, Updates: 1}
		if seen {
			e.Updates = prev.Updates + 1
			// A quality descriptor and a time tag travel with the object; when
			// this type carries neither, keep the last known ones rather than
			// blanking the row.
			e.Quality = prev.Quality
			e.Time = prev.Time
		}
		e.Value, e.Quality, e.Time = describe(o, e.Quality, e.Time)
		e.Changed = !seen || e.Value != prev.Value
		if e.Changed {
			changed = true
		}
		s.byID[ioa] = e
	}
	return changed
}

// Get returns the current entry of one address. The second return is false when
// nothing has been observed at that address, which is how a caller tells "no
// value yet" from a value that happens to be empty.
func (s *Store) Get(ioa uint32) (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.byID[ioa]
	return e, ok
}

// Snapshot returns the table ordered by CA then IOA.
func (s *Store) Snapshot() []Entry {
	s.mu.RLock()
	out := make([]Entry, 0, len(s.byID))
	for _, e := range s.byID {
		out = append(out, e)
	}
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b Entry) int {
		if a.CA != b.CA {
			return cmp.Compare(a.CA, b.CA)
		}
		return cmp.Compare(a.IOA, b.IOA)
	})
	return out
}

// Len returns how many objects are known.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.byID)
}

// CSVHeader is the export's columns, in the order the points table reads
// them: the address, then what the row carries. The table's 名称 and 来源 are
// not here because the store does not hold them; the common address is not
// here because the table does not show it.
var CSVHeader = []string{"IOA", "Type", "Value", "Quality", "TimeUTC", "COT", "Updates"}

// WriteCSV writes the fixed header and one row per object. Times are UTC and
// RFC 3339; an unknown time tag is an empty cell rather than a zero date.
func (s *Store) WriteCSV(w io.Writer) error {
	rows := s.Snapshot()
	cw := csv.NewWriter(w)
	if err := cw.Write(CSVHeader); err != nil {
		return err
	}
	for _, e := range rows {
		stamp := ""
		if !e.Time.IsZero() {
			stamp = e.Time.UTC().Format(time.RFC3339)
		}
		rec := []string{
			strconv.Itoa(int(e.IOA)),
			e.Type.String(),
			e.Value,
			e.QualityString(),
			stamp,
			e.COT.String(),
			strconv.Itoa(e.Updates),
		}
		if err := cw.Write(rec); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// describe reads the value, quality and time tag out of one object, keeping the
// previous quality and time when the type does not carry them.
func describe(o iec.Object, q iec.Quality, t time.Time) (string, iec.Quality, time.Time) {
	switch v := o.(type) {
	case *iec.SinglePoint:
		return boolName(v.Val), v.Q, pickTime(v.T, t)
	case *iec.DoublePoint:
		return doubleName(v.Val), v.Q, pickTime(v.T, t)
	case *iec.Float:
		// 32-bit format: a float32 widened to float64 prints as
		// 12.479999542236328, which is the encoding's noise, not the value.
		return strconv.FormatFloat(float64(v.Val), 'g', -1, 32), v.Q, pickTime(v.T, t)
	case *iec.Normalized:
		return trimFloat(float64(v.Val) / 32767), v.Q, pickTime(v.T, t)
	case *iec.Scaled:
		return fmt.Sprintf("%d", v.Val), v.Q, pickTime(v.T, t)
	case *iec.Counter:
		return fmt.Sprintf("%d", v.Count), q, t
	case *iec.StepPosition:
		return fmt.Sprintf("位置 %d", v.Val), q, t
	default:
		return "", q, t
	}
}

func pickTime(t *iec.CP56Time2a, fallback time.Time) time.Time {
	if t == nil {
		return fallback
	}
	return t.At
}

func boolName(b bool) string {
	if b {
		return "合"
	}
	return "分"
}

func doubleName(v uint8) string {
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

func trimFloat(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
