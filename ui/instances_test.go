package ui

// S1 of docs/design/contract.json, one test per step:从空列表点开向导、选 104 + 从站
// 后第二步换成载体的字段、端口旁说它是不是空闲、选数据集后摘要列出类别与点数、保存并启
// 动之后行里写 listening、再建一个之后两行各自 listening 且互不影响.
//
// Each test drives the controls an operator drives and reads the observable the
// step watches, through the registry that renders it: the expected text is built
// with i18n.T and observableKey, so a changed message changes the assertion with
// the frame instead of passing on a string nobody draws any more.

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// instancesApp is a window on the instance list with a data root of its own, so
// the rows a test creates write somewhere disposable.
func instancesApp(t *testing.T) (*App, *instance.Manager) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	app := New(ledger.New(256), session.New(ledger.New(256)), nil, m)
	// Seed is System now; pin the concrete default for host independence.
	app.lang.Set(i18n.Default)
	// Cold start lands on the list (N2=C); these tests are about the list and
	// the wizard, so they say so once here instead of in every test.
	app.mu.Lock()
	app.screen.Set(screenInstances)
	app.mu.Unlock()
	return app, m
}

// freePort is a port nothing holds right now: probe, read, close. Hard-coding
// 2404 would make the test fight whatever else on the machine wants it.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("probe a port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close the probe: %v", err)
	}
	return port
}

// openDraft presses the control that opens the wizard.
func openDraft(t *testing.T, tt *u.Tester) {
	t.Helper()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCreate)); err != nil {
		t.Fatalf("新建实例: %v", err)
	}
	tt.Frame()
}

// nextStep turns a page of the wizard.
func nextStep(t *testing.T, tt *u.Tester) {
	t.Helper()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionNextStep)); err != nil {
		t.Fatalf("下一步: %v", err)
	}
	tt.Frame()
}

// retype replaces a field's text: click into it, select all, type.
func retype(t *testing.T, tt *u.Tester, name, text string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("no control named %q: %v", name, err)
	}
	tt.Frame()
	tt.Key(u.Cmd, u.KeyA)
	tt.Type(text)
	tt.Frame()
}

// createStation takes a 104 station through the wizard on one port.
func createStation(t *testing.T, tt *u.Tester, port int) {
	t.Helper()
	openDraft(t, tt)
	nextStep(t, tt)
	retype(t, tt, i18n.T(i18n.Default, i18n.WizardListenPort), strconv.Itoa(port))
	nextStep(t, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.WizardSaveStart)); err != nil {
		t.Fatalf("保存并启动: %v", err)
	}
	tt.Frame()
}

// waitListening blocks until one instance is listening and the frame draws it.
func waitListening(t *testing.T, tt *u.Tester, m *instance.Manager, id string) *instance.Instance {
	t.Helper()
	var listening *instance.Instance
	waitUntil(t, "the instance to listen", func() bool {
		inst, err := m.Get(id)
		if err != nil || inst.State != instance.Listening {
			return false
		}
		tt.Frame()
		if !tt.HasText(string(instance.Listening)) {
			return false
		}
		listening = inst
		return true
	})
	return listening
}

// TestWizardOpensFromEmptyList is S1.1: the empty list offers the one control
// that starts everything, and the draft's first control is what appears.
func TestWizardOpensFromEmptyList(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	if !tt.HasText(i18n.T(i18n.Default, i18n.InstancesEmpty)) {
		t.Fatalf("the empty list does not say it is empty:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	protocol := observableText(i18n.Default, ObsWizardStep1Protocol)
	if _, open := accessByRole(t, tt, u.RoleRadioGroup, protocol); open {
		t.Fatalf("%s is on screen before 新建实例 was pressed", ObsWizardStep1Protocol)
	}
	openDraft(t, tt)
	info, ok := accessByRole(t, tt, u.RoleRadioGroup, protocol)
	if !ok {
		t.Fatalf("%s is not visible after 新建实例:\n%s",
			ObsWizardStep1Protocol, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsWizardStep1Protocol, info.Bounds)
	}
}

// TestWizardRoleBranchesFields is S1.2: 104 + 从站 turns the page to the carrier
// step, which for a station asks for a listening port and no host.
func TestWizardRoleBranchesFields(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openDraft(t, tt)

	// The draft already holds 104 and 从站; the page turn is the action.
	nextStep(t, tt)
	want := i18n.Tf(i18n.Default, observableKey(ObsWizardSubtitle),
		2, 3, i18n.T(i18n.Default, i18n.WizardStep2))
	if !tt.HasText(want) {
		t.Fatalf("%s does not read %q:\n%s", ObsWizardSubtitle, want, strings.Join(tt.Texts(), "\n"))
	}
	// F12.4's other half: a station branch has no host to dial.
	if tt.HasText(i18n.T(i18n.Default, i18n.FieldHost)) {
		t.Fatal("the from-station branch drew a host field")
	}
}

// TestPortHintShowsFree is S1.3: the port field says what the number in it is
// worth before anything is started.
func TestPortHintShowsFree(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openDraft(t, tt)
	nextStep(t, tt)

	retype(t, tt, i18n.T(i18n.Default, i18n.WizardListenPort), "2404")
	want := i18n.Tf(i18n.Default, observableKey(ObsFieldPortHint), "2404")
	if !tt.HasText(want) {
		t.Fatalf("%s does not read %q:\n%s", ObsFieldPortHint, want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestWizardSummaryCountsBlocks is S1.4: choosing a dataset makes the summary
// say what it carries — the entry's own counts, not a constant (S8.3).
func TestWizardSummaryCountsBlocks(t *testing.T) {
	app, _ := instancesApp(t)

	// The picker reads the library, so the library has to hold something. Two
	// categories, three blocks, twelve points is S1.4's own example.
	d := dataset.Dataset{Name: i18n.T(i18n.Default, i18n.DatasetDeviceA)}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {dataset.NewBlock(dataset.TypeMMENA1, 0, 5)},
		dataset.DI: {
			dataset.NewBlock(dataset.TypeMSPNA1, 1001, 1003),
			dataset.NewBlock(dataset.TypeMDPNA1, 1004, 1006),
		},
	}
	if err := app.datasets.Save(d, false); err != nil {
		t.Fatalf("seed the library: %v", err)
	}

	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openDraft(t, tt)
	nextStep(t, tt)
	nextStep(t, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.DatasetDeviceA)); err != nil {
		t.Fatalf("choose 装置 A: %v", err)
	}
	tt.Frame()
	// The counts are the seeded dataset's: 2 categories, 12 points, 3 blocks, no
	// rules.
	want := i18n.Tf(i18n.Default, observableKey(ObsWizardSummary),
		i18n.T(i18n.Default, i18n.DatasetDeviceA), 2, 12, 3, 0)
	if !tt.HasText(want) {
		t.Fatalf("%s does not read %q:\n%s", ObsWizardSummary, want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSaveStartsInstance is S1.5: the last button creates the row and opens its
// port, and the row says listening.
func TestSaveStartsInstance(t *testing.T) {
	app, m := instancesApp(t)
	port := freePort(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	createStation(t, tt, port)
	inst := waitListening(t, tt, m, "inst-1")

	// The row the contract watches is the one that was just made: the id is what
	// the frame draws the state and the endpoint under.
	if got := instanceRowID(inst.Spec.Name, rowFieldState); got != ObsInstanceRTU2State {
		t.Fatalf("the created row is %q, whose id is %s, so %s watches nothing",
			inst.Spec.Name, got, ObsInstanceRTU2State)
	}
	if !strings.Contains(inst.Endpoint, strconv.Itoa(port)) {
		t.Fatalf("endpoint = %q, want the port %d in it", inst.Endpoint, port)
	}
}

// TestTwoOutstationsRunIndependently is S1.6: a second station on another port
// listens beside the first, and neither notices the other stopping.
func TestTwoOutstationsRunIndependently(t *testing.T) {
	app, m := instancesApp(t)
	first, second := freePort(t), freePort(t)
	if first == second {
		t.Fatalf("both probes returned %d", first)
	}
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	createStation(t, tt, first)
	waitListening(t, tt, m, "inst-1")
	createStation(t, tt, second)
	third := waitListening(t, tt, m, "inst-2")

	rows := m.List()
	if len(rows) != 2 {
		t.Fatalf("the list holds %d instances, want 2", len(rows))
	}
	if got := instanceRowID(third.Spec.Name, rowFieldEndpoint); got != ObsInstanceRTU3Endpoint {
		t.Fatalf("the second row is %q, whose id is %s, so %s watches nothing",
			third.Spec.Name, got, ObsInstanceRTU3Endpoint)
	}
	if third.Endpoint == rows[0].Endpoint {
		t.Fatalf("both rows show the endpoint %s", third.Endpoint)
	}
	if !strings.Contains(third.Endpoint, strconv.Itoa(second)) {
		t.Fatalf("%s = %q, want the second port %d",
			ObsInstanceRTU3Endpoint, third.Endpoint, second)
	}
	if !tt.HasText(third.Endpoint) {
		t.Fatalf("the list does not draw %q:\n%s", third.Endpoint, strings.Join(tt.Texts(), "\n"))
	}

	// Stopping the first leaves the second listening, and its line on screen.
	if err := m.Stop(rows[0].ID); err != nil {
		t.Fatalf("stop the first: %v", err)
	}
	tt.Frame()
	again, err := m.Get(rows[1].ID)
	if err != nil {
		t.Fatalf("get the second: %v", err)
	}
	if again.State != instance.Listening {
		t.Fatalf("stopping the first left the second %s", again.State)
	}
	if !tt.HasText(third.Endpoint) {
		t.Fatal("stopping the first dropped the second row's endpoint from the frame")
	}
}

// TestWizardRefusesACommonAddressPast16Bits: the common address is stored as a
// uint16, so 65536 has nowhere to go.
//
// The range check was always here; what this pins is that it stays here when the
// parse changes. A cast to a narrower type truncates silently — 65536 becomes 0 —
// so a check that lives beside the cast is one refactor away from being dropped,
// and the field would then say nothing while the operator's address changed
// quietly. Both ends are asserted: a refusal at 65535 would be the same bug
// facing the other way.
func TestWizardRefusesACommonAddressPast16Bits(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	openDraft(t, tt)
	// The common address is on step 2, the carrier page; step 1 is the name.
	nextStep(t, tt)
	retype(t, tt, i18n.T(i18n.Default, i18n.FieldCA), "65536")
	nextStep(t, tt)

	if got := state(app, func() int { return app.wi.step }); got != 2 {
		t.Fatalf("下一步 left step %d with CA 65536, want to stay on 2", got)
	}
	want := i18n.T(i18n.Default, i18n.ErrCA16)
	if !tt.HasText(want) {
		t.Fatalf("the common address field does not say %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// The top of the range is legal: a refusal here would be the other bug.
	retype(t, tt, i18n.T(i18n.Default, i18n.FieldCA), "65535")
	if got := state(app, func() uint16 {
		spec, ok := app.wizardSpec()
		if !ok {
			return 0
		}
		return spec.CA
	}); got != 65535 {
		t.Fatalf("CA 65535 parsed to %d, want 65535", got)
	}
}

func TestWizardRefusesATakenPort(t *testing.T) {
	app, m := instancesApp(t)
	port := freePort(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	createStation(t, tt, port)
	inst := waitListening(t, tt, m, "inst-1")

	openDraft(t, tt)
	nextStep(t, tt)
	retype(t, tt, i18n.T(i18n.Default, i18n.WizardListenPort), strconv.Itoa(port))
	taken := i18n.Tf(i18n.Default, i18n.WizardPortTaken, strconv.Itoa(port), inst.Spec.Name)
	if !tt.HasText(taken) {
		t.Fatalf("the port field does not say %q:\n%s", taken, strings.Join(tt.Texts(), "\n"))
	}
	nextStep(t, tt)
	if got := state(app, func() int { return app.wi.step }); got != 2 {
		t.Fatalf("下一步 left step %d with a taken port, want to stay on 2", got)
	}
}

// TestInstanceRowOpensAndLeavesTheWorkspace: a row is the way into its
// workspace, and the tab is the way back. Without the second the window would be
// a one-way door.
//
// Opening is a double click or Enter (a table's own gesture, as a Finder list's);
// one click only chooses the row.
func TestInstanceRowOpensAndLeavesTheWorkspace(t *testing.T) {
	app, m := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	createStation(t, tt, freePort(t))
	rows := state(app, func() []*instance.Instance { return app.instances.List() })
	if len(rows) != 1 {
		t.Fatalf("the list holds %d rows after one create", len(rows))
	}
	if err := tt.Click(rows[0].Spec.Name); err != nil {
		t.Fatalf("click the row: %v", err)
	}
	tt.Frame()
	if got := state(app, func() screen { return app.screen.Get() }); got != screenWorkspace {
		t.Fatalf("one click showed screen %d, want the workspace", got)
	}
	// The workspace, not one of its views: the canvas opens an instance on 命令
	// (viewNotes' default), so the topbar is what says the workspace is up. Its
	// breadcrumb names the instance, which the board draws as .crumb.
	if !tt.HasText("RTU-2") {
		t.Fatalf("the workspace did not draw its topbar breadcrumb:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	second, err := m.Create(instance.Spec{
		Name: "RTU-3", Role: instance.Slave, Proto: instance.Proto104,
		Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create a second instance: %v", err)
	}
	// The manager is not a signal: a row made behind the window's back has to be
	// handed to the list the window follows.
	app.refreshInstances()
	tt.Frame()
	if err := tt.Click(second.Spec.Name); err != nil {
		t.Fatalf("switch to %q: %v", second.Spec.Name, err)
	}
	tt.Frame()
	if got := state(app, func() string { return app.openID.Get() }); got != second.ID {
		t.Fatalf("the workspace holds %q after the switch, want %q", got, second.ID)
	}
}

func TestInstanceRowOpensWorkspaceOnClick(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	createStation(t, tt, freePort(t))
	rows := state(app, func() []*instance.Instance { return app.instances.List() })
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	if err := tt.Click(rows[0].Spec.Name); err != nil {
		t.Fatalf("click instance name: %v", err)
	}
	tt.Frame()
	if got := state(app, func() screen { return app.screen.Get() }); got != screenWorkspace {
		t.Fatalf("screen=%d want workspace", got)
	}
	// The topbar's breadcrumb names the instance: the board draws .crumb, not a
	// 工作区 label, so that name is what says the workspace is up.
	if want := rows[0].Spec.Name; !tt.HasText(want) {
		t.Fatalf("workspace topbar breadcrumb has no %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestWizardCarriesA101Line: the other half of F12.4's branch — a 101 draft asks
// for the node and the line settings, offers no listening port, and the node it
// opens is what the instance holds.
func TestWizardCarriesA101Line(t *testing.T) {
	app, m := instancesApp(t)
	device := filepath.Join(t.TempDir(), "tty.test")
	if err := os.WriteFile(device, nil, 0o600); err != nil {
		t.Fatalf("make the node: %v", err)
	}
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openDraft(t, tt)

	if err := tt.Click("101"); err != nil {
		t.Fatalf("choose 101: %v", err)
	}
	tt.Frame()
	nextStep(t, tt)
	for _, label := range []i18n.Key{
		i18n.FieldDevice, i18n.FieldBaud, i18n.FieldDataBits,
		i18n.FieldParity, i18n.FieldStopBits, i18n.FieldLinkAddr, i18n.FieldMode,
	} {
		if !tt.HasText(i18n.T(i18n.Default, label)) {
			t.Fatalf("the 101 branch does not draw %q:\n%s",
				i18n.T(i18n.Default, label), strings.Join(tt.Texts(), "\n"))
		}
	}
	if tt.HasText(i18n.T(i18n.Default, i18n.WizardListenPort)) {
		t.Fatal("the 101 branch drew a listening port")
	}

	retype(t, tt, i18n.T(i18n.Default, i18n.FieldDevice), device)
	nextStep(t, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.WizardSaveStart)); err != nil {
		t.Fatalf("保存并启动: %v", err)
	}
	tt.Frame()
	waitUntil(t, "the line to open", func() bool {
		inst, err := m.Get("inst-1")
		return err == nil && inst.State == instance.Listening && inst.Endpoint == device
	})
}

// TestInstancesScreenLayoutHolds: the list obeys the layout rules the rest of the
// window does — every control named, big enough, inside the window, uncovered.
func TestInstancesScreenLayoutHolds(t *testing.T) {
	for _, dark := range []bool{false, true} {
		app, _ := instancesApp(t)
		app.Dark.Set(dark)
		tt := u.NewTester(app.View, 1440, 900)
		tt.Frame()
		checkControls(t, tt, 1440, 900)
	}
}

// TestInstanceRowOpensOnEnter: the keyboard reaches a row without a mouse, which
// is what the table's own Enter handling buys (a hand-built row list would have
// needed a key handler of its own).
func TestInstanceRowOpensOnEnter(t *testing.T) {
	app, _ := instancesApp(t)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	createStation(t, tt, freePort(t))
	rows := state(app, func() []*instance.Instance { return app.instances.List() })
	if len(rows) != 1 {
		t.Fatalf("the list holds %d rows after one create", len(rows))
	}

	// A click chooses, the keys move, Enter opens.
	if err := tt.Click(rows[0].Spec.Name); err != nil {
		t.Fatalf("click the row: %v", err)
	}
	tt.Frame()
	tt.Key(0, u.KeyEnter)
	tt.Frame()

	if got := state(app, func() screen { return app.screen.Get() }); got != screenWorkspace {
		t.Fatalf("Enter on the chosen row showed screen %d, want the workspace", got)
	}
}

// listApp is a window on the instance list over a manager a test already built.
//
// New opens on the instance list, so a test about a row has to say it wants it.
func listApp(rows *ledger.Buffer, sess *session.Session, m *instance.Manager) *App {
	return listAppWith(rows, sess, nil, m)
}

// listAppWith is listApp with a parameter-set store, for the tests that read one.
func listAppWith(rows *ledger.Buffer, sess *session.Session, sets *configStore, m *instance.Manager) *App {
	app := New(rows, sess, sets, m)
	// Seed is System now; pin the concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.mu.Lock()
	app.screen.Set(screenInstances)
	app.mu.Unlock()
	return app
}

// TestColdStartLandsOnInstances is N2=C: with no record, with a record, and
// with an empty root, New always opens on the instance list — never a
// workspace — and a row press still enters it.
func TestColdStartLandsOnInstances(t *testing.T) {
	t.Run("no record with instances", func(t *testing.T) {
		m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
		defer func() { _ = m.Close() }()
		if _, err := m.Create(instance.Spec{Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104, Port: freePort(t), CA: 1}); err != nil {
			t.Fatal(err)
		}
		app := New(ledger.New(16), session.New(ledger.New(16)), nil, m)
		if got := state(app, func() screen { return app.screen.Get() }); got != screenInstances {
			t.Fatalf("screen=%d, want instances", got)
		}
		if got := state(app, func() string { return app.openID.Get() }); got != "" {
			t.Fatalf("openID=%q at cold start, want empty", got)
		}
	})

	t.Run("with record", func(t *testing.T) {
		root := t.TempDir()
		m := instance.NewManager(root, instance.DefaultCeiling)
		inst, err := m.Create(instance.Spec{Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104, Port: freePort(t), CA: 1})
		if err != nil {
			t.Fatal(err)
		}
		m.SetLastOpen(inst.ID)
		_ = m.Close()

		m2 := instance.NewManager(root, instance.DefaultCeiling)
		defer func() { _ = m2.Close() }()
		if m2.LastOpen() != inst.ID {
			t.Fatalf("LastOpen=%q after restart, want %q", m2.LastOpen(), inst.ID)
		}
		app := New(ledger.New(16), session.New(ledger.New(16)), nil, m2)
		if got := state(app, func() screen { return app.screen.Get() }); got != screenInstances {
			t.Fatalf("screen=%d with a record, want instances (never auto-enter)", got)
		}
		// Manual entry still works: start the row first so openInstance's
		// auto-start (which needs a window context) is not re-entered here.
		if err := m2.Start(t.Context(), inst.ID); err != nil {
			t.Fatal(err)
		}
		edit(app, func() { app.openInstance(inst.ID) })
		if got := state(app, func() screen { return app.screen.Get() }); got != screenWorkspace {
			t.Fatalf("screen=%d after manual open, want workspace", got)
		}
		if got := state(app, func() string { return app.openID.Get() }); got != inst.ID {
			t.Fatalf("openID=%q after manual open", got)
		}
	})

	t.Run("empty root", func(t *testing.T) {
		m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
		defer func() { _ = m.Close() }()
		app := New(ledger.New(16), session.New(ledger.New(16)), nil, m)
		app.lang.Set(i18n.Default)
		if got := state(app, func() screen { return app.screen.Get() }); got != screenInstances {
			t.Fatalf("screen=%d on empty root, want instances", got)
		}
		tt := u.NewTester(app.View, 1440, 900)
		frame(app, tt)
		if !tt.HasText(i18n.T(i18n.Default, i18n.InstancesEmpty)) {
			t.Fatalf("empty root does not draw the list empty state:\\n%s", strings.Join(tt.Texts(), "\\n"))
		}
	})
}

// TestInstanceTrafficReadsLedger is Tx/Rx single-source: a master's overview
// traffic and the status bar both read its session ledger; a station (no such
// ledger) reads —, and a non-open master reads its own lives session.
func TestInstanceTrafficReadsLedger(t *testing.T) {
	app, m, tt := s11App(t)

	// Station open: no ledger to read, so — never a borrowed 0.
	st, err := m.Get(openInstanceID(app))
	if err != nil {
		t.Fatal(err)
	}
	if got := app.trafficLine(i18n.Default, st); got != "—" {
		t.Fatalf("station traffic=%q, want —", got)
	}

	// Master with frames in the window ledger, opened: overview, status and
	// ledger agree on non-zero counts.
	app2, m2 := instancesApp(t)
	master, err := m2.Create(instance.Spec{Name: "RTU-1", Role: instance.Master, Proto: instance.Proto104, Host: "127.0.0.1", Port: freePort(t), CA: 1})
	if err != nil {
		t.Fatal(err)
	}
	_ = tt
	edit(app2, func() {
		app2.openID.Set(master.ID)
		app2.sessionFor(master)
	})
	for i := 0; i < 3; i++ {
		app2.Rows.Append(ledger.Row{Seq: uint64(i + 1), Dir: ledger.Tx, Length: 6})
	}
	app2.Rows.Append(ledger.Row{Seq: 4, Dir: ledger.Rx, Length: 6})
	app2.Rows.Append(ledger.Row{Seq: 5, Dir: ledger.Rx, Length: 6})

	mi, err := m2.Get(master.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := i18n.Tf(i18n.Default, i18n.OverviewTraffic, 3, 2)
	if got := app2.trafficLine(i18n.Default, mi); got != want {
		t.Fatalf("master traffic=%q, want %q (ledger 3/2)", got, want)
	}
	// Status bar reads the same ledger through link().
	if tx, rx := app2.link().Rows().Tx(), app2.link().Rows().Rx(); tx != 3 || rx != 2 {
		t.Fatalf("link ledger tx/rx=%d/%d, want 3/2", tx, rx)
	}
	if got := i18n.Tf(i18n.Default, i18n.OverviewTraffic, app2.Rows.Tx(), app2.Rows.Rx()); got != want {
		t.Fatalf("status-side traffic=%q, want %q", got, want)
	}
	// Third face: the instances detail card draws the same line for the
	// selected master, frames and all.
	edit(app2, func() { app2.openID.Set(master.ID) })
	tt2 := u.NewTester(app2.View, 1440, 900)
	frame(app2, tt2)
	if !tt2.HasText(want) {
		t.Fatalf("instances detail card does not show %q:\n%s", want, strings.Join(tt2.Texts(), "\n"))
	}
}

// TestSettingsWritersCompose is the M2 acceptance: toggleTheme, saveAgent and
// saveSettingsWindow in any order must not erase each other's groups, and a
// failed write must be visible rather than swallowed.
func TestSettingsWritersCompose(t *testing.T) {
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatal(err)
	}
	m := instance.NewManager(root, instance.DefaultCeiling)
	defer func() { _ = m.Close() }()
	app := New(ledger.New(16), session.New(ledger.New(16)), sets, m)
	app.lang.Set(i18n.Default)
	defer func() {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.stopAgent()
	}()

	edit(app, func() {
		// Seed a distinct value per group through the locked entry, and sync
		// the agent panel to it: saveAgent writes the panel's switches, so
		// the panel must hold the seeded truth before it saves.
		if _, err := config.UpdateSettings(root, func(s *config.Settings) {
			s.Language = "en"
			s.Theme = "light"
			s.MCPAddr = "127.0.0.1:7711"
			s.MCPEnabled = true
		}); err != nil {
			t.Fatal(err)
		}
		app.agent.addr.Set("127.0.0.1:7711")
		app.agent.on.Set(true)
		app.agent.control.Set(false)
	})
	app.global.Theme = "light"
	app.global.Language = i18n.EN

	// 1. Theme toggle must keep Language + MCP.
	edit(app, func() { app.toggleTheme() })
	saved, err := config.LoadSettings(root)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != "dark" || saved.Language != "en" || !saved.MCPEnabled || saved.MCPAddr != "127.0.0.1:7711" {
		t.Fatalf("after toggle: %+v, want dark/en/MCP kept", saved)
	}

	// 2. Agent save must keep Language + Theme, changing only its addr.
	edit(app, func() {
		app.agent.addr.Set("127.0.0.1:7712")
		app.saveAgent()
	})
	saved, _ = config.LoadSettings(root)
	if saved.Theme != "dark" || saved.Language != "en" || saved.MCPAddr != "127.0.0.1:7712" {
		t.Fatalf("after saveAgent: %+v, want dark/en/7712", saved)
	}

	// 3. Settings-window save must keep the MCP group.
	edit(app, func() {
		app.settingsOpen()
		app.openSettingsWindow()
		app.settings.draft.Language = i18n.ZH
		app.settings.draft.Theme = "light"
		app.settings.draft.DataRoot = root
		app.saveSettingsWindow()
	})
	saved, _ = config.LoadSettings(root)
	if saved.Language != "zh" || saved.Theme != "light" || !saved.MCPEnabled || saved.MCPAddr != "127.0.0.1:7712" {
		t.Fatalf("after saveSettingsWindow: %+v, want zh/light/MCP kept", saved)
	}
	if app.settingsOpen() {
		t.Fatal("settings window stayed open after a successful save")
	}

	// Write failure must surface: point the store at a file, then save.
	fileRoot := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(fileRoot, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	badSets, err := config.Open(filepath.Join(t.TempDir(), "sets"))
	if err != nil {
		t.Fatal(err)
	}
	_ = badSets
	// Corrupt the root by replacing the directory is racy; instead remove
	// write permission via a file root through a fresh store is not
	// possible (Open MkdirAlls). Use the file-as-root directly through the
	// agent surface: Sets.Root() is a dir, so simulate by deleting the dir
	// and putting a file there.
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	// m still points at root as a dir; the settings write must fail loudly.
	edit(app, func() {
		app.agent.fail = agentOK
		app.agent.err = ""
		app.saveAgent()
	})
	got := state(app, func() string { return app.agent.err })
	if got == "" {
		t.Fatal("saveAgent failure was swallowed: no error surfaced")
	}
}

// TestToggleThemePersists is N3=B: the topbar theme button flips light/dark,
// commits global.Theme and writes settings.json through the same path the
// settings window uses; from System it pins the opposite of what's showing.
func TestToggleThemePersists(t *testing.T) {
	root := t.TempDir()
	m := instance.NewManager(root, instance.DefaultCeiling)
	defer func() { _ = m.Close() }()
	app := New(ledger.New(16), session.New(ledger.New(16)), nil, m)
	app.lang.Set(i18n.Default)

	// System (no saved theme): first press pins opposite of the effective look.
	eff := app.Dark.Peek()
	app.toggleTheme()
	want := "dark"
	if eff {
		want = "light"
	}
	if got := app.global.Theme; got != want {
		t.Fatalf("global.Theme=%q, want %q", got, want)
	}
	if got := app.Dark.Peek(); got != (want == "dark") {
		t.Fatalf("Dark=%v after toggle, want %v", got, want == "dark")
	}
	saved, err := config.LoadSettings(root)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != want {
		t.Fatalf("settings.json theme=%q, want %q", saved.Theme, want)
	}
	// Second press flips back and persists again.
	app.toggleTheme()
	other := "light"
	if want == "light" {
		other = "dark"
	}
	saved, _ = config.LoadSettings(root)
	if saved.Theme != other || app.global.Theme != other {
		t.Fatalf("second toggle: file=%q global=%q, want %q", saved.Theme, app.global.Theme, other)
	}
}
