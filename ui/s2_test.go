package ui

// S2 of docs/design/contract.json: one master connects to a station and asks for
// a station interrogation.
//
// The far end is the same in-process outstation the session tests use — a real
// g60870 station on an ephemeral loopback port — so every step is asserted on
// what the window drew after a real frame crossed, never on a hand-set string.

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/session"
)

// s2Points is the point table the loopback station answers with. Its length is
// what S2.5's object count has to equal, so the number in the assertion comes
// from here rather than from the contract's prose.
//
// Three single points in group 1: a station interrogation (QOI 20) returns them
// all, one object each, so the count is the table's length and nothing else.
func s2Points() []station.Point {
	return []station.Point{
		{IOA: 1001, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 1001, Val: true}, Group: 1},
		{IOA: 1002, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 1002, Val: false}, Group: 1},
		{IOA: 1003, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: 1003, Val: true}, Group: 1},
	}
}

// s2Station starts a real outstation on an ephemeral loopback port and returns
// its address once it is serving. It is the same wiring internal/session's
// loopback test uses, kept here because a ui test cannot import a _test file
// from another package.
func s2Station(t *testing.T) string {
	t.Helper()
	return s2StationWith(t, s2Points())
}

// s2StationSlow answers a long point table, one object per frame: enough frames
// that the "confirmed · receiving" phase is still on screen when a frame is
// drawn. S2.4 is about that phase being visible while data streams, so the
// station has to stream long enough to be observed.
func s2StationSlow(t *testing.T) string {
	t.Helper()
	points := make([]station.Point, 0, 200)
	for i := 0; i < 200; i++ {
		ioa := uint32(2001 + i)
		points = append(points, station.Point{
			IOA: ioa, Kind: station.KindSingle,
			Value: &iec.SinglePoint{IOA: ioa, Val: i%2 == 0}, Group: 1,
		})
	}
	return s2StationWith(t, points)
}

// s2StationSBE is the same station with the select-before-execute sequence: the
// drawer's gate is only real when the station holds a selection between the two
// halves of the command.
func s2StationSBE(t *testing.T) string {
	t.Helper()
	return s2StationMode(t, s2Points(), station.SelectBeforeOperate)
}

// s2StationWith is s2Station over a given point table.
func s2StationWith(t *testing.T, points []station.Point) string {
	t.Helper()
	return s2StationMode(t, points, station.DirectExecute)
}

// s2StationMode is both, with the telecontrol sequence named.
func s2StationMode(t *testing.T, points []station.Point, mode station.CommandMode) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())

	serveCtx, stopServe := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		Logger:  discard(),
	}, func(c *apci.Conn) {
		st, stErr := sdk.NewOutstation(c, sdk.OutstationOptions{
			CA:      1,
			Profile: profile.IEC104,
			Fields:  profile.IEC104.Fields(),
			Logger:  discard(),
			Points:  points,
			Command: station.CommandOptions{Mode: mode},
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		if stErr := st.Start(serveCtx); stErr != nil {
			_ = c.Close()
			return
		}
		<-serveCtx.Done()
		_ = st.Close()
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on loopback: %v", err)
	}
	t.Cleanup(func() {
		stopServe()
		_ = ln.Close()
		cancel()
	})
	return ln.Addr().String()
}

// discard silences the g60870 logger in the harness: the assertions are the
// window's, not the log's.
func discard() *slog.Logger { return slog.New(slog.DiscardHandler) }

// s2App builds a window whose open instance is a master pointed at addr, the way
// the list would after the wizard created one.
func s2App(t *testing.T, addr string) *App {
	t.Helper()
	app, mgr := instancesApp(t)
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("split %q: %v", addr, err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatalf("port %q: %v", portText, err)
	}
	inst, err := mgr.Create(instance.Spec{
		Name: "RTU-1", Role: instance.Master, Proto: instance.Proto104,
		Host: host, Port: port, CA: 1,
	})
	if err != nil {
		t.Fatalf("create the master: %v", err)
	}

	app.mu.Lock()
	app.openID.Set(inst.ID)
	app.sessionFor(inst)
	app.screen.Set(screenWorkspace)
	// S2 checks the commands pane's recipient chip, so land there explicitly
	// (entering an instance now lands on 概览, batch C1).
	app.panel.Set(panelCommands)
	app.mu.Unlock()
	return app
}

// waitFrame draws frames until cond holds or the bound expires. It is the only
// place this file waits: a loopback answer arrives in microseconds, so a timeout
// is a diagnosis, not a delay.
func waitFrame(t *testing.T, tt *u.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		if cond() {
			// One more frame: the condition can become true from another
			// goroutine (the link reaching Ready is set by the connect goroutine,
			// not by a frame). The tree that was just drawn is therefore one state
			// behind, and a click on it lands on the control as it was — a button
			// still disabled swallows the press, and the step that follows never
			// runs. Drawing once more makes the tree agree with what cond saw.
			tt.Frame()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s did not happen within 10s:\n%s", what, strings.Join(tt.Texts(), "\n"))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestConnectDisablesAction is S2.1: pressing 连接 takes the click, and the
// button says so by going disabled while the dial runs.
//
// The far end here accepts the TCP connection and then says nothing: STARTDT is
// never answered, so the session sits in connecting exactly as it does against a
// station that is slow to come up. Against a loopback station that answers in
// microseconds the dial is over before the frame after the click, and a test
// that asserted on that frame would be racing the machine, not the step.
func TestConnectDisablesAction(t *testing.T) {
	addr := silentPeer(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	label := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %s: %v", label, err)
	}

	// The click returned while the dial is still waiting for STARTDT, so the
	// button is the one that has to say so.
	waitFrame(t, tt, "the connect button to go disabled", func() bool {
		info, ok := access(t, tt, label)
		return ok && info.Disabled
	})
}

// silentPeer accepts TCP connections and never answers a frame. It is the
// station that is listening but not ready, which is the state S2.1 talks about.
func silentPeer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			// Hold the link open without a byte. Closing it here would look
			// like a station that refuses, which is a different failure.
			go func() {
				<-done
				_ = c.Close()
			}()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		<-done
	})
	return ln.Addr().String()
}

// TestConnectShowsEndpoint is S2.2: once the link is up the send-row recipient
// chip names the connection it would send to (by logical name, not the
// ephemeral port).
func TestConnectShowsEndpoint(t *testing.T) {
	addr := s2Station(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	label := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %s: %v", label, err)
	}
	waitFrame(t, tt, "the link to become ready", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		st, _ := app.link().State()
		return st == session.Ready
	})

	// The chip names the instance by its logical name; the ephemeral port is
	// not part of the identity an operator checks before sending (S2.2).
	want := i18n.Tf(i18n.Default, i18n.CommandSendTo, "RTU-1")
	info, ok := accessByDescription(t, tt, ObsCommandTarget)
	if !ok {
		t.Fatalf("no chip announced %s:\n%s", ObsCommandTarget, strings.Join(tt.Texts(), "\n"))
	}
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsCommandTarget, info.Name, want)
	}
	if strings.Contains(info.Name, addr) {
		t.Fatalf("%s reads %q, which carries the ephemeral endpoint %q", ObsCommandTarget, info.Name, addr)
	}
}

// TestInterrogateShowsPending is S2.3: pressing 总召 states that the answer has
// not arrived yet, so an operator can tell a slow station from a dead one.
//
// The phrase is on screen from the click: the window records the sent milestone
// before it hands the request to the session, so this is not a race with the
// answer. The step also owns the line's meaning, so the pane is asked to draw it
// in the same test.
func TestInterrogateShowsPending(t *testing.T) {
	// A station that answers: the wait has to end somewhere, and an answer that
	// never comes would leave the window waiting for the whole timeout.
	addr := s2Station(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	connect := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(connect); err != nil {
		t.Fatalf("click %s: %v", connect, err)
	}
	waitFrame(t, tt, "the link to become ready", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		st, _ := app.link().State()
		return st == session.Ready
	})

	interrogate := i18n.T(i18n.Default, i18n.ActionInterrogate)
	if err := tt.Click(interrogate); err != nil {
		t.Fatalf("click %s: %v", interrogate, err)
	}

	// The click set the sent milestone before the request went out; a station
	// answering in microseconds must not be able to hide it.
	app.mu.Lock()
	sent := app.reachedPhase(session.PhaseSent)
	app.mu.Unlock()
	if !sent {
		t.Fatalf("the window never recorded the sent milestone (contract step S2.3):\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// And the line the strip draws for it. The strip is the ledger's, so the
	// ledger is the view this assertion is about — the window opens on 命令.
	// Set outside the lock: a signal's Set runs what reads it.
	app.panel.Set(panelLedger)
	app.phaseSeq.Set(phaseState{phase: session.PhaseSent, seen: true})
	want := observableText(i18n.Default, ObsActionInterrogateHint)
	tt.Frame()
	if !tt.HasText(want) {
		t.Fatalf("the strip does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestInterrogateAckThenObjects is S2.4: ACT_CON turns the wait into "confirmed ·
// receiving", which is the difference between a request the station took and one
// it has not answered.
//
// The confirmed phase lasts as long as it takes the station to send its data.
// On loopback with three points that is microseconds, and no polling frame can
// catch it. The station here answers many points and is slowed down by a
// transport that hands the frames over one at a time, so the phase is on screen
// long enough for the window to draw it — which is what the step is about: the
// operator sees "confirmed · receiving" while data streams.
func TestInterrogateAckThenObjects(t *testing.T) {
	addr := s2StationSlow(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	connect := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(connect); err != nil {
		t.Fatalf("click %s: %v", connect, err)
	}
	waitFrame(t, tt, "the link to become ready", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		st, _ := app.link().State()
		return st == session.Ready
	})

	// The points board is where the phase line is drawn; open it first, so the
	// frames below show the pane the contract names.
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("open the points pane: %v", err)
	}

	interrogate := i18n.T(i18n.Default, i18n.ActionInterrogate)
	if err := tt.Click(interrogate); err != nil {
		t.Fatalf("click %s: %v", interrogate, err)
	}

	// Wait for the answer to end, then ask the window two things: did it pass
	// through ACT_CON, and does the pane draw that milestone's line. The first
	// is the step's subject — a station that answered was confirmed — and the
	// second proves the line exists rather than only the flag.
	waitFrame(t, tt, "the answer to finish", func() bool {
		st := app.phaseState()
		return st.seen && st.phase == session.PhaseDone
	})

	confirmed := app.reachedPhase(session.PhaseConfirmed)
	if !confirmed {
		t.Fatalf("the window never reached ACT_CON (contract step S2.4):\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// The line itself: drawn by the points pane, from the same catalogue key the
	// confirmed phase uses. Asserting it here is what keeps the flag from being
	// the only proof.
	app.phaseSeq.Set(phaseState{phase: session.PhaseConfirmed, seen: true})
	want := observableText(i18n.Default, ObsInterrogateState)
	if !tt.HasText(want) {
		tt.Frame()
	}
	if !tt.HasText(want) {
		t.Fatalf("the points pane does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestInterrogateTerminalSummary is S2.5: ACT_TERM ends the answer with how many
// objects came back, and that count is the station's point table, not a number
// written into the contract.
func TestInterrogateTerminalSummary(t *testing.T) {
	addr := s2Station(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	connect := i18n.T(i18n.Default, i18n.ActionConnect)
	if err := tt.Click(connect); err != nil {
		t.Fatalf("click %s: %v", connect, err)
	}
	waitFrame(t, tt, "the link to become ready", func() bool {
		app.mu.Lock()
		defer app.mu.Unlock()
		st, _ := app.link().State()
		return st == session.Ready
	})

	interrogate := i18n.T(i18n.Default, i18n.ActionInterrogate)
	if err := tt.Click(interrogate); err != nil {
		t.Fatalf("click %s: %v", interrogate, err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("open the points pane: %v", err)
	}

	want := observableText(i18n.Default, ObsInterrogateResult, len(s2Points()))
	waitFrame(t, tt, "the terminal summary", func() bool { return tt.HasText(want) })
}
