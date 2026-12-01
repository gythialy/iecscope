package plan

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/gythialy/iecscope/internal/session"
)

// The exit codes of a run. A caller that only reads the exit code gets three
// answers and no others, so each one names a single condition.
const (
	// ExitOK is a plan whose every step passed.
	ExitOK = 0
	// ExitFailed is a plan that stopped: an assertion that did not hold, or a
	// step that could not complete. Either way the step at fault names itself on
	// the last line printed.
	ExitFailed = 1
	// ExitUsage is a run that never started: a bad argument, a missing file, or a
	// plan that does not parse or does not validate. Nothing connected.
	ExitUsage = 2
)

// defaultPoll is how often a wait re-reads the session. A loopback answer lands
// in microseconds, so this bound is what keeps a wait from being a busy loop
// without making it sleep through an answer.
const defaultPoll = 10 * time.Millisecond

// Runner executes a plan against one session.
type Runner struct {
	sess *session.Session
	out  io.Writer
	log  *slog.Logger
	poll time.Duration
}

// Options configures a runner.
type Options struct {
	// Session is the connection the plan runs against.
	Session *session.Session
	// Out receives one line per step and the summary. Nil discards them.
	Out io.Writer
	// Logger receives the same steps as records, which is what -s saves. Nil
	// discards them.
	Logger *slog.Logger
	// Poll is how often a wait re-reads the session. Zero means 10ms.
	Poll time.Duration
}

// New returns a runner.
func New(opts Options) *Runner {
	poll := opts.Poll
	if poll <= 0 {
		poll = defaultPoll
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Runner{sess: opts.Session, out: opts.Out, log: logger, poll: poll}
}

// Result is what one step did.
type Result struct {
	// Index is the step's position in the plan, counting from 1.
	Index int
	// Kind is the step type.
	Kind Kind
	// Name is the label the plan gave the step, if any.
	Name string
	// Detail is what the step did, or the error it stopped on.
	Detail string
	// Took is how long the step took.
	Took time.Duration
	// Err is set when the step failed.
	Err error
}

// Report is what one run did.
type Report struct {
	// Code is the exit code: ExitOK when every step passed, ExitFailed when one
	// did not.
	Code int
	// Steps holds one result per step that ran, in order. The steps after a
	// failure did not run and are not here.
	Steps []Result
	// Ran is how many steps ran.
	Ran int
	// Took bounds the run.
	Took time.Duration
	// Err is the failure that stopped the run, if any.
	Err error
}

// Run executes every step of p in order and stops at the first one that fails.
// The report carries what each step did; the exit code carries the outcome.
func (r *Runner) Run(ctx context.Context, p *Plan) Report {
	if r.sess == nil || p == nil {
		return Report{Code: ExitUsage, Err: errors.New("plan: a runner needs a session and a plan")}
	}
	start := time.Now()
	rep := Report{Code: ExitOK}
	for i, e := range p.steps {
		began := time.Now()
		detail, err := e.step.exec(ctx, r)
		res := Result{Index: i + 1, Kind: e.step.Kind(), Name: e.name, Detail: detail, Took: time.Since(began)}
		if err != nil {
			res.Detail = err.Error()
			res.Err = err
		}
		rep.Steps = append(rep.Steps, res)
		rep.Ran = i + 1
		r.announce(res)

		if err != nil {
			rep.Code = ExitFailed
			rep.Err = err
			break
		}
	}
	rep.Took = time.Since(start)
	r.summarize(p, rep)
	return rep
}

// announce prints and logs one step. The step line is the run's only report, so
// a failure carries the expected-versus-actual text on it.
func (r *Runner) announce(res Result) {
	label := fmt.Sprintf("step %d %s", res.Index, res.Kind)
	if res.Name != "" {
		label = fmt.Sprintf("%s (%s)", label, res.Name)
	}
	if r.out != nil {
		_, _ = fmt.Fprintf(r.out, "%s: %s · %s\n", label, res.Detail, short(res.Took))
	}
	r.log.Info("plan step",
		"index", res.Index, "kind", string(res.Kind), "name", res.Name,
		"detail", res.Detail, "took", res.Took, "error", errorText(res.Err))
}

// summarize prints the one line that says whether the plan ran to the end.
func (r *Runner) summarize(p *Plan, rep Report) {
	failed := rep.Code != ExitOK
	if r.out != nil {
		if failed {
			_, _ = fmt.Fprintf(r.out, "plan %q failed at step %d: %d of %d steps ran\n",
				p.Name, rep.Ran, rep.Ran, len(p.steps))
		} else {
			_, _ = fmt.Fprintf(r.out, "plan %q passed: %d steps in %s\n",
				p.Name, len(p.steps), short(rep.Took))
		}
	}
	r.log.Info("plan done",
		"name", p.Name, "code", rep.Code, "ran", rep.Ran, "steps", len(p.steps),
		"took", rep.Took, "error", errorText(rep.Err))
}

// short renders a duration at the resolution a run log is read at: a step over
// loopback takes microseconds and printing it as 0s hides that it happened.
func short(d time.Duration) string { return d.Round(time.Microsecond).String() }

// errorText renders an error for a log record, where a nil error is no text at
// all rather than "<nil>".
func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
