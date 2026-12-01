package sim_test

// F10.1 is asserted the way the feature asks: an external master — g60870's
// own sdk master, not this app's session — interrogates the built-in outstation
// and gets the configured table back, then commands one point and the table
// changes. F10.2 is asserted with the patrol running against an outstation in
// the same process, on its exit code and its log.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/sim"
)

const (
	// testCA is the common address the simulator answers.
	testCA uint16 = 1
	// settleLimit bounds every wait in this file.
	settleLimit = 15 * time.Second
)

func fields() iec.FieldLengths { return profile.IEC104.Fields() }

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

// table is the point table F10.1 accepts against: one point of each of the
// three kinds the pane offers first, at addresses that keep their order.
func table() []sim.Point {
	return []sim.Point{
		{IOA: 100, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 100}, Group: 1},
		{IOA: 200, Kind: station.KindDouble, Value: &iec.DoublePoint{IOA: 200, Val: 2}, Group: 1},
		{IOA: 300, Kind: station.KindFloat, Value: &iec.Float{IOA: 300, Val: 21.5}, Group: 1},
	}
}

// simStation starts the simulated outstation on an ephemeral loopback port.
func simStation(t *testing.T, ctx context.Context, points []sim.Point) *sim.Outstation {
	t.Helper()
	o, err := sim.Listen(ctx, sim.Options{
		Addr:   net.JoinHostPort("127.0.0.1", "0"),
		CA:     testCA,
		Points: points,
		Logger: quiet(),
	})
	if err != nil {
		t.Fatalf("start the simulator: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o
}

// externalMaster is a master outside this app: sdk's own, with a collector for
// what it receives.
type externalMaster struct {
	m     *sdk.Master
	mu    sync.Mutex
	asdus []*iec.ASDU
}

func dialExternal(t *testing.T, ctx context.Context, addr string) *externalMaster {
	t.Helper()
	em := &externalMaster{}
	m, err := sdk.NewMaster(ctx, addr, sdk.MasterOptions{
		CA:      testCA,
		Profile: profile.IEC104,
		Fields:  fields(),
		Timeout: 5 * time.Second,
		Logger:  quiet(),
		OnASDU: func(a *iec.ASDU) {
			em.mu.Lock()
			em.asdus = append(em.asdus, a)
			em.mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	if err := m.Start(ctx); err != nil {
		t.Fatalf("start against %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = m.Stop(context.WithoutCancel(ctx)) })
	em.m = m
	return em
}

// take returns the ASDUs collected so far and forgets them.
func (em *externalMaster) take() []*iec.ASDU {
	em.mu.Lock()
	defer em.mu.Unlock()
	out := em.asdus
	em.asdus = nil
	return out
}

// interrogationAnswers splits collected ASDUs into complete answers: the data
// frames of one answer, closed by its activation termination.
func interrogationAnswers(asdus []*iec.ASDU) [][]*iec.ASDU {
	var answers [][]*iec.ASDU
	var current []*iec.ASDU
	for _, a := range asdus {
		switch {
		case a.Type == iec.CICNA1 && a.Cause.Reason == iec.COTActivationTerminated:
			if len(current) > 0 {
				answers = append(answers, current)
				current = nil
			}
		case a.Cause.Reason == iec.COT(station.QOIStation):
			current = append(current, a)
		}
	}
	return answers
}

// TestExternalMasterInterrogatesTheBuiltInOutstation is F10.1's core: an
// external master asks the built-in station for its table and gets every point,
// in the configured order, with the configured values.
func TestExternalMasterInterrogatesTheBuiltInOutstation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	o := simStation(t, ctx, table())
	em := dialExternal(t, ctx, o.Addr())

	if err := em.m.Interrogate(ctx, station.QOIStation); err != nil {
		t.Fatalf("interrogation: %v", err)
	}
	answers := interrogationAnswers(em.take())
	if len(answers) == 0 {
		t.Fatal("the station answered no interrogation")
	}
	answer := answers[len(answers)-1]
	want := table()
	if len(answer) != len(want) {
		t.Fatalf("the answer holds %d data frames, want one per point (%d)", len(answer), len(want))
	}
	for i, spec := range want {
		a := answer[i]
		if n := len(a.Objects); n != 1 {
			t.Fatalf("frame %d carries %d objects, want 1", i, n)
		}
		if got := a.Objects[0]; a.Objects[0].Addr() != spec.IOA || !reflect.DeepEqual(got, spec.Value) {
			t.Fatalf("point %d of the answer is IOA %d %+v, want IOA %d %+v",
				i, got.Addr(), got, spec.IOA, spec.Value)
		}
	}

	// One command: the point table changes and the station announces it.
	em.take()
	if err := em.m.Execute(ctx, &iec.SingleCommand{IOA: 100, On: true}); err != nil {
		t.Fatalf("execute C_SC_NA_1 on IOA 100: %v", err)
	}
	waitFor(t, "the simulator to apply the command", func() bool {
		for _, p := range o.LivePoints() {
			if v, ok := p.Value.(*iec.SinglePoint); ok && p.IOA == 100 && v.Val {
				return true
			}
		}
		return false
	})
	// The change frame is the station's own announcement, and it travels after
	// the table it describes: the wait drains whatever has arrived so far and
	// keeps draining until the spontaneous frame shows up, so the assertion is
	// about the station rather than about how fast this machine is.
	changes := 0
	waitFor(t, "the station to announce the change", func() bool {
		for _, a := range em.take() {
			if a.Cause.Reason == iec.COTSpontaneous {
				changes++
			}
		}
		return changes > 0
	})
	waitFor(t, "the station to count the change", func() bool { return o.Stats().Changes > 0 })
}

// TestOperatorEditReachesTheLiveSession is the "point table the operator edits"
// half of F10.1: an edit made while a master is connected is answered by the
// next interrogation, without a reconnect.
func TestOperatorEditReachesTheLiveSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	o := simStation(t, ctx, table())
	em := dialExternal(t, ctx, o.Addr())
	if err := em.m.Interrogate(ctx, station.QOIStation); err != nil {
		t.Fatalf("first interrogation: %v", err)
	}
	em.take()

	// The operator closes the switch and adds a fourth point.
	closed, err := sim.Value(station.KindSingle, 100, "合")
	if err != nil {
		t.Fatalf("build the value: %v", err)
	}
	if err := o.SetPoint(sim.Point{IOA: 100, Kind: station.KindSingle, Value: closed, Group: 1}); err != nil {
		t.Fatalf("edit point 100: %v", err)
	}
	added, err := sim.Value(station.KindCounter, 400, "42")
	if err != nil {
		t.Fatalf("build the counter: %v", err)
	}
	if err := o.SetPoint(sim.Point{IOA: 400, Kind: station.KindCounter, Value: added, Group: 2}); err != nil {
		t.Fatalf("add point 400: %v", err)
	}
	if got := len(o.Points()); got != 4 {
		t.Fatalf("the table holds %d points after the edit, want 4", got)
	}

	if err := em.m.Interrogate(ctx, station.QOIStation); err != nil {
		t.Fatalf("interrogation after the edit: %v", err)
	}
	answers := interrogationAnswers(em.take())
	if len(answers) == 0 {
		t.Fatal("the station answered no interrogation after the edit")
	}
	answer := answers[len(answers)-1]
	var sawClosed, sawCounter bool
	for _, a := range answer {
		for _, obj := range a.Objects {
			switch v := obj.(type) {
			case *iec.SinglePoint:
				if v.IOA == 100 && v.Val {
					sawClosed = true
				}
			case *iec.Counter:
				if v.IOA == 400 && v.Count == 42 {
					sawCounter = true
				}
			}
		}
	}
	if !sawClosed {
		t.Fatalf("the edited point was not answered closed: %v", answer)
	}
	if !sawCounter {
		t.Fatalf("the added point was not answered: %v", answer)
	}
}

// TestPatrolAgainstInProcessOutstation is F10.2's acceptance: the patrol
// connects, interrogates, watches, and writes a log. A clean run writes no
// deviation line and exits 0.
func TestPatrolAgainstInProcessOutstation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	o := simStation(t, ctx, table())
	var log bytes.Buffer
	report, err := sim.Patrol(ctx, sim.PatrolOptions{
		Addr:       o.Addr(),
		CA:         testCA,
		Iterations: 3,
		Period:     20 * time.Millisecond,
		Expect:     sim.Expected(o.Points()),
		Log:        &log,
		Logger:     quiet(),
	})
	if err != nil {
		t.Fatalf("patrol: %v", err)
	}
	if report.Code != sim.ExitClean {
		t.Fatalf("a clean patrol exited %d, want %d\n%s", report.Code, sim.ExitClean, log.String())
	}
	if report.Iterations != 3 {
		t.Fatalf("the patrol ran %d iterations, want 3", report.Iterations)
	}
	if report.Deviations != 0 {
		t.Fatalf("a clean patrol recorded %d deviations\n%s", report.Deviations, log.String())
	}
	if report.Answered != len(table()) {
		t.Fatalf("the last interrogation answered %d points, want %d", report.Answered, len(table()))
	}
	if !report.Link {
		t.Fatal("the report says the link never came up")
	}

	text := log.String()
	for _, want := range []string{"# iecscope patrol", "退出码 0", "轮次 3", "偏离 0"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the log does not hold %q:\n%s", want, text)
		}
	}
	// The log lists only the steps that deviated: a clean run has no step lines
	// at all, so nothing here starts a line with a timestamp and an iteration.
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		t.Fatalf("a clean patrol wrote a step line: %q", line)
	}
	// The log is one header and one summary line.
	if got := len(strings.Split(strings.TrimSpace(text), "\n")); got != 2 {
		t.Fatalf("the clean log holds %d lines, want 2:\n%s", got, text)
	}
}

// TestPatrolMissingPointsExitCode is the second condition F10.2's exit code has
// to separate: the link came up, the interrogation completed, and an expected
// point was not in the answer.
func TestPatrolMissingPointsExitCode(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	o := simStation(t, ctx, table())
	var log bytes.Buffer
	report, err := sim.Patrol(ctx, sim.PatrolOptions{
		Addr:       o.Addr(),
		CA:         testCA,
		Iterations: 2,
		Period:     10 * time.Millisecond,
		Expect:     []uint32{100, 200, 999},
		Log:        &log,
		Logger:     quiet(),
	})
	if err != nil {
		t.Fatalf("patrol: %v", err)
	}
	if report.Code != sim.ExitPointsMissing {
		t.Fatalf("the patrol exited %d, want %d\n%s", report.Code, sim.ExitPointsMissing, log.String())
	}
	if len(report.Missing) != 1 || report.Missing[0] != 999 {
		t.Fatalf("the report names %v as missing, want [999]", report.Missing)
	}
	if !strings.Contains(log.String(), "999") {
		t.Fatalf("the log does not name the missing address:\n%s", log.String())
	}
	if report.Deviations == 0 {
		t.Fatalf("a patrol with a missing point recorded no deviation:\n%s", log.String())
	}
	if report.Answered != 2 {
		t.Fatalf("the last interrogation answered %d expected points, want 2", report.Answered)
	}
}

// TestPatrolNoLinkExitCode is the first condition: nothing answered on the
// address, so the patrol never interrogated anything.
func TestPatrolNoLinkExitCode(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	// A port nothing listens on: bind one, read it back, and close it.
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", "0"))
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("release the port: %v", err)
	}

	var log bytes.Buffer
	report, err := sim.Patrol(ctx, sim.PatrolOptions{
		Addr:            addr,
		CA:              testCA,
		Iterations:      1,
		Period:          10 * time.Millisecond,
		ConnectAttempts: 1,
		Log:             &log,
		Logger:          quiet(),
	})
	if err != nil {
		t.Fatalf("patrol: %v", err)
	}
	if report.Code != sim.ExitNoLink {
		t.Fatalf("a patrol with no station exited %d, want %d\n%s", report.Code, sim.ExitNoLink, log.String())
	}
	if report.Link {
		t.Fatal("the report claims the link came up")
	}
	if report.Iterations != 0 {
		t.Fatalf("the patrol ran %d iterations with no link", report.Iterations)
	}
	if !strings.Contains(log.String(), "链路未建立") {
		t.Fatalf("the log does not say the link never came up:\n%s", log.String())
	}
	// The three codes are distinct, so a caller can branch on them.
	if sim.ExitClean == sim.ExitNoLink || sim.ExitNoLink == sim.ExitPointsMissing || sim.ExitClean == sim.ExitPointsMissing {
		t.Fatal("two exit codes share a value")
	}
}

// TestPatrolReconnectsAfterTheStationRestarts is F10.2's restart path: the
// station goes away mid-patrol, the patrol records the deviation, and it carries
// on once the station is back.
func TestPatrolReconnectsAfterTheStationRestarts(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()

	first, err := sim.Listen(ctx, sim.Options{
		Addr: net.JoinHostPort("127.0.0.1", "0"), CA: testCA, Points: table(), Logger: quiet(),
	})
	if err != nil {
		t.Fatalf("start the simulator: %v", err)
	}
	addr := first.Addr()

	var (
		log    bytes.Buffer
		mu     sync.Mutex
		done   = make(chan sim.Report, 1)
		outErr error
	)
	go func() {
		report, err := sim.Patrol(ctx, sim.PatrolOptions{
			Addr:            addr,
			CA:              testCA,
			Iterations:      8,
			Period:          60 * time.Millisecond,
			Expect:          sim.Expected(table()),
			ConnectAttempts: 3,
			RetryDelay:      50 * time.Millisecond,
			Log: writerFunc(func(b []byte) (int, error) {
				mu.Lock()
				defer mu.Unlock()
				return log.Write(b)
			}),
			Logger: quiet(),
		})
		mu.Lock()
		outErr = err
		mu.Unlock()
		done <- report
	}()

	// Let the patrol interrogate once, then take the station away and bring it
	// back on the same address.
	time.Sleep(150 * time.Millisecond)
	if err := first.Close(); err != nil {
		t.Fatalf("stop the simulator: %v", err)
	}
	time.Sleep(300 * time.Millisecond)
	second, err := sim.Listen(ctx, sim.Options{
		Addr: addr, CA: testCA, Points: table(), Logger: quiet(),
	})
	if err != nil {
		t.Fatalf("restart the simulator on %s: %v", addr, err)
	}
	defer func() { _ = second.Close() }()

	var report sim.Report
	select {
	case report = <-done:
	case <-time.After(settleLimit):
		t.Fatal("the patrol did not finish")
	}

	mu.Lock()
	text, err := log.String(), outErr
	mu.Unlock()
	if err != nil {
		t.Fatalf("patrol: %v", err)
	}
	if !strings.Contains(text, "退出码") {
		t.Fatalf("the patrol wrote no summary:\n%s", text)
	}
	// The restart is a deviation the log has to carry.
	if !strings.Contains(text, "链路") {
		t.Fatalf("the log does not record the link trouble:\n%s", text)
	}
	if strings.Contains(text, "退出码 1") {
		t.Fatalf("the patrol reports the link never came up, but it was up before and after:\n%s", text)
	}
	if report.Code != sim.ExitClean {
		t.Fatalf("the patrol exited %d after the station came back, want %d:\n%s", report.Code, sim.ExitClean, text)
	}
}

// writerFunc adapts a function to io.Writer, so the test can hold the log's
// mutex while the patrol goroutine writes.
type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

// waitFor blocks until cond reports true, or fails the test.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(settleLimit)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out after %s waiting for %s", settleLimit, what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// TestSimulatorRefusesAnEmptyPointTable is F10.1's negative path: an empty
// table is an explicit refusal, not a station that silently answers nothing.
func TestSimulatorRefusesAnEmptyPointTable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	o, err := sim.Listen(ctx, sim.Options{Addr: net.JoinHostPort("127.0.0.1", "0"), CA: testCA})
	if !errors.Is(err, sim.ErrNoPointTable) {
		if o != nil {
			_ = o.Close()
		}
		t.Fatalf("starting with an empty table = %v, want %v", err, sim.ErrNoPointTable)
	}
}

// TestValueParsing pins the editor's rule: the value a row holds is the object
// the wire carries, and a value outside the encoding is refused.
func TestValueParsing(t *testing.T) {
	closed, err := sim.Value(station.KindSingle, 7, "合")
	if err != nil {
		t.Fatalf("single: %v", err)
	}
	if v, ok := closed.(*iec.SinglePoint); !ok || !v.Val || v.IOA != 7 {
		t.Fatalf("合 became %+v", closed)
	}
	opened, err := sim.Value(station.KindSingle, 7, "分")
	if err != nil {
		t.Fatalf("single: %v", err)
	}
	if v := opened.(*iec.SinglePoint); v.Val {
		t.Fatalf("分 became closed: %+v", v)
	}
	if _, err := sim.Value(station.KindScaled, 1, "40000"); !errors.Is(err, sim.ErrPointValue) {
		t.Fatalf("a scaled value past the encoding = %v, want %v", err, sim.ErrPointValue)
	}
	if _, err := sim.Value(station.KindCounter, 1, "4294967296"); !errors.Is(err, sim.ErrPointValue) {
		t.Fatalf("a counter past int32 = %v, want %v", err, sim.ErrPointValue)
	}
	if _, err := sim.Value(station.KindDouble, 1, "9"); !errors.Is(err, sim.ErrPointValue) {
		t.Fatalf("a double point outside 0..3 = %v, want %v", err, sim.ErrPointValue)
	}
	for _, kind := range []station.ValueKind{
		station.KindSingle, station.KindDouble, station.KindStep, station.KindBits,
		station.KindNormalized, station.KindScaled, station.KindFloat, station.KindCounter,
	} {
		if _, err := sim.Value(kind, 1, "1"); err != nil {
			t.Fatalf("%s did not accept a plain value: %v", kind, err)
		}
	}
	if got := fmt.Sprint(sim.Expected(table())); got != "[100 200 300]" {
		t.Fatalf("Expected(table()) = %s, want [100 200 300]", got)
	}
}
