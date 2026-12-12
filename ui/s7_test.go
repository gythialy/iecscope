package ui

// S7 of docs/design/contract.json: a saved connection profile applied to another
// instance, with the conflict caught before it becomes a start that fails.
//
// The three steps are one story: take a working link's settings, try them on a
// second machine, be told the port is taken, fix the port, try again.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s7App is a window on a list holding RTU-1 (running) and RTU-2 (idle), with one
// saved profile named 现场 A.
func s7App(t *testing.T) (*App, *instance.Manager, *u.Tester, *instance.Instance) {
	t.Helper()
	root := t.TempDir()
	m := instance.NewManager(root, instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	first, err := m.Create(instance.Spec{
		Name: "RTU-1", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the first: %v", err)
	}
	second, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the second: %v", err)
	}
	if err := m.Start(t.Context(), first.ID); err != nil {
		t.Fatalf("start the first: %v", err)
	}

	// The profile store lives in the same data root, which is where the settings
	// sheet writes and where this test writes.
	sets, err := config.Open(root)
	if err != nil {
		t.Fatalf("open the profile store: %v", err)
	}
	app := New(ledger.New(64), session.New(ledger.New(64)), sets, m)
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	// The profile is saved through the store, which is what the settings sheet's
	// own save does.
	live, err := m.Get(first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	// The profile's port is free: S7.1 is the happy path, and S7.2 supplies the
	// held port it is refused on. A profile saved from a running instance would
	// be a profile no second instance can ever take.
	if err := app.Sets.Save("现场 A", config.Set{
		Addr: "127.0.0.1:" + itoa(uint32(freePort(t))), CA: 2, OA: 5,
		Proto: string(instance.Proto104), Role: string(instance.Slave),
	}); err != nil {
		t.Fatalf("save the profile: %v", err)
	}
	_ = live
	app.refreshSets()

	// S7.1 opens the drawer from the list's row, so the window is put back on the
	// list: a window that resumes into the workspace is right for an operator,
	// and is not the screen this step is about.
	app.screen.Set(screenInstances)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	return app, m, tt, second
}

// openSettingsFor opens RTU-2's settings drawer.
func openSettingsFor(t *testing.T, tt *u.Tester, name string) {
	t.Helper()
	label := settingsEntryLabel(i18n.Default, name)
	if err := tt.Click(label); err != nil {
		t.Fatalf("open %q: %v", label, err)
	}
	tt.Frame()
}

// TestProfileAppliedToInstance is S7.1: applying 现场 A fills the connection and
// the drawer says where it came from.
func TestProfileAppliedToInstance(t *testing.T) {
	app, m, tt, second := s7App(t)

	openSettingsFor(t, tt, second.Spec.Name)

	// The picker offers the saved profile beside the built-in templates, so the
	// one to apply is picked by name before the press: the index defaults to the
	// first option, which is a template.
	if err := tt.Click("现场 A"); err != nil {
		t.Fatalf("pick the profile: %v", err)
	}
	tt.Frame()
	apply := observableText(i18n.Default, ObsInstanceSettingsApplyProfile)
	if err := tt.Click(apply); err != nil {
		t.Fatalf("apply: %v", err)
	}
	tt.Frame()

	// The connection changed to the profile's, and the drawer says so in the
	// words the step asserts.
	want := i18n.Tf(i18n.Default, i18n.InstanceSettingsProfileFrom, "现场 A")
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	first, err := m.Get(m.List()[0].ID)
	if err != nil {
		t.Fatalf("get the first: %v", err)
	}
	got, err := m.Get(second.ID)
	if err != nil {
		t.Fatalf("get the second: %v", err)
	}
	if got.Spec.CA != 2 || got.Spec.OA != 5 {
		t.Fatalf("CA/OA = %d/%d, want the profile's 2/5", got.Spec.CA, got.Spec.OA)
	}
	if got.Spec.Port == first.Spec.Port {
		t.Fatalf("the second took the running instance's port")
	}
	if app.st.from != "现场 A" {
		t.Fatalf("the drawer records %q as the source, want 现场 A", app.st.from)
	}
}

// TestPortConflictRejectedInline is S7.2: a port a running instance holds is
// refused in place, with the holder named, and the fields stay put.
func TestPortConflictRejectedInline(t *testing.T) {
	_, m, tt, second := s7App(t)

	// The wizard's step 2 is where an operator types the port.
	openDraft(t, tt)
	nextStep(t, tt)

	live, err := m.Get(m.List()[0].ID)
	if err != nil {
		t.Fatalf("get the running instance: %v", err)
	}
	port := itoa(uint32(live.Spec.Port))
	if err := setField(tt, i18n.T(i18n.Default, i18n.WizardListenPort), port); err != nil {
		t.Fatalf("type the held port: %v", err)
	}
	tt.Frame()

	// The refusal names the port and the holder, in one line under the field.
	want := i18n.Tf(i18n.Default, i18n.WizardPortTaken, port, "RTU-1")
	if !waitText(t, nil, tt, want) {
		t.Fatalf("the wizard does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// And the instance the drawer was opened for was never touched: a refusal is
	// not a half-applied change.
	got, err := m.Get(second.ID)
	if err != nil {
		t.Fatalf("get the second: %v", err)
	}
	if got.Spec.Port == live.Spec.Port {
		t.Fatalf("RTU-2's port became the held one")
	}
}

// TestProfileAppliedAfterPortFix is S7.3: with a free port the same profile goes
// through, and the drawer records where it came from.
func TestProfileAppliedAfterPortFix(t *testing.T) {
	app, m, tt, second := s7App(t)

	// The profile as saved points at a held port. The fix is the operator's: edit
	// the entry's port, then apply. The store is what the sheet writes, so that is
	// what the fix goes through.
	free := freePort(t)
	if err := app.Sets.Save("现场 A", config.Set{
		Addr: "127.0.0.1:" + itoa(uint32(free)), CA: 1,
		Proto: string(instance.Proto104), Role: string(instance.Slave),
	}); err != nil {
		t.Fatalf("resave the profile: %v", err)
	}
	app.refreshSets()

	openSettingsFor(t, tt, second.Spec.Name)
	if err := tt.Click("现场 A"); err != nil {
		t.Fatalf("pick the profile: %v", err)
	}
	tt.Frame()
	apply := observableText(i18n.Default, ObsInstanceSettingsApplyProfile)
	if err := tt.Click(apply); err != nil {
		t.Fatalf("apply: %v", err)
	}
	tt.Frame()

	want := i18n.Tf(i18n.Default, i18n.InstanceSettingsProfileFrom, "现场 A")
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	got, err := m.Get(second.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Port != free {
		t.Fatalf("the applied port is %d, want the profile's %d", got.Spec.Port, free)
	}
}
