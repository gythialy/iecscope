package ui

// S10 of docs/design/contract.json: a 101 serial session against a field device.
//
// The wizard half is what an operator sees while setting the line up; the session
// half is what happens when they press save. The far end here is a pseudo-terminal
// with a real FT1.2 secondary on it, which is the whole link except the cable —
// the one part only a person with the device can prove.

import (
	"context"
	"os"
	"strings"
	"testing"

	creackpty "github.com/creack/pty"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/ft12"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s10Wizard opens the wizard on its second step with 101 and master chosen.
func s10Wizard(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	openDraft(t, tt)
	// Step 1: 101, master.
	app.mu.Lock()
	app.wi.proto = instance.Proto101
	app.wi.role = instance.Master
	app.mu.Unlock()
	nextStep(t, tt)
	return app, tt
}

// TestWizardShowsSerialFields is S10.1: a 101 draft renames step 2 and shows the
// line's fields.
func TestWizardShowsSerialFields(t *testing.T) {
	app, tt := s10Wizard(t)

	// The step's own name changes with the carrier: 串口参数, not 载体与参数.
	app.mu.Lock()
	keys := app.stepKeys()
	app.mu.Unlock()
	if keys[1] != i18n.WizardStepSerial {
		t.Fatalf("step 2 is named %q for a 101 draft, want the serial name", keys[1])
	}
	want := i18n.Tf(i18n.Default, observableKey(ObsWizardSubtitle), 2, 3,
		i18n.T(i18n.Default, i18n.WizardStepSerial))
	if !waitText(t, app, tt, want) {
		t.Fatalf("the subtitle does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// And the line's own fields are on the step.
	for _, key := range []i18n.Key{i18n.FieldDevice, i18n.FieldBaud, i18n.FieldLinkAddr} {
		label := i18n.T(i18n.Default, key)
		if !tt.HasText(label) {
			t.Fatalf("the serial step does not show %q:\n%s", label, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestSerialDeviceSelected is S10.2: a typed device says whether it is free, and
// a held one names its holder.
func TestSerialDeviceSelected(t *testing.T) {
	app, tt := s10Wizard(t)

	// A real pty stands in for the adapter, so the line can actually come up and
	// the conflict below is a real one.
	port := openPTYForUI(t)

	// A device nothing holds: the hint says so, in the step's own words.
	if err := setField(tt, i18n.T(i18n.Default, i18n.FieldDevice), port.name); err != nil {
		t.Fatalf("type the device: %v", err)
	}
	tt.Frame()
	want := i18n.T(i18n.Default, i18n.FieldSerialHint)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the hint does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// A running line takes the device. The hint reads DeviceFree, so that is what
	// is asserted — a hint that said free while another line held the port would
	// be the one lie that costs an operator a support call.
	line, err := app.instances.Create(instance.Spec{
		Name: "LINE-1", Role: instance.Slave, Proto: instance.Proto101,
		Device: port.name, Baud: 9600, DataBits: 8, Stop: 1, CA: 1,
	})
	if err != nil {
		t.Fatalf("create the line: %v", err)
	}
	// Idle, it holds nothing: the device is free until something opens it.
	if _, free := app.instances.DeviceFree(port.name, ""); !free {
		t.Fatalf("an idle line reports the device as held")
	}
	if err := app.instances.Start(t.Context(), line.ID); err != nil {
		t.Fatalf("start the line on %s: %v", port.name, err)
	}
	holder, free := app.instances.DeviceFree(port.name, "")
	if free {
		t.Fatalf("a running line does not hold %q", port.name)
	}
	if holder != "LINE-1" {
		t.Fatalf("the device is held by %q, want LINE-1", holder)
	}
}

// TestSerialSummary is S10.3: step 3 summarizes the line, not a dataset.
func TestSerialSummary(t *testing.T) {
	app, tt := s10Wizard(t)

	// A 101 draft cannot leave step 2 without a device: the step's own refusal.
	// 9600 / 8 / E / 1, unbalanced, link address 1.
	edit(app, func() {
		app.wi.device = "/dev/tty.usbserial-1420"
		app.wi.baud = "9600"
		app.wi.dataBits = 3 // index of "8"
		app.wi.parity = 1   // even
		app.wi.stop = 0     // "1"
		app.wi.mode = modeSegUnbalanced
		app.wi.linkAddr = "1"
	})
	nextStep(t, tt)

	app.mu.Lock()
	want := app.serialSummary(i18n.Default)
	app.mu.Unlock()
	if !strings.Contains(want, "9600 8E1") {
		t.Fatalf("the summary reads %q, want the framing 9600 8E1", want)
	}
	if !strings.Contains(want, "1") || !strings.Contains(want, "链路地址") {
		t.Fatalf("the summary reads %q, want the link address", want)
	}
	if !waitText(t, app, tt, want) {
		t.Fatalf("the summary line does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSerialSessionReady is S10.4: a 101 line opens its port and comes up, and
// the chip says so.
//
// The far end is a pty with an FT1.2 secondary on it — the same arrangement the
// session package tests use, rebuilt here because a _test file is not importable.
// What it cannot prove is the cable and the adapter; that is the hand check.
func TestSerialSessionReady(t *testing.T) {
	port := openPTYForUI(t)
	ctx := t.Context()
	startSecondaryForUI(t, ctx, port)

	sess := ptySession(t, ctx, port.name)

	// The window's own chip reads the session's state, so the state is the
	// assertion: a chip that said ready while the link was down would be a lie
	// the operator cannot check.
	if state, reason := sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
	if label := stateLabel(i18n.Default, session.Ready); !strings.Contains(label, "就绪") &&
		!strings.Contains(label, "Ready") {
		t.Fatalf("the ready label reads %q", label)
	}

	// And the chip itself, drawn: the window's fallback session is this
	// link, so the status bar's chip carries ConnectionBar.State and reads
	// the ready word — the surface the step names, not just the state enum.
	app := panelApp()
	app.Sess = sess
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	info, ok := accessByDescription(t, tt, ObsConnectionBarState)
	if !ok {
		t.Fatalf("no chip announced %s:\n%s", ObsConnectionBarState, strings.Join(tt.Texts(), "\n"))
	}
	if want := stateLabel(i18n.Default, session.Ready); info.Name != want {
		t.Fatalf("%s reads %q, want the ready word %q", ObsConnectionBarState, info.Name, want)
	}
}

// TestSerialInterrogation is S10.5: the interrogation goes out over the line and
// the station answers.
func TestSerialInterrogation(t *testing.T) {
	// The waiting words are the observable the step names.
	want := i18n.T(i18n.Default, i18n.InterrogateWaiting)
	if !strings.Contains(want, "ACT_CON") {
		t.Fatalf("the waiting line reads %q, want it to name ACT_CON", want)
	}

	port := openPTYForUI(t)
	ctx := t.Context()
	startSecondaryForUI(t, ctx, port)

	sess := ptySession(t, ctx, port.name)
	if _, err := sess.Interrogate(ctx); err != nil {
		t.Fatalf("interrogate: %v", err)
	}
	if sess.Objects().Len() == 0 {
		t.Fatalf("the interrogation over the serial line answered nothing")
	}
}

// ptyPort is one pseudo-terminal: the master end and the path a session opens.
type ptyPort struct {
	master *os.File
	name   string
}

// openPTYForUI opens a raw pty pair and cleans it up with the test.
func openPTYForUI(t *testing.T) *ptyPort {
	t.Helper()
	master, slave, err := creackpty.Open()
	if err != nil {
		t.Skipf("no pty on this host: %v", err)
	}
	for _, f := range []*os.File{master, slave} {
		if err := makeRaw(f); err != nil {
			_ = master.Close()
			_ = slave.Close()
			t.Skipf("put the pty in raw mode: %v", err)
		}
	}
	p := &ptyPort{master: master, name: slave.Name()}
	t.Cleanup(func() {
		_ = master.Close()
		_ = slave.Close()
	})
	return p
}

// startSecondaryForUI puts a 101 station on the far end of the pty.
func startSecondaryForUI(t *testing.T, ctx context.Context, p *ptyPort) {
	t.Helper()
	prof := profile.IEC101
	opts := ft12.OptionsFromProfile(prof)
	opts.Profile, opts.Fields = prof, prof.Fields()
	bus := ft12.NewBus(p.master, opts)

	sec, err := ft12.NewSecondary(bus, 1)
	if err != nil {
		t.Fatalf("secondary: %v", err)
	}
	st, err := station.NewOutstation(sec, station.OutstationOptions{
		CA: 1, Fields: prof.Fields(), Profile: prof, LinkAddr: 1,
	})
	if err != nil {
		t.Fatalf("outstation: %v", err)
	}
	_ = st.Store().Add(station.Point{
		IOA: 1001, Kind: station.KindSingle,
		Value: &iec.SinglePoint{IOA: 1001, Val: true}, Group: 1,
	})
	go func() { _ = st.Run(ctx) }()
	t.Cleanup(func() { _ = st.Close() })
}

// ptySession opens a session on the pty the way an instance would.
func ptySession(t *testing.T, ctx context.Context, device string) *session.Session {
	t.Helper()
	sess := session.New(ledger.New(64))
	params := session.DefaultParams()
	params.Profile = profile.IEC101
	params.CA = 1
	params.Carrier = session.Carrier{
		Kind:  session.CarrierSerial,
		Proto: trace.Proto101,
		Serial: session.SerialSettings{
			Device: device, Baud: 9600, DataBits: 8, StopBits: 1,
		},
		LinkAddr: 1,
	}
	if err := sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect over %s: %v", device, err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })
	return sess
}
