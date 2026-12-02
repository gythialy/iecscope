package mcp

import (
	"context"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// The wait loop's grain. Ten milliseconds is short enough that the documented
// 200 ms answer holds on loopback, and long enough that a wait costs nothing
// while it is not matching.
const (
	awaitPoll   = 10 * time.Millisecond
	defaultWait = 10 * time.Second
	maxWait     = 120 * time.Second
)

const awaitSchema = `{
  "type": "object",
  "properties": {
    "timeout": {"type": "string", "description": "how long to wait; default 10s, clamped at 120s"},
    "since": {"type": "integer", "description": "frame cursor: only rows above this seq count; default the newest row at call time"},
    "ioa": {"type": "integer", "description": "object or counter address, or the address a frame predicate must carry"},
    "value": {"type": "string", "description": "the value the object must hold, compared numerically when both sides are numbers and by spelling otherwise"},
    "counter": {
      "type": "object",
      "properties": {
        "exactly": {"type": "integer"},
        "at_least": {"type": "integer"}
      },
      "additionalProperties": false
    },
    "dir": {"type": "string", "enum": ["tx", "rx"]},
    "type": {"type": "integer", "description": "type identification a frame must carry"},
    "cot": {"type": "integer", "description": "cause of transmission a frame must carry"},
    "summary_contains": {"type": "string", "description": "case-insensitive substring of the ledger summary"},
    "state": {"type": "string", "enum": ["ready", "closed", "degraded", "connecting"]}
  },
  "additionalProperties": false
}`

type counterCond struct {
	Exactly *int `json:"exactly"`
	AtLeast *int `json:"at_least"`
}

type awaitArgs struct {
	Timeout         *string      `json:"timeout"`
	Since           *uint64      `json:"since"`
	IOA             *uint32      `json:"ioa"`
	Value           *string      `json:"value"`
	Counter         *counterCond `json:"counter"`
	Dir             *string      `json:"dir"`
	Type            *int         `json:"type"`
	COT             *int         `json:"cot"`
	SummaryContains *string      `json:"summary_contains"`
	State           *string      `json:"state"`
}

type awaitData struct {
	Already    bool        `json:"already"`
	WaitedMS   float64     `json:"waited_ms"`
	MatchedSeq uint64      `json:"matched_seq,omitempty"`
	Frame      *rowData    `json:"frame,omitempty"`
	Object     *objectRow  `json:"object,omitempty"`
	Counter    *counterRow `json:"counter,omitempty"`
	State      string      `json:"state,omitempty"`
}

func (a *App) awaitTools() []tool {
	return []tool{{
		name: "await",
		description: "Block until a condition holds, then return what satisfied it. Conditions: an object value, " +
			"a counter comparison, a frame predicate, or a connection state. This is what replaces sleeping and " +
			"re-reading: a deadline answers with what was last observed.",
		schema:      awaitSchema,
		annotations: readOnly(),
		run:         a.await,
	}}
}

func (a *App) await(ctx context.Context, raw json.RawMessage) Envelope {
	var args awaitArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	kind, e := classifyAwait(&args)
	if e != nil {
		return fail(e)
	}

	timeout := defaultWait
	if args.Timeout != nil {
		d, err := time.ParseDuration(*args.Timeout)
		if err != nil || d <= 0 {
			return fail(usageField("timeout", "expected a positive duration such as 5s"))
		}
		timeout = d
	}
	clamped := timeout > maxWait
	if clamped {
		timeout = maxWait
	}

	// One waiter at a time. Two waits would observe each other's frames and the
	// second would make the first's deadline meaningless.
	if !a.waiting.CompareAndSwap(false, true) {
		return fail(&Error{
			Code:      CodeBusy,
			Layer:     LayerApplication,
			Message:   "another await is already running",
			Retriable: true,
		})
	}
	defer a.waiting.Store(false)

	if kind != awaitState {
		if st, _ := a.sess.State(); st != session.Ready {
			return fail(&Error{
				Code:      CodeNotReady,
				Layer:     LayerApplication,
				Message:   "the link is " + stateName(st) + ", so nothing can arrive",
				Retriable: true,
			})
		}
	}

	cursor := a.rows.Newest()
	if args.Since != nil {
		cursor = *args.Since
	}

	start := time.Now()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(awaitPoll)
	defer ticker.Stop()

	first := true
	for {
		matched, data := a.checkAwait(kind, &args, cursor)
		if matched {
			data.Already = first
			data.WaitedMS = durationMillis(time.Since(start))
			return ok(data)
		}
		if kind != awaitState {
			if st, reason := a.sess.State(); st != session.Ready {
				return fail(&Error{
					Code:      CodeStateChanged,
					Layer:     LayerApplication,
					Message:   "the link left ready while waiting: " + stateName(st),
					Retriable: true,
					Details: map[string]any{
						"state":     stateName(st),
						"reason":    reason,
						"waited_ms": durationMillis(time.Since(start)),
					},
				})
			}
		}
		select {
		case <-ctx.Done():
			return fail(&Error{
				Code:      CodeCancelled,
				Layer:     LayerApplication,
				Message:   "the wait was cancelled",
				Retriable: true,
				Details:   map[string]any{"waited_ms": durationMillis(time.Since(start))},
			})
		case <-timer.C:
			last := a.lastObserved(kind, &args)
			return fail(&Error{
				Code:      CodeDeadline,
				Layer:     LayerApplication,
				Message:   "the condition did not hold within " + timeout.String(),
				Retriable: true,
				Details: map[string]any{
					"last_observed": last,
					"waited_ms":     durationMillis(time.Since(start)),
					"clamped":       clamped,
					"condition":     describeAwait(kind),
				},
			})
		case <-ticker.C:
			first = false
		}
	}
}

// The three families of condition.
const (
	awaitObject = iota + 1
	awaitCounter
	awaitFrame
	awaitState
)

func classifyAwait(args *awaitArgs) (int, *Error) {
	if args.State != nil {
		if args.IOA != nil || args.Value != nil || args.Counter != nil ||
			args.Dir != nil || args.Type != nil || args.COT != nil || args.SummaryContains != nil {
			return 0, usageField("state", "cannot be combined with another condition")
		}
		switch *args.State {
		case "ready", "closed", "degraded", "connecting":
			return awaitState, nil
		default:
			return 0, usageField("state", "expected ready, closed, degraded or connecting")
		}
	}
	if args.Counter != nil {
		if args.IOA == nil {
			return 0, usageField("ioa", "a counter condition needs the address")
		}
		if args.Value != nil {
			return 0, usageField("value", "cannot be combined with a counter condition")
		}
		c := args.Counter
		if c.Exactly == nil && c.AtLeast == nil {
			return 0, usageField("counter", "expected exactly or at_least")
		}
		if c.Exactly != nil && c.AtLeast != nil {
			return 0, usageField("counter", "expected exactly or at_least, not both")
		}
		return awaitCounter, nil
	}
	if args.Value != nil {
		if args.IOA == nil {
			return 0, usageField("ioa", "a value condition needs the address")
		}
		return awaitObject, nil
	}
	if args.Dir != nil || args.Type != nil || args.COT != nil || args.SummaryContains != nil || args.IOA != nil {
		if args.Dir != nil && !strings.EqualFold(*args.Dir, "tx") && !strings.EqualFold(*args.Dir, "rx") {
			return 0, usageField("dir", "expected tx or rx")
		}
		if args.Type != nil && (*args.Type < 0 || *args.Type > 255) {
			return 0, usageField("type", "expected 0..255")
		}
		if args.COT != nil && (*args.COT < 0 || *args.COT > 255) {
			return 0, usageField("cot", "expected 0..255")
		}
		return awaitFrame, nil
	}
	return 0, usageField("condition", "name a value, a counter, a frame predicate or a state")
}

func (a *App) checkAwait(kind int, args *awaitArgs, cursor uint64) (bool, awaitData) {
	switch kind {
	case awaitObject:
		entry, ok := a.sess.Objects().Get(*args.IOA)
		if !ok || !sameSpelling(entry.Value, *args.Value) {
			return false, awaitData{}
		}
		row := objectRow{
			CA: entry.CA, IOA: entry.IOA, Type: entry.Type.String(), Value: entry.Value,
			Quality: qualityBits(entry.Quality), Time: entry.Time,
			COT: entry.COT.String(), Updates: entry.Updates,
		}
		return true, awaitData{Object: &row}
	case awaitCounter:
		reading, ok := a.sess.Counter(*args.IOA)
		if !ok || !counterHolds(reading.Count, args.Counter) {
			return false, awaitData{}
		}
		row := counterRow{
			IOA: reading.IOA, Count: reading.Count, Frozen: reading.Frozen,
			Sequence: int(reading.Seq), Carry: reading.Carry, Adjusted: reading.Adjusted,
			Invalid: reading.Invalid, Type: reading.Type.String(),
			COT: reading.COT.String(), At: reading.At, Updates: reading.Updates,
		}
		return true, awaitData{Counter: &row}
	case awaitFrame:
		for _, r := range a.rows.Since(cursor) {
			if !frameMatches(r, args) {
				continue
			}
			row := rowOf(r)
			return true, awaitData{MatchedSeq: r.Seq, Frame: &row}
		}
		return false, awaitData{}
	case awaitState:
		st, _ := a.sess.State()
		name := stateName(st)
		if name != *args.State {
			return false, awaitData{}
		}
		return true, awaitData{State: name}
	}
	return false, awaitData{}
}

func frameMatches(r ledger.Row, args *awaitArgs) bool {
	if args.Dir != nil && !strings.EqualFold(*args.Dir, r.Dir.String()) {
		return false
	}
	if args.IOA != nil && r.IOA != strconv.FormatUint(uint64(*args.IOA), 10) {
		return false
	}
	if args.Type != nil && r.Type != typeName(*args.Type) {
		return false
	}
	if args.COT != nil && r.Cause != causeName(*args.COT) {
		return false
	}
	if args.SummaryContains != nil &&
		!strings.Contains(strings.ToLower(r.Summary), strings.ToLower(*args.SummaryContains)) {
		return false
	}
	return true
}

func (a *App) lastObserved(kind int, args *awaitArgs) string {
	switch kind {
	case awaitObject:
		if entry, ok := a.sess.Objects().Get(*args.IOA); ok {
			return entry.Value
		}
		return "never observed"
	case awaitCounter:
		if reading, ok := a.sess.Counter(*args.IOA); ok {
			return strconv.Itoa(int(reading.Count))
		}
		return "never observed"
	case awaitFrame:
		return "no matching frame"
	case awaitState:
		st, _ := a.sess.State()
		return stateName(st)
	}
	return ""
}

func describeAwait(kind int) string {
	switch kind {
	case awaitObject:
		return "object value"
	case awaitCounter:
		return "counter"
	case awaitFrame:
		return "frame predicate"
	case awaitState:
		return "connection state"
	}
	return ""
}

// counterHolds applies an exactly or at_least bound.
func counterHolds(count int32, cond *counterCond) bool {
	if cond.Exactly != nil {
		return int(count) == *cond.Exactly
	}
	if cond.AtLeast != nil {
		return int(count) >= *cond.AtLeast
	}
	return false
}

// sameSpelling compares a value the way a table shows it: numerically when both
// sides are numbers, and by meaning otherwise, so "on", "true", "合" and "1" all
// agree. The two spellings differ by locale and by type, and a test that fails
// on a synonym teaches nothing about the station.
func sameSpelling(got, want string) bool {
	g, w := strings.TrimSpace(strings.ToLower(got)), strings.TrimSpace(strings.ToLower(want))
	if g == w {
		return true
	}
	if gf, err := strconv.ParseFloat(g, 64); err == nil {
		if wf, err := strconv.ParseFloat(w, 64); err == nil {
			return math.Abs(gf-wf) < 1e-9
		}
	}
	return truthy(g) == truthy(w) && truthy(g) != truthyUnknown
}

// The three-valued truth used by the spelling comparison: unknown means the
// text is neither a true nor a false spelling, so two unknown texts never match
// just because they are both unknown.
const (
	truthyUnknown = iota
	truthyTrue
	truthyFalse
)

func truthy(s string) int {
	switch s {
	case "on", "true", "1", "yes", "合", "通", "closed":
		return truthyTrue
	case "off", "false", "0", "no", "分", "断", "open":
		return truthyFalse
	}
	return truthyUnknown
}
