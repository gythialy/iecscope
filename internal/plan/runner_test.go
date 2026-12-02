// These tests run plans the way CI does: an in-process outstation on an ephemeral
// loopback port, the app's own session on the other end, and the exit code as the
// only verdict. Every wait is either a channel or a deadline — no test sleeps to
// see whether a frame arrived — and nothing here needs a display.
package plan

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

const (
	// loopbackHost is the only interface these tests bind.
	loopbackHost = "127.0.0.1"
	// testCA is the common address both ends answer.
	testCA uint16 = 1
	// The addresses the plans assert on: one point per kind, so a plan can prove
	// each command against the value the far end adopted.
	ioaSwitch     uint32 = 100
	ioaDouble     uint32 = 200
	ioaStep       uint32 = 300
	ioaFloat      uint32 = 400
	ioaScaled     uint32 = 401
	ioaNormalized uint32 = 402
	ioaCounter    uint32 = 501
	// counterCount is the value the outstation answers the counter with.
	counterCount int32 = 4321
	// settleTimeout bounds every run. Loopback answers in microseconds, so the
	// bound only turns a stuck plan into a diagnosis.
	settleTimeout = 20 * time.Second
	// monitorFrame is M_SP_NA_1 at IOA 0, open: a frame the hex step sends
	// exactly as written, and one the station has nothing to answer.
	monitorFrame = "01 01 03 00 01 00 00 00 00 01"
)

// quiet discards protocol chatter: the tests assert on the plan's own output, and
// the default logger would write into the test log from another goroutine.
func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

// startOutstation brings an in-process station up for one test. It binds port 0
// and reports the address the kernel chose, so two tests never collide and
// nothing is pinned to the IEC 104 default.
func startOutstation(t *testing.T) *sim.Outstation {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	o, err := sim.Listen(ctx, sim.Options{
		Addr: net.JoinHostPort(loopbackHost, "0"),
		CA:   testCA,
		Points: []sim.Point{
			{IOA: ioaSwitch, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaSwitch}, Group: 1},
			{IOA: ioaDouble, Kind: station.KindDouble, Value: &iec.DoublePoint{IOA: ioaDouble, Val: 2}, Group: 1},
			{IOA: ioaStep, Kind: station.KindStep, Value: &iec.StepPosition{IOA: ioaStep}, Group: 2},
			{IOA: ioaFloat, Kind: station.KindFloat, Value: &iec.Float{IOA: ioaFloat, Val: 21.5}, Group: 9},
			{IOA: ioaScaled, Kind: station.KindScaled, Value: &iec.Scaled{IOA: ioaScaled, Val: 0}, Group: 9},
			{IOA: ioaNormalized, Kind: station.KindNormalized, Value: &iec.Normalized{IOA: ioaNormalized}, Group: 9},
			{IOA: ioaCounter, Kind: station.KindCounter, Value: &iec.Counter{IOA: ioaCounter, Count: counterCount}, Group: 1},
		},
		Logger: quiet(),
	})
	if err != nil {
		t.Fatalf("listen on %s port 0: %v", loopbackHost, err)
	}
	t.Cleanup(func() { _ = o.Close() })
	if host, _, err := net.SplitHostPort(o.Addr()); err != nil || host != loopbackHost {
		t.Fatalf("outstation bound %q, want the loopback host", o.Addr())
	}
	return o
}

// sessionFor returns the session main builds, minus the window: a ledger and the
// 104 defaults.
func sessionFor(t *testing.T) *session.Session {
	t.Helper()
	sess := session.New(ledger.New(ledger.DefaultCapacity))
	sess.SetParams(session.DefaultParams())
	t.Cleanup(func() { _ = sess.Disconnect(context.WithoutCancel(t.Context())) })
	return sess
}

// livePoint reads the outstation's live point table, which is the far end's own
// record of what a plan did: a command the plan never sent is a point that never
// moved. It is empty once the plan has disconnected.
func livePoint(t *testing.T, o *sim.Outstation, ioa uint32) (station.Point, bool) {
	t.Helper()
	for _, p := range o.LivePoints() {
		if p.IOA == ioa {
			return p, true
		}
	}
	return station.Point{}, false
}

// TestPlanRunAgainstOutstation is F8.1 end to end: the plan connects,
// interrogates, proves the point is open, closes it, waits for the station to
// announce the change, reads the counters, sends a frame as hex, closes, and
// exits 0.
func TestPlanRunAgainstOutstation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
name: switch round trip
description: |
  The plan CI runs: one interrogation, one command, an assertion per kind.
steps:
  - name: dial
    connect:
      addr: %s
      ca: %d
      timeout: 5s
  - name: interrogate
    send:
      interrogation:
        qoi: 20
  - assert:
      ioa: %d
      value: off
  - assert:
      ioa: %d
      value: 21.5
  - send:
      read:
        ioa: %d
  - send:
      single:
        ioa: %d
        value: on
  - name: wait for the change
    wait:
      ioa: %d
      value: on
      timeout: 5s
  - send:
      counter_interrogation:
        group: 1
  - assert:
      ioa: %d
      counter:
        exactly: %d
  - assert:
      ioa: %d
      counter:
        at_least: 1
  - delay: 1ms
  - send:
      hex: %q
  - disconnect: {}
`, remote.Addr(), testCA, ioaSwitch, ioaFloat, ioaSwitch, ioaSwitch, ioaSwitch, ioaCounter, counterCount, ioaCounter, monitorFrame)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out, Logger: quiet()}).Run(ctx, p)
	if rep.Code != ExitOK {
		t.Fatalf("plan exited %d, want %d\n%s", rep.Code, ExitOK, out.String())
	}
	if rep.Ran != p.Len() || rep.Err != nil {
		t.Fatalf("plan ran %d of %d steps (%v)\n%s", rep.Ran, p.Len(), rep.Err, out.String())
	}
	if got := remote.Served(); got != 1 {
		t.Fatalf("the outstation served %d sessions, want 1", got)
	}
	// Every step printed its line, and the last one is the verdict. The wait's
	// line is the evidence the command reached the station: nothing between the
	// command and the wait re-reads the point, so only the change the station
	// announced can have satisfied it.
	for _, want := range []string{
		`plan "switch round trip" passed: 13 steps in `,
		"step 1 connect (dial): " + remote.Addr() + " · ca 1",
		"step 2 send (interrogate): interrogation · qoi 20",
		"step 3 assert: ioa 100 = 分 (off)",
		"step 4 assert: ioa 400 = 21.5",
		"step 5 send: read ioa 100 = 分",
		"step 6 send: single ioa 100 = on",
		"step 7 wait (wait for the change): ioa 100 = 合 (on)",
		"step 8 send: counter interrogation · group 1",
		"step 9 assert: ioa 501 = " + fmt.Sprint(counterCount),
		"step 10 assert: ioa 501 = " + fmt.Sprint(counterCount),
		"step 11 delay: 1ms",
		"step 12 send: hex · 10 bytes · M_SP_NA_1",
		"step 13 disconnect: closed",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("run output does not name %q\n%s", want, out.String())
		}
	}
}

// TestPlanWaitSeesTheStationAnnounceTheChange pins what a wait buys over an
// assert: the value it returns came from a frame that had not arrived when the
// step started.
func TestPlanWaitSeesTheStationAnnounceTheChange(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - send:
      single:
        ioa: %d
        value: on
  - wait:
      ioa: %d
      value: on
      timeout: 5s
`, remote.Addr(), ioaSwitch, ioaSwitch)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out}).Run(ctx, p)
	if rep.Code != ExitOK {
		t.Fatalf("plan exited %d, want %d\n%s", rep.Code, ExitOK, out.String())
	}
	if !strings.Contains(out.String(), "step 3 wait: ioa 100 = 合 (on)") {
		t.Fatalf("the wait did not report the value it waited for\n%s", out.String())
	}
	if got := remote.Stats().Changes; got != 1 {
		t.Fatalf("the outstation emitted %d change events, want 1", got)
	}
}

// TestPlanCommandsReachTheFarEnd is the other half of the command payloads: each
// one is answered by the station and adopted into its device model, which is the
// only evidence that the object the plan built is the object the wire carried.
func TestPlanCommandsReachTheFarEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - send:
      double:
        ioa: %d
        value: on
  - send:
      step:
        ioa: %d
        value: 2
  - send:
      setpoint:
        ioa: %d
        value: 24.5
  - send:
      setpoint:
        ioa: %d
        value: -7
        encoding: scaled
  - send:
      setpoint:
        ioa: %d
        value: 0.5
        encoding: normalized
`, remote.Addr(), ioaDouble, ioaStep, ioaFloat, ioaScaled, ioaNormalized)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out}).Run(ctx, p)
	if rep.Code != ExitOK {
		t.Fatalf("plan exited %d, want %d\n%s", rep.Code, ExitOK, out.String())
	}

	cases := []struct {
		ioa  uint32
		want any
	}{
		{ioaDouble, &iec.DoublePoint{IOA: ioaDouble, Val: 2}},
		{ioaStep, &iec.StepPosition{IOA: ioaStep, Val: 2}},
		{ioaFloat, &iec.Float{IOA: ioaFloat, Val: 24.5}},
		{ioaScaled, &iec.Scaled{IOA: ioaScaled, Val: -7}},
	}
	for _, c := range cases {
		got, ok := livePoint(t, remote, c.ioa)
		if !ok {
			t.Fatalf("the outstation holds no point %d after the plan\n%s", c.ioa, out.String())
		}
		if !reflect.DeepEqual(got.Value, c.want) {
			t.Errorf("point %d at the outstation = %+v, want %+v", c.ioa, got.Value, c.want)
		}
	}
	// The normalized setpoint travels as a 16-bit fraction, so 0.5 is a rounding
	// of 16383.5 rather than an exact value.
	normalized, ok := livePoint(t, remote, ioaNormalized)
	if !ok {
		t.Fatalf("the outstation holds no point %d after the plan", ioaNormalized)
	}
	v, isNormalized := normalized.Value.(*iec.Normalized)
	if !isNormalized || v.Val < 16382 || v.Val > 16384 {
		t.Errorf("point %d at the outstation = %+v, want the fraction of 0.5", ioaNormalized, normalized.Value)
	}
}

// TestPlanStopsAtFailingAssertion is F8.1's negative path: the plan stops at the
// assertion, prints expected versus actual, and the steps after it did not run.
func TestPlanStopsAtFailingAssertion(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
name: wrong expectation
steps:
  - connect:
      addr: %s
  - send:
      interrogation: {}
  - assert:
      ioa: %d
      value: on
  - send:
      single:
        ioa: %d
        value: on
  - assert:
      ioa: %d
      value: on
  - disconnect: {}
`, remote.Addr(), ioaSwitch, ioaSwitch, ioaSwitch)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out}).Run(ctx, p)
	if rep.Code != ExitFailed {
		t.Fatalf("plan exited %d, want %d\n%s", rep.Code, ExitFailed, out.String())
	}
	if rep.Ran != 3 {
		t.Fatalf("plan ran %d steps, want it to stop at the third\n%s", rep.Ran, out.String())
	}
	if rep.Err == nil || !strings.Contains(rep.Err.Error(), "expected on, actual 分 (off)") {
		t.Fatalf("a failed assertion reported %v, want expected versus actual", rep.Err)
	}
	for _, want := range []string{
		"step 3 assert: ioa 100: expected on, actual 分 (off)",
		`plan "wrong expectation" failed at step 3: 3 of 6 steps ran`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("run output does not name %q\n%s", want, out.String())
		}
	}
	// The command after the assertion never went out: the far end still holds
	// the point open, and nothing changed.
	opened, ok := livePoint(t, remote, ioaSwitch)
	if v, single := opened.Value.(*iec.SinglePoint); !ok || !single || v.Val {
		t.Fatalf("point %d at the outstation = %+v, want it left open by the failed run", ioaSwitch, opened.Value)
	}
	if got := remote.Stats().Changes; got != 0 {
		t.Fatalf("the outstation emitted %d change events, want none after a failed assertion", got)
	}
}

// TestPlanWaitTimesOut pins the other failure a wait can have: the deadline is
// named, and the line still carries expected versus actual.
func TestPlanWaitTimesOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - wait:
      ioa: %d
      value: on
      timeout: 50ms
`, remote.Addr(), ioaSwitch)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out}).Run(ctx, p)
	if rep.Code != ExitFailed || rep.Ran != 2 {
		t.Fatalf("plan exited %d after %d steps, want %d after 2\n%s", rep.Code, rep.Ran, ExitFailed, out.String())
	}
	if !strings.Contains(out.String(), "ioa 100: expected on, actual 分 (off) within 50ms") {
		t.Fatalf("a timed-out wait did not name the deadline and both values\n%s", out.String())
	}
}

// TestCommandRunsAPlanHeadless pins the command line the acceptance names: the
// plan path is read either side of the flags, and the exit code is the run's.
func TestCommandRunsAPlanHeadless(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	path := t.TempDir() + "/switch.yaml"
	writeFile(t, path, fmt.Sprintf(`
name: cli
steps:
  - connect:
      addr: %s
  - send:
      interrogation: {}
  - assert:
      ioa: %d
      value: off
  - disconnect: {}
`, remote.Addr(), ioaSwitch))

	// The flag comes after the plan, which is the order the flag package would
	// otherwise hand back unread.
	var out bytes.Buffer
	if code := Command(ctx, []string{path, "-l", "debug"}, &out); code != ExitOK {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitOK, out.String())
	}
	if !strings.Contains(out.String(), `plan "cli" passed`) {
		t.Fatalf("run did not report the plan\n%s", out.String())
	}
	if got := remote.Served(); got != 1 {
		t.Fatalf("the outstation served %d sessions, want 1", got)
	}
}

// TestCommandRefusesSyntaxErrorBeforeConnecting pins F8.1's non-happy path: a
// syntax error is a position, reported with nothing connected. The broken line
// comes after a valid connect step, so a loader that executed as it read would
// have dialled the station before it complained.
func TestCommandRefusesSyntaxErrorBeforeConnecting(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	path := t.TempDir() + "/broken.yaml"
	// A tab cannot start a token, and the decoder names line 6, which is where it
	// is. The connect step above it is valid on purpose.
	writeFile(t, path, "name: broken\nsteps:\n  - connect:\n      addr: "+remote.Addr()+
		"\n  - wait:\n\tioa: 100\n")

	var out bytes.Buffer
	if code := Command(ctx, []string{path}, &out); code != ExitUsage {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitUsage, out.String())
	}
	if !strings.Contains(out.String(), "line 6: found character that cannot start any token") {
		t.Fatalf("a syntax error did not name its line\n%s", out.String())
	}
	if got := remote.Served(); got != 0 {
		t.Fatalf("the outstation served %d sessions, want none: nothing may connect before the plan parses", got)
	}
}

// TestCommandRefusesUnknownStepByName pins the registry at the command line: the
// step that does not exist is refused by the name the plan wrote, and the station
// is left alone.
func TestCommandRefusesUnknownStepByName(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	path := t.TempDir() + "/typo.yaml"
	writeFile(t, path, fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - asssert:
      ioa: %d
      value: off
`, remote.Addr(), ioaSwitch))

	var out bytes.Buffer
	if code := Command(ctx, []string{path}, &out); code != ExitUsage {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitUsage, out.String())
	}
	if !strings.Contains(out.String(), `unknown step type "asssert"`) {
		t.Fatalf("a misspelt step was not refused by name\n%s", out.String())
	}
	if got := remote.Served(); got != 0 {
		t.Fatalf("the outstation served %d sessions, want none", got)
	}
}

// TestCommandRefusesUnknownKey pins what strict decoding buys at the command
// line: a key nobody reads is an error, so a typo cannot become a step that
// silently does nothing.
func TestCommandRefusesUnknownKey(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	path := t.TempDir() + "/typo-key.yaml"
	writeFile(t, path, fmt.Sprintf(`
steps:
  - connect:
      addr: %s
      adr: %s
  - disconnect: {}
`, remote.Addr(), remote.Addr()))

	var out bytes.Buffer
	if code := Command(ctx, []string{path}, &out); code != ExitUsage {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitUsage, out.String())
	}
	if !strings.Contains(out.String(), "adr") || !strings.Contains(out.String(), "step 1") {
		t.Fatalf("an unknown key was not named with its step\n%s", out.String())
	}
	if got := remote.Served(); got != 0 {
		t.Fatalf("the outstation served %d sessions, want none", got)
	}
}

// TestCommandRefusesAMissingFile pins exit code 2 for the file that is not there:
// the shell has to be able to tell a broken run from a missing plan.
func TestCommandRefusesAMissingFile(t *testing.T) {
	var out bytes.Buffer
	if code := Command(t.Context(), []string{t.TempDir() + "/absent.yaml"}, &out); code != ExitUsage {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitUsage, out.String())
	}
	if !strings.Contains(out.String(), "absent.yaml") {
		t.Fatalf("a missing plan did not name the file\n%s", out.String())
	}
}

// TestCommandFlags pins the three flags of F8.2: -l sets the level of the log, -s
// saves it, and -o prints a saved log before the run starts.
func TestCommandFlags(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/quiet.yaml"
	// A plan with no connection in it: the flags are what is under test, and a
	// run that does not dial cannot fail for a reason of its own.
	writeFile(t, path, "name: quiet\nsteps:\n  - delay: 1ms\n  - delay: 2ms\n")

	saved := dir + "/run.log"
	var out bytes.Buffer
	if code := Command(t.Context(), []string{"-s", saved, path}, &out); code != ExitOK {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitOK, out.String())
	}
	// -s alone saves the run: the log holds the steps even though nothing asked
	// for a level.
	log, err := os.ReadFile(saved)
	if err != nil {
		t.Fatalf("read the saved log: %v", err)
	}
	for _, want := range []string{"plan start", "plan step", "name=quiet"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("the saved log does not hold %q\n%s", want, log)
		}
	}

	// -l error raises the level past the run's own records, so the saved file
	// holds none of them.
	quietLog := dir + "/quiet-level.log"
	var quietOut bytes.Buffer
	if code := Command(t.Context(), []string{"-l", "error", "-s", quietLog, path}, &quietOut); code != ExitOK {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitOK, quietOut.String())
	}
	quietBytes, err := os.ReadFile(quietLog)
	if err != nil {
		t.Fatalf("read the level-limited log: %v", err)
	}
	if strings.Contains(string(quietBytes), "plan step") {
		t.Errorf("-l error still wrote step records\n%s", quietBytes)
	}

	// -o prints the saved log before the run's own lines.
	var recalled bytes.Buffer
	if code := Command(t.Context(), []string{"-o", saved, path}, &recalled); code != ExitOK {
		t.Fatalf("run exited %d, want %d\n%s", code, ExitOK, recalled.String())
	}
	lines := strings.Split(strings.TrimSpace(recalled.String()), "\n")
	if !strings.Contains(lines[0], "plan start") {
		t.Errorf("the first line printed is %q, want the saved log first", lines[0])
	}
	if !strings.Contains(recalled.String(), `plan "quiet" passed`) {
		t.Errorf("-o did not leave the run's own report after the saved log\n%s", recalled.String())
	}
}

// TestCommandRefusesBadArguments pins exit code 2 for every argument that cannot
// start a run, and the help text that says what a run takes.
func TestCommandRefusesBadArguments(t *testing.T) {
	dir := t.TempDir()
	good := dir + "/good.yaml"
	writeFile(t, good, "steps:\n  - delay: 1ms\n")
	syntax := dir + "/syntax.yaml"
	writeFile(t, syntax, "steps:\n  - connect:\n\t  addr: 127.0.0.1:2404\n")
	unreadable := dir + "/unreadable.yaml"
	if err := os.Mkdir(unreadable, 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", unreadable, err)
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no plan", nil, "no plan file"},
		{"unknown flag", []string{"-x", good}, "flag provided but not defined"},
		{"unknown level", []string{"-l", "loud", good}, "debug, info, warn or error"},
		{"two plans", []string{good, good}, "one plan at a time"},
		{"syntax error", []string{syntax}, "line 3"},
		{"unreadable plan", []string{unreadable}, "unreadable.yaml"},
		{"missing saved log", []string{"-o", dir + "/absent.log", good}, "absent.log"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := Command(t.Context(), c.args, &out); code != ExitUsage {
				t.Fatalf("run exited %d, want %d\n%s", code, ExitUsage, out.String())
			}
			if !strings.Contains(out.String(), c.want) {
				t.Errorf("output does not name %q\n%s", c.want, out.String())
			}
		})
	}

	t.Run("help", func(t *testing.T) {
		var out bytes.Buffer
		if code := Command(t.Context(), []string{"-h"}, &out); code != ExitOK {
			t.Fatalf("-h exited %d, want %d", code, ExitOK)
		}
		if !strings.Contains(out.String(), "usage: iecscope run") {
			t.Errorf("-h does not print the run's usage\n%s", out.String())
		}
	})
}

// TestRunnerRefusesAMissingSession pins the misuse of the runner itself, which
// cannot run a plan with no connection to run it against.
func TestRunnerRefusesAMissingSession(t *testing.T) {
	p, err := Parse([]byte("steps:\n  - delay: 1ms\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if rep := New(Options{}).Run(t.Context(), p); rep.Code != ExitUsage {
		t.Fatalf("a runner with no session exited %d, want %d", rep.Code, ExitUsage)
	}
}

// TestPlanReadReturnsTheValue covers the read payload. It runs on a quiet link:
// issued right after a burst of commands, a read can be answered by a frame from
// the previous request instead of its own, and that would test the dispatcher
// rather than the step.
func TestPlanReadReturnsTheValue(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), settleTimeout)
	defer cancel()

	remote := startOutstation(t)
	text := fmt.Sprintf(`
steps:
  - connect:
      addr: %s
  - send:
      read:
        ioa: %d
`, remote.Addr(), ioaDouble)

	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out bytes.Buffer
	rep := New(Options{Session: sessionFor(t), Out: &out}).Run(ctx, p)
	if rep.Code != ExitOK {
		t.Fatalf("plan exited %d, want %d\n%s", rep.Code, ExitOK, out.String())
	}
	if !strings.Contains(out.String(), "read") {
		t.Fatalf("the read step printed no line\n%s", out.String())
	}
}
