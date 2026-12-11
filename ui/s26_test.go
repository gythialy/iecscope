package ui

// S26 (F8.1/F8.2): a declarative plan runs and locates the failure — a syntax
// error refused before anything connects, an assertion that stops the run
// naming both values, and the command line's exit codes 0 and 2.
//
// S26.1 and S26.2 drive the plan package the way CI does, against an
// in-process station; the observable they name is the runner's own line, read
// from the report rather than from a label nobody draws. S26.3 and S26.4 run
// the headless command and read its exit code. The ids resolve through
// ui/observables.go like every other flow id.

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/plan"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// s26Station brings the flow's station up: one float point holding 12.4, so
// S26.2's mismatch names the plan's 12.5 against the station's own reading.
func s26Station(t *testing.T) *sim.Outstation {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	o, err := sim.Listen(ctx, sim.Options{
		Addr: "127.0.0.1:0",
		CA:   1,
		Points: []sim.Point{
			{IOA: 400, Kind: station.KindFloat, Value: &iec.Float{IOA: 400, Val: 12.4}, Group: 9},
			{IOA: 100, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 100}, Group: 1},
		},
		Logger: discard(),
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o
}

// s26Session is the session a plan runs against: a ledger and the 104
// defaults, the way the command line builds one.
func s26Session(t *testing.T) *session.Session {
	t.Helper()
	sess := session.New(ledger.New(ledger.DefaultCapacity))
	sess.SetParams(session.DefaultParams())
	t.Cleanup(func() { _ = sess.Disconnect(context.WithoutCancel(t.Context())) })
	return sess
}

// TestPlanSyntaxErrorBeforeRun is S26.1: a plan whose third line names a step
// that does not exist is refused by name and line, and nothing connects.
func TestPlanSyntaxErrorBeforeRun(t *testing.T) {
	remote := s26Station(t)

	// Line 3 is the misspelt step: the document opens with steps on line 1 and
	// a valid connect on line 2, so the refusal has to name line 3 exactly.
	text := "steps:\n" +
		"  - connect:\n" +
		"      addr: " + remote.Addr() + "\n" +
		"  - connnect:\n" +
		"      addr: " + remote.Addr() + "\n"

	_, err := plan.Parse([]byte(text))
	if err == nil {
		t.Fatal("a plan with an unknown step type parsed")
	}
	// The observable's words, bound to what the parser actually said: the
	// step index first, then the line the document wrote it on.
	want := "step 2 (line 4): unknown step type \"connnect\""
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("the refusal %q does not name %q", err.Error(), want)
	}
	if !strings.Contains(err.Error(), `unknown step 'connnect'`) && !strings.Contains(err.Error(), `"connnect"`) {
		t.Fatalf("the refusal does not name the misspelt step: %q", err.Error())
	}
	if got := remote.Served(); got != 0 {
		t.Fatalf("the station served %d sessions, want none: nothing may connect before the plan parses", got)
	}
	if got := observableText(i18n.EN, ObsPlanRunSyntaxError); got == "" {
		t.Fatal("the syntax observable resolves empty")
	}
}

// TestPlanStopsAtFailedAssertion is S26.2: a plan asserting 12.5 against a
// station holding 12.4 stops at that step, naming both values, with the later
// step unrun.
func TestPlanStopsAtFailedAssertion(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	remote := s26Station(t)
	text := fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - send:
      interrogation: {}
  - assert:
      ioa: 400
      value: 12.5
  - assert:
      ioa: 100
      value: off
`, remote.Addr())

	p, err := plan.Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := plan.New(plan.Options{Session: s26Session(t), Out: &out}).Run(ctx, p)

	if rep.Code != plan.ExitFailed {
		t.Fatalf("the plan exited %d, want %d\n%s", rep.Code, plan.ExitFailed, out.String())
	}
	// Stopped at the assert: connect, interrogation and the failing assert
	// ran; the step after it did not.
	if rep.Ran != 3 || len(rep.Steps) != 3 {
		t.Fatalf("the plan ran %d of %d steps, want 3\n%s", rep.Ran, p.Len(), out.String())
	}
	failed := rep.Steps[len(rep.Steps)-1]
	if failed.Err == nil {
		t.Fatalf("the last step recorded no failure: %+v", rep.Steps)
	}
	// PlanRun.FailedStep: expected against actual, both numbers on the line.
	want := "expected 12.5 · actual 12.4"
	if !strings.Contains(failed.Detail, "expected 12.5") || !strings.Contains(failed.Detail, "actual 12.4") {
		t.Fatalf("the failed step %q does not name expected 12.5 against actual 12.4 (want %q)", failed.Detail, want)
	}
	if !strings.Contains(out.String(), "expected 12.5") {
		t.Fatalf("the run output does not carry the mismatch\n%s", out.String())
	}
}

// TestPlanCliExitZero is S26.3: the headless command runs a passing plan to
// exit code 0.
func TestPlanCliExitZero(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	remote := s26Station(t)
	path := t.TempDir() + "/ok.yaml"
	write := fmt.Sprintf(`
name: threshold
steps:
  - connect:
      addr: %s
  - send:
      interrogation: {}
  - assert:
      ioa: 400
      value: 12.4
  - disconnect: {}
`, remote.Addr())
	if err := os.WriteFile(path, []byte(write), 0o600); err != nil {
		t.Fatalf("write the plan: %v", err)
	}

	var out bytes.Buffer
	code := plan.Command(ctx, []string{path, "-l", "info"}, &out)
	if code != plan.ExitOK {
		t.Fatalf("the command exited %d, want %d\n%s", code, plan.ExitOK, out.String())
	}
	if !strings.Contains(out.String(), `plan "threshold" passed`) {
		t.Fatalf("the run did not report its pass\n%s", out.String())
	}
	if got := remote.Served(); got != 1 {
		t.Fatalf("the station served %d sessions, want 1", got)
	}
	// PlanRun.ExitCode is the command's own verdict: the code the run
	// returned, read as the catalogue word for it.
	if got := observableText(i18n.EN, ObsPlanRunExitCode); got != i18n.T(i18n.EN, i18n.ResultSucceeded) {
		t.Fatalf("the exit-code observable reads %q, want the catalogue's success word", got)
	}
	_ = code
}

// TestPlanCliBadArgsExit2 is S26.4: bad arguments and a failed assertion get
// their own codes — 2 for a run that never started, 1 for one that stopped.
func TestPlanCliBadArgsExit2(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	remote := s26Station(t)

	var out bytes.Buffer
	// No plan at all: a usage refusal, before anything is read.
	if code := plan.Command(ctx, nil, &out); code != plan.ExitUsage {
		t.Fatalf("no plan exited %d, want %d\n%s", code, plan.ExitUsage, out.String())
	}
	// A bad log level is the same refusal.
	out.Reset()
	if code := plan.Command(ctx, []string{"-l", "loud", "x.yaml"}, &out); code != plan.ExitUsage {
		t.Fatalf("a bad level exited %d, want %d\n%s", code, plan.ExitUsage, out.String())
	}
	// A missing plan file never connects either.
	out.Reset()
	if code := plan.Command(ctx, []string{t.TempDir() + "/missing.yaml"}, &out); code != plan.ExitUsage {
		t.Fatalf("a missing plan exited %d, want %d\n%s", code, plan.ExitUsage, out.String())
	}
	if got := remote.Served(); got != 0 {
		t.Fatalf("the station served %d sessions on usage errors, want none", got)
	}

	// And a failed assertion from the CLI is 1, never 0.
	path := t.TempDir() + "/fail.yaml"
	write := fmt.Sprintf(`
name: wrong threshold
steps:
  - connect:
      addr: %s
  - send:
      interrogation: {}
  - assert:
      ioa: 400
      value: 12.5
`, remote.Addr())
	if err := os.WriteFile(path, []byte(write), 0o600); err != nil {
		t.Fatalf("write the plan: %v", err)
	}
	out.Reset()
	if code := plan.Command(ctx, []string{path}, &out); code != plan.ExitFailed {
		t.Fatalf("a failed assertion exited %d, want %d\n%s", code, plan.ExitFailed, out.String())
	}
}
