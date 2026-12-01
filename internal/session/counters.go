package session

// Counter interrogation: C_CI_NA_1 out, M_IT_NA_1/TA/TB in, folded per
// information object address so the command pane can list one line per counter
// instead of one line per frame.
//
// The request qualifier (QCC) has two halves and the pane edits both: the low
// five bits name the counter group (1..4, or 5 for the general request) and the
// top two bits carry the treatment of the counter values (freeze, freeze and
// reset, reset). g60870 v0.1.0 refuses a QCC with any of the treatment bits set
// (station.ErrBadQCC) because its outstation keeps no freeze storage, so a freeze
// request reaches the wire only as a refusal that names the reason. The frozen
// value itself does travel: a counter whose binary counter reading carries the
// sequence and adjusted bits comes back byte for byte, both in the counter
// interrogation answer and in a C_RD_NA_1 read of the same address, which is what
// TestLoopbackCounters asserts.

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/iec"
)

// CounterQCC is the request qualifier of C_CI_NA_1.
type CounterQCC uint8

// Counter groups the qualifier can name.
const (
	// CounterGroupGeneral is RQT 5: every counter point of the station.
	CounterGroupGeneral = 5
	// counterGroupMax is the highest numbered group the qualifier can select.
	counterGroupMax = 4

	// counterQCCGroupMask covers the request bits (RQT).
	counterQCCGroupMask = 0x1f
	// counterQCCReserved is the bit between the group and the treatment bits.
	// The standard assigns it nothing, so a qualifier that sets it is refused
	// rather than sent.
	counterQCCReserved = 0x20
)

// Counter treatments carried by the top two bits of the qualifier.
const (
	counterNoFreeze    = 0
	counterFreeze      = 1 // 0x40: freeze without reset
	counterFreezeReset = 2 // 0x80: freeze and reset
	counterResetOnly   = 3 // 0xc0: reset without freeze
)

// NewCounterQCC builds a qualifier. A group outside 1..5 is refused here rather
// than at the wire, so the pane can never send a qualifier the standard reserves.
func NewCounterQCC(group int, freeze, reset bool) (CounterQCC, error) {
	if group < 1 || group > CounterGroupGeneral {
		return 0, fmt.Errorf("计数器组 %d 不在 1..%d 之内", group, CounterGroupGeneral)
	}
	q := CounterQCC(uint8(group) & counterQCCGroupMask)
	switch {
	case freeze && reset:
		q |= counterFreezeReset << 6
	case freeze:
		q |= counterFreeze << 6
	case reset:
		q |= counterResetOnly << 6
	}
	return q, nil
}

// Group returns the counter group the qualifier selects.
func (q CounterQCC) Group() int { return int(uint8(q) & counterQCCGroupMask) }

// Requested reports whether the qualifier names a usable group.
func (q CounterQCC) Requested() bool {
	g := q.Group()
	return g >= 1 && g <= CounterGroupGeneral
}

// Freeze reports whether the qualifier asks the station to freeze its counters.
func (q CounterQCC) Freeze() bool {
	t := uint8(q) >> 6
	return t == counterFreeze || t == counterFreezeReset
}

// Reset reports whether the qualifier asks the station to clear its counters.
func (q CounterQCC) Reset() bool {
	t := uint8(q) >> 6
	return t == counterFreezeReset || t == counterResetOnly
}

// Valid reports whether the qualifier is one the standard allows.
func (q CounterQCC) Valid() bool {
	return q.Requested() && uint8(q)&counterQCCReserved == 0
}

// String names the qualifier the way the result list shows it.
func (q CounterQCC) String() string {
	var b strings.Builder
	g := q.Group()
	switch {
	case g == CounterGroupGeneral:
		b.WriteString("总请求")
	case g >= 1 && g <= counterGroupMax:
		fmt.Fprintf(&b, "组 %d", g)
	default:
		fmt.Fprintf(&b, "组 %d（未指定）", g)
	}
	switch uint8(q) >> 6 {
	case counterFreeze:
		b.WriteString(" · 冻结")
	case counterFreezeReset:
		b.WriteString(" · 冻结并复位")
	case counterResetOnly:
		b.WriteString(" · 复位")
	}
	return b.String()
}

// CounterReading is one counter as an answer reported it. Values are folded per
// information object address: a station that answers a general request with
// several M_IT frames leaves one entry per address here, carrying the newest
// value and how many times it was seen.
type CounterReading struct {
	IOA      uint32
	Count    int32
	Seq      uint8 // sequence number of the frozen set, from the BCR
	Carry    bool  // CY: the counter passed 2^31
	Adjusted bool  // CA: the counter was adjusted or frozen since the last read
	Invalid  bool  // IV: the stored value is not trustworthy
	// Frozen is set when the reading arrived as a frozen-counter type
	// (M_IT_TA_1 or M_IT_TB_1), the form a station uses for the values a freeze
	// collected.
	Frozen  bool
	Type    iec.TypeID
	COT     iec.Cause
	At      time.Time
	Updates int
}

// String renders one reading: the value first, then whatever the counter flags
// say about it, because a bare number hides a counter that was frozen or
// adjusted.
func (r CounterReading) String() string {
	parts := []string{fmt.Sprint(r.Count)}
	if r.Frozen {
		parts = append(parts, fmt.Sprintf("冻结集 %d", r.Seq))
	}
	if r.Adjusted && !r.Frozen {
		parts = append(parts, "已调整")
	}
	if r.Carry {
		parts = append(parts, "进位")
	}
	if r.Invalid {
		parts = append(parts, "无效")
	}
	return strings.Join(parts, " · ")
}

// counterTables holds the fold per session. It is a side table rather than a
// Session field because Session's struct is declared in session.go, which this
// change does not own; an entry is created on first use and is bounded by the
// number of sessions a process opens, which F9.4 caps at five. Move it into
// Session when session.go is free.
var counterTables sync.Map // map[*Session]*counterTable

type counterTable struct {
	mu   sync.Mutex
	byID map[uint32]CounterReading
}

// counters returns this session's counter table, creating it on first use.
func (s *Session) counterTable() *counterTable {
	if t, ok := counterTables.Load(s); ok {
		return t.(*counterTable)
	}
	t, _ := counterTables.LoadOrStore(s, &counterTable{byID: make(map[uint32]CounterReading)})
	return t.(*counterTable)
}

// isCounterType reports whether t carries a counter reading.
func isCounterType(t iec.TypeID) bool {
	switch t {
	case iec.MITNA1, iec.MITTA1, iec.MITTBB1:
		return true
	}
	return false
}

// isFrozenCounterType reports whether t is one of the time-tagged frozen forms.
func isFrozenCounterType(t iec.TypeID) bool {
	return t == iec.MITTA1 || t == iec.MITTBB1
}

// Counters returns the counter table ordered by address: the fold of every
// counter interrogation this session received.
func (s *Session) Counters() []CounterReading {
	t := s.counterTable()
	t.mu.Lock()
	out := make([]CounterReading, 0, len(t.byID))
	for _, r := range t.byID {
		out = append(out, r)
	}
	t.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].IOA < out[j].IOA })
	return out
}

// Counter returns one counter reading.
func (s *Session) Counter(ioa uint32) (CounterReading, bool) {
	t := s.counterTable()
	t.mu.Lock()
	defer t.mu.Unlock()
	r, ok := t.byID[ioa]
	return r, ok
}

// foldCounters folds the counter objects of one answer into the table and
// returns the addresses it touched, ordered. It takes the ASDUs rather than raw
// bytes so a caller that already decoded a frame lands in the same table as the
// interrogation path.
func (s *Session) foldCounters(frames []*iec.ASDU, at time.Time) []uint32 {
	t := s.counterTable()
	t.mu.Lock()
	defer t.mu.Unlock()

	var touched []uint32
	seen := make(map[uint32]bool, len(t.byID))
	for _, a := range frames {
		if a == nil || !isCounterType(a.Type) {
			continue
		}
		for _, o := range a.Objects {
			c, ok := o.(*iec.Counter)
			if !ok {
				continue
			}
			r := CounterReading{
				IOA:      c.IOA,
				Count:    c.Count,
				Seq:      c.Seq,
				Carry:    c.Carry,
				Adjusted: c.Adjusted,
				Invalid:  c.Invalid,
				Frozen:   isFrozenCounterType(a.Type),
				Type:     a.Type,
				COT:      a.Cause,
				At:       at,
				Updates:  1,
			}
			if prev, had := t.byID[c.IOA]; had {
				r.Updates = prev.Updates + 1
			}
			t.byID[c.IOA] = r
			if !seen[c.IOA] {
				seen[c.IOA] = true
				touched = append(touched, c.IOA)
			}
		}
	}
	sort.Slice(touched, func(i, j int) bool { return touched[i] < touched[j] })
	return touched
}

// CounterInterrogateCommand sends C_CI_NA_1 with qcc and folds every counter of
// the answer per address. Each counter becomes one result line — F4.7 asks for a
// summary that matches each frame — and a closing line names how many counters
// over how many frames.
func (s *Session) CounterInterrogateCommand(ctx context.Context, qcc uint8) error {
	q := CounterQCC(qcc)
	target := q.String()
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: "计数", Target: target, Out: Refused, Detail: describe(err)})
		return err
	}
	if !q.Valid() {
		err := fmt.Errorf("QCC 0x%02x 不是合法请求限定词", qcc)
		s.Record(Result{At: time.Now(), Kind: "计数", Target: target, Out: Refused, Detail: err.Error()})
		return err
	}

	start := time.Now()
	frames, err := m.CounterInterrogate(ctx, qcc)
	if err != nil {
		s.Record(Result{At: start, Kind: "计数", Target: target, Out: classify(err), Detail: describe(err), Took: time.Since(start)})
		s.set(Degraded, describe(err))
		return err
	}

	touched := s.foldCounters(frames, time.Now())
	for _, ioa := range touched {
		r, _ := s.Counter(ioa)
		s.Record(Result{At: start, Kind: "计数", Target: fmt.Sprint(ioa), Out: Succeeded, Detail: r.String()})
	}
	s.Record(Result{
		At: start, Kind: "计数", Target: target, Out: Succeeded,
		Detail: fmt.Sprintf("%d 个计数 · %d 帧", len(touched), len(frames)), Took: time.Since(start),
	})
	s.set(Ready, "")
	return nil
}
