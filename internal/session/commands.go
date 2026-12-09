package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gythialy/g60870/iec"
)

// Outcome is what a command did, as the result list shows it.
type Outcome uint8

// Outcomes a command can reach.
const (
	// Succeeded means a positive confirmation came back.
	Succeeded Outcome = iota + 1
	// Refused means the outstation answered and said no.
	Refused
	// TimedOut means nothing came back in time.
	TimedOut
)

// String returns the label the result list prints.
func (o Outcome) String() string {
	switch o {
	case Succeeded:
		return "成功"
	case Refused:
		return "否定"
	case TimedOut:
		return "超时"
	default:
		return "未发送"
	}
}

// Result kinds the session records itself. A control command carries the label
// the command centre chose, which is already in the window's language; these
// are the kinds the session names, and the view translates them.
const (
	KindInterrogate   = "总召"
	KindRead          = "读"
	KindClockSync     = "时钟同步"
	KindBuildSend     = "构造发送"
	KindCounter       = "计数"
	KindParamRead     = "参数读"
	KindParamWrite    = "参数写"
	KindParamActivate = "参数激活"
)

// Result is one line of the command history.
type Result struct {
	At     time.Time
	Kind   string
	Target string
	Out    Outcome
	Detail string
	Took   time.Duration
}

// maxResults bounds the history: an operator reads the last few commands, and
// an unbounded list would grow with every poll of a long session.
const maxResults = 200

// Record appends one result, dropping the oldest past the ceiling.
func (s *Session) Record(r Result) {
	s.mu.Lock()
	if s.results == nil {
		s.results = make([]Result, 0, 32)
	}
	if len(s.results) == maxResults {
		copy(s.results, s.results[1:])
		s.results[len(s.results)-1] = r
	} else {
		s.results = append(s.results, r)
	}
	switch r.Out {
	case Refused:
		s.errors++
	case TimedOut:
		s.timeouts++
	}
	s.mu.Unlock()
	s.ping()
}

// ResultCounts returns how many refusals and timeouts this session has recorded.
// The history is bounded; these counters are not, which is what the status bar
// shows.
func (s *Session) ResultCounts() (errors, timeouts uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.errors, s.timeouts
}

// Results returns a copy of the command history, oldest first.
func (s *Session) Results() []Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Result, len(s.results))
	copy(out, s.results)
	return out
}

// classify turns a send error into the outcome the list shows. A deadline is a
// timeout; anything else the outstation answered is a refusal.
func classify(err error) Outcome {
	switch {
	case err == nil:
		return Succeeded
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return TimedOut
	default:
		return Refused
	}
}

// run wraps one command: it times it, records the outcome and keeps the error
// for the caller.
func (s *Session) run(kind, target string, fn func(ctx context.Context) error, ctx context.Context) error {
	start := time.Now()
	err := fn(ctx)
	s.Record(Result{
		At:     start,
		Kind:   kind,
		Target: target,
		Out:    classify(err),
		Detail: describe(err),
		Took:   time.Since(start),
	})
	if err != nil {
		return err
	}
	s.set(Ready, "")
	return nil
}

// ReadCommand sends a read request for one IOA and returns the answer's value.
func (s *Session) ReadCommand(ctx context.Context, ioa uint32) (string, error) {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: KindRead, Target: fmt.Sprint(ioa), Out: Refused, Detail: describe(err)})
		return "", err
	}
	var value string
	err := s.run(KindRead, fmt.Sprint(ioa), func(ctx context.Context) error {
		a, err := m.Read(ctx, ioa)
		if err != nil {
			return err
		}
		// The read answers, so the value is the station's on-demand answer —
		// stated here rather than inferred from the frame's cause, because a
		// read's answer carries COT 5 and a late interrogation answer would
		// otherwise stamp the same point right after and win.
		s.setSource(ioa, SourceRead)
		value = summarize(a)
		return nil
	}, ctx)
	return value, err
}

// Select sends only the selection half of a select-before-execute command.
//
// SBE is two operations with a station verdict between them: the operator asks
// the station to reserve the object, the station confirms, and only then may the
// command go out. Folding the two into one call hides that gate, and a window
// that cannot show "selected, waiting" cannot tell an operator why the execute
// button is still dead.
func (s *Session) Select(ctx context.Context, kind, target string, obj iec.Object) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: kind, Target: target, Out: Refused, Detail: describe(err)})
		return err
	}
	return s.run(kind, target, func(ctx context.Context) error {
		return m.Select(ctx, obj)
	}, ctx)
}

// Execute sends only the execute half. On its own it is a direct execute; after
// Select it is the second step of SBE, and the station refused it if the
// selection expired.
func (s *Session) Execute(ctx context.Context, kind, target string, obj iec.Object) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: kind, Target: target, Out: Refused, Detail: describe(err)})
		return err
	}
	return s.run(kind, target, func(ctx context.Context) error {
		return m.Execute(ctx, obj)
	}, ctx)
}

// Command sends a control object, selecting first when sbe is set. The target
// string is what the result line names. A window that has to show the gate
// between the two steps calls Select and Execute instead.
func (s *Session) Command(ctx context.Context, kind, target string, obj iec.Object, sbe bool) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: kind, Target: target, Out: Refused, Detail: describe(err)})
		return err
	}
	return s.run(kind, target, func(ctx context.Context) error {
		if sbe {
			if err := m.Select(ctx, obj); err != nil {
				return err
			}
		}
		return m.Execute(ctx, obj)
	}, ctx)
}

// InterrogateCommand is Interrogate with the result line the list expects.
func (s *Session) InterrogateCommand(ctx context.Context, qoi uint8) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: KindInterrogate, Target: "站", Out: Refused, Detail: describe(err)})
		return err
	}
	start := time.Now()
	err := s.run(KindInterrogate, "站", func(ctx context.Context) error {
		return m.Interrogate(ctx, qoi)
	}, ctx)
	if err == nil {
		// Interrogation also wants the elapsed time and the object count, which
		// the answer carries rather than the error.
		s.Record(Result{
			At: start, Kind: KindInterrogate, Target: "站", Out: Succeeded,
			Detail: fmt.Sprintf("%d 个对象", s.points.Len()), Took: time.Since(start),
		})
	}
	return err
}

// ClockSyncCommand is ClockSync with its own result line.
func (s *Session) ClockSyncCommand(ctx context.Context) error {
	m := s.Master()
	if m == nil {
		err := errors.New("session: not connected")
		s.Record(Result{At: time.Now(), Kind: KindClockSync, Target: "站", Out: Refused, Detail: describe(err)})
		return err
	}
	return s.run(KindClockSync, "站", func(ctx context.Context) error {
		return m.ClockSync(ctx, time.Now())
	}, ctx)
}
