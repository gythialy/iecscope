package ui

// S4-a of docs/design/contract.json: a 104 outstation answers several masters.
//
// The two steps here are the list's side of it — how many masters the station is
// answering, going up as they dial in and down as they leave. S4.2 and S4.3 (the
// answer line and the write's provenance) are the other half of the flow.

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s4App is a window on a list holding one running 104 slave.
func s4App(t *testing.T) (*instance.Manager, []*sdk.Master, string) {
	t.Helper()
	port := freePort(t)
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	inst, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: port, CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return m, nil, got.Endpoint
}

// dialS4 connects one external master to the station, stopped on cleanup.
func dialS4(t *testing.T, addr string) *sdk.Master {
	t.Helper()
	m, err := sdk.NewMaster(t.Context(), addr, sdk.MasterOptions{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		CA:      1,
		Logger:  slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatalf("new master: %v", err)
	}
	if err := m.Start(t.Context()); err != nil {
		t.Fatalf("start master: %v", err)
	}
	t.Cleanup(func() { _ = m.Stop(context.Background()) })
	return m
}

// mastersCell is the row's master count as the frame draws it. It is found by
// its wording rather than by a label: the cell's text is the count, and a label
// would replace it.
func mastersCell(tt *u.Tester) (string, bool) {
	// Both wordings end in 主站 (with or without 已连接 before it), and no other
	// cell on the screen does.
	for _, text := range tt.Texts() {
		if strings.Contains(text, "个主站") {
			return text, true
		}
	}
	return "", false
}

// TestOutstationTracksMasterCount is S4.1: two masters dial in, and the row says
// two are connected.
func TestOutstationTracksMasterCount(t *testing.T) {
	m, _, addr := s4App(t)
	app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	app.screen.Set(screenInstances)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	// Nothing connected yet: the row says zero rather than drawing a blank.
	if !waitMastersCell(t, app, tt, 0) {
		t.Fatalf("the row does not say 0 masters before any master dials in")
	}

	dialS4(t, addr)
	dialS4(t, addr)
	if !waitMastersCell(t, app, tt, 2) {
		t.Fatalf("the row does not say 2 masters with two connected")
	}

	// The wording the step asserts: while masters are on the link the cell says
	// they are connected, not just that they number two.
	text, ok := mastersCell(tt)
	if !ok {
		t.Fatalf("the master count cell carries no value")
	}
	if !strings.Contains(text, "已连接") {
		t.Fatalf("the cell reads %q, want the connected wording", text)
	}
	if !strings.HasPrefix(text, "2") {
		t.Fatalf("the cell reads %q, want it to start with 2", text)
	}
}

// TestMasterDisconnectKeepsOthers is S4.4: with two masters connected, one
// leaving takes the count to one and leaves the other's link working.
func TestMasterDisconnectKeepsOthers(t *testing.T) {
	m, _, addr := s4App(t)
	app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	app.screen.Set(screenInstances)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	stay := dialS4(t, addr)
	leave := dialS4(t, addr)
	if !waitMastersCell(t, app, tt, 2) {
		t.Fatalf("the row does not say 2 masters with two connected")
	}

	if err := leave.Stop(t.Context()); err != nil {
		t.Fatalf("stop one master: %v", err)
	}
	if !waitMastersCell(t, app, tt, 1) {
		t.Fatalf("the row does not say 1 master after one left")
	}

	// The one that stayed still answers: a disconnect must take its own link
	// down and nothing else.
	if err := stay.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("the remaining master's interrogation: %v", err)
	}
}

// waitMastersCell redraws until the row's count reads want.
func waitMastersCell(t *testing.T, app *App, tt *u.Tester, want int) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		text, ok := mastersCell(tt)
		if ok && strings.HasPrefix(text, strconv.Itoa(want)) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// s4SlaveApp is a window on a list holding one running 104 slave, with the
// station's workspace open: the pane S4.2 and S4.3 are drawn in.
func s4SlaveApp(t *testing.T) (*App, *u.Tester, string) {
	t.Helper()
	port := freePort(t)
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	inst, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: port, CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	app.mu.Lock()
	app.openInstance(inst.ID)
	app.panel.Set(panelObjects)
	app.mu.Unlock()
	tt.Frame()

	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return app, tt, got.Endpoint
}

// TestOutstationAnswersPerTypeBlock is S4.2: a master interrogates, and the
// station's workspace says what it answered and who asked.
func TestOutstationAnswersPerTypeBlock(t *testing.T) {
	app, tt, addr := s4SlaveApp(t)

	// Before any answer the line says so rather than drawing a zero.
	if !tt.HasText(i18n.T(i18n.Default, i18n.OutstationNoAnswer)) {
		t.Fatalf("the station workspace does not say it has not answered:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}

	master := dialS4(t, addr)
	if err := master.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("interrogation: %v", err)
	}

	// The line carries the count the station answered with, which is the number
	// of points in its table — not a literal from the contract.
	want := i18n.Tf(i18n.Default, i18n.OutstationAnswered, "A", 3)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the workspace does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestMasterWritePinsPoint is S4.3: a command from an external master makes the
// point's source say who wrote it.
func TestMasterWritePinsPoint(t *testing.T) {
	app, tt, addr := s4SlaveApp(t)

	master := dialS4(t, addr)
	// The interrogation puts the table on screen, and gives the frame the points
	// the command will change.
	if err := master.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("interrogation: %v", err)
	}
	rows := waitPoints(t, app, tt, 3)
	_ = rows

	if err := master.Execute(t.Context(), &iec.SingleCommand{IOA: 1001, On: true}); err != nil {
		t.Fatalf("command: %v", err)
	}

	want := i18n.Tf(i18n.Default, i18n.SourceMasterWrite, "A")
	if !waitText(t, app, tt, want) {
		t.Fatalf("the source column does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// waitPoints redraws until the points table holds n rows.
func waitPoints(t *testing.T, app *App, tt *u.Tester, n int) int {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		// A station's table is the simulator's, not a session's: the pane draws
		// whatever pointRows returns, so the wait reads the same source it does.
		app.mu.Lock()
		got := len(app.pointRows(app.link()))
		app.mu.Unlock()
		if got >= n {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("the table holds %d point(s), want %d", got, n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// waitText redraws until the frame carries want anywhere.
//
// Whole-frame, so it answers "did this line reach the screen at all". A test
// about one row must not use it: the same word in another row satisfies it, and
// that is a false pass this suite has already paid for once (S11's force).
func waitText(t *testing.T, app *App, tt *u.Tester, want string) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		tt.Frame()
		if tt.HasText(want) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
}
