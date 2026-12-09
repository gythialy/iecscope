package ui

// S12 of docs/design/contract.json: an instance keeps its own data directory,
// and a restart brings the list back on idle.
//
// The two steps are the two halves of "the instance owns its directory": the
// directory is shown and changed on the instance, and the next start finds it
// again — under the same instance, not under a name that may have changed.

import (
	"os"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s12App is a window on a data root with one instance in it.
func s12App(t *testing.T, root string) (*App, *instance.Manager, *u.Tester) {
	t.Helper()
	m := instance.NewManager(root, instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	if _, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104, Port: 2404, CA: 1,
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	return app, m, tt
}

// TestInstanceDirChanged is S12.1: the settings drawer shows the instance's
// directory, and changing it changes the path on screen — to a path that ends
// with the instance's own ID, not with its display name.
func TestInstanceDirChanged(t *testing.T) {
	root := t.TempDir()
	_, m, tt := s12App(t, root)

	list := m.List()
	if len(list) != 1 {
		t.Fatalf("list holds %d instance(s), want 1", len(list))
	}
	id := list[0].ID

	// The row's own entry, named after the instance.
	open := settingsEntryLabel(i18n.Default, "RTU-2")
	if err := tt.Click(open); err != nil {
		t.Fatalf("open %q: %v", open, err)
	}
	tt.Frame()

	// The path is on screen and it is derived from the ID.
	before := list[0].DataDir
	if before == "" {
		t.Fatalf("the instance has no data directory")
	}
	if !strings.HasSuffix(before, id) {
		t.Fatalf("DataDir = %q, want a path ending in the instance id %q", before, id)
	}
	if !tt.HasText(before) {
		t.Fatalf("the settings drawer does not show %q:\n%s", before, strings.Join(tt.Texts(), "\n"))
	}

	// Changing it moves the path, and the new one still ends in the ID: the
	// directory follows the instance, not its name.
	change := i18n.T(i18n.Default, i18n.InstanceSettingsChange)
	if err := tt.Click(change); err != nil {
		t.Fatalf("click %q: %v", change, err)
	}
	tt.Frame()

	got, err := m.Get(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.DataDir == before {
		t.Fatalf("DataDir did not change: still %q", got.DataDir)
	}
	if !strings.HasSuffix(got.DataDir, id+"-custom") {
		t.Fatalf("DataDir = %q, want a path ending in %q", got.DataDir, id+"-custom")
	}
	if _, statErr := os.Stat(got.DataDir); statErr != nil {
		t.Fatalf("the new directory was not created: %v", statErr)
	}
	if !tt.HasText(got.DataDir) {
		t.Fatalf("the drawer does not show the new path %q:\n%s", got.DataDir, strings.Join(tt.Texts(), "\n"))
	}
}

// TestRestartRestoresIdle is S12.2: closing the app and opening it again brings
// the list back, and every instance is idle — a tool that came up listening
// would hold a port nobody asked for.
func TestRestartRestoresIdle(t *testing.T) {
	root := t.TempDir()
	_, first, _ := s12App(t, root)
	id := first.List()[0].ID
	dirBefore := first.List()[0].DataDir
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// A second manager on the same root is the restart.
	second := instance.NewManager(root, instance.DefaultCeiling)
	defer func() { _ = second.Close() }()
	app := listApp(ledger.New(64), session.New(ledger.New(64)), second)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	restored := second.List()
	if len(restored) != 1 {
		t.Fatalf("after the restart the list holds %d instance(s), want 1", len(restored))
	}
	if restored[0].ID != id {
		t.Fatalf("restored id = %q, want %q", restored[0].ID, id)
	}
	if restored[0].DataDir != dirBefore {
		t.Fatalf("restored DataDir = %q, want %q", restored[0].DataDir, dirBefore)
	}

	// The row says idle, which is the observable S12.2 names.
	rowID := instanceRowID("RTU-2", rowFieldState)
	// The chip draws the contract's own word for a lifecycle state, which is the
	// word the row's id is named after as well.
	want := string(instance.Idle)
	if !tt.HasText(want) {
		t.Fatalf("%s does not read %q:\n%s", rowID, want, strings.Join(tt.Texts(), "\n"))
	}
}
