package instance

// The instance list on disk (S12): what survives a restart, what does not, and
// what happens to a file that cannot be read.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestListSurvivesRestart is the first half of S12: the rows come back, in
// creation order, and every instance is idle again.
func TestListSurvivesRestart(t *testing.T) {
	root := t.TempDir()

	first := NewManager(root, DefaultCeiling)
	a, err := first.Create(station(root, "RTU-2", 2404))
	if err != nil {
		t.Fatalf("create the first: %v", err)
	}
	b, err := first.Create(station(root, "RTU-3", 2405))
	if err != nil {
		t.Fatalf("create the second: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	second := NewManager(root, DefaultCeiling)
	defer func() { _ = second.Close() }()
	list := second.List()
	if len(list) != 2 {
		t.Fatalf("restored %d instance(s), want 2", len(list))
	}
	if list[0].ID != a.ID || list[1].ID != b.ID {
		t.Fatalf("order = %s, %s; want %s, %s", list[0].ID, list[1].ID, a.ID, b.ID)
	}
	if list[0].Spec.Name != "RTU-2" || list[1].Spec.Name != "RTU-3" {
		t.Fatalf("names = %q, %q", list[0].Spec.Name, list[1].Spec.Name)
	}
	// A restart lands on idle: the tool must not hold an endpoint while nobody
	// is watching (F12.1).
	if list[0].State != Idle {
		t.Fatalf("restored state = %s, want %s", list[0].State, Idle)
	}
	// The next create continues the sequence rather than reusing inst-3.
	next, err := second.Create(station(root, "RTU-4", 2406))
	if err != nil {
		t.Fatalf("create after restart: %v", err)
	}
	if next.ID != "inst-3" {
		t.Fatalf("next id = %s, want inst-3", next.ID)
	}
}

// TestDataDirIsKeptAndFollowsTheId is S12.1's data half: the directory is stored
// with the row, and it is derived from the ID, so a rename moves nothing.
func TestDataDirIsKeptAndFollowsTheId(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(station(root, "RTU-2", 2404))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	want := filepath.Join(root, inst.ID)
	if inst.DataDir != want {
		t.Fatalf("DataDir = %q, want %q", inst.DataDir, want)
	}

	if err := m.Rename(inst.ID, "SITE-A"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.DataDir != want {
		t.Fatalf("DataDir after rename = %q, want the ID-derived %q", got.DataDir, want)
	}
	// And it survives the restart.
	if err := m.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	again := NewManager(root, DefaultCeiling)
	defer func() { _ = again.Close() }()
	restored, err := again.Get(inst.ID)
	if err != nil {
		t.Fatalf("get after restart: %v", err)
	}
	if restored.DataDir != want {
		t.Fatalf("DataDir after restart = %q, want %q", restored.DataDir, want)
	}
}

// TestSetDirMovesTheDirectoryNotTheRoot checks the two ways a directory changes:
// one instance gets its own, and the default is still the ID's place under the
// root.
func TestSetDirMovesTheDirectoryNotTheRoot(t *testing.T) {
	root := t.TempDir()
	elsewhere := filepath.Join(t.TempDir(), "custom")
	m := NewManager(root, DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(station(root, "RTU-2", 2404))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.SetDir(inst.ID, elsewhere); err != nil {
		t.Fatalf("set dir: %v", err)
	}
	got, _ := m.Get(inst.ID)
	if got.DataDir != elsewhere {
		t.Fatalf("DataDir = %q, want %q", got.DataDir, elsewhere)
	}
	if _, err := os.Stat(elsewhere); err != nil {
		t.Fatalf("the directory was not created: %v", err)
	}

	// Clearing it returns to the default under the root.
	if err := m.SetDir(inst.ID, ""); err != nil {
		t.Fatalf("clear dir: %v", err)
	}
	got, _ = m.Get(inst.ID)
	if got.DataDir != filepath.Join(root, inst.ID) {
		t.Fatalf("DataDir = %q, want the default under the root", got.DataDir)
	}
}

// TestCorruptFileLeavesAnEmptyList: an unreadable list is a blank list, not a
// refusal to start, and it says why.
func TestCorruptFileLeavesAnEmptyList(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, fileName), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := NewManager(root, DefaultCeiling)
	defer func() { _ = m.Close() }()

	if got := len(m.List()); got != 0 {
		t.Fatalf("restored %d instance(s) from a corrupt file, want 0", got)
	}
	if m.LoadError() == nil {
		t.Fatalf("a corrupt list must say why it was not read")
	}
	// And the manager still works: a create writes a good file over the bad one.
	if _, err := m.Create(station(root, "RTU-2", 2404)); err != nil {
		t.Fatalf("create after a corrupt file: %v", err)
	}
	again := NewManager(root, DefaultCeiling)
	defer func() { _ = again.Close() }()
	if got := len(again.List()); got != 1 {
		t.Fatalf("restored %d instance(s) after rewriting, want 1", got)
	}
}

// TestUnknownVersionIsRefused: a file from a newer build is not guessed at.
func TestUnknownVersionIsRefused(t *testing.T) {
	root := t.TempDir()
	body := `{"version":99,"ceiling":10,"nextID":1,"rows":[]}`
	if err := os.WriteFile(filepath.Join(root, fileName), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	m := NewManager(root, DefaultCeiling)
	defer func() { _ = m.Close() }()

	if got := len(m.List()); got != 0 {
		t.Fatalf("restored %d instance(s) from an unknown version, want 0", got)
	}
	err := m.LoadError()
	if err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("LoadError = %v, want a version mismatch", err)
	}
}

// TestLastOpenSurvivesRestart: the remembered row is part of the file, so a
// relaunch restores it; a removed row clears it rather than dangling.
func TestLastOpenSurvivesRestart(t *testing.T) {
	root := t.TempDir()
	first := NewManager(root, DefaultCeiling)
	a, err := first.Create(station(root, "RTU-2", 2404))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := first.Create(station(root, "RTU-3", 2405)); err != nil {
		t.Fatalf("create second: %v", err)
	}
	first.SetLastOpen(a.ID)
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	second := NewManager(root, DefaultCeiling)
	defer func() { _ = second.Close() }()
	if got := second.LastOpen(); got != a.ID {
		t.Fatalf("LastOpen after restart = %q, want %q", got, a.ID)
	}
	if err := second.Remove(a.ID); err != nil {
		t.Fatalf("remove the remembered row: %v", err)
	}
	if got := second.LastOpen(); got != "" {
		t.Fatalf("LastOpen right after removing its row = %q, want cleared", got)
	}
	third := NewManager(root, DefaultCeiling)
	defer func() { _ = third.Close() }()
	// Semantics: Remove does not rewrite LastOpen in memory, but restore
	// drops a remembered id with no row, so the next launch lands on the list.
	if got := third.LastOpen(); got != "" {
		t.Fatalf("LastOpen after removing its row = %q, want cleared on restore", got)
	}
}

// TestCeilingSurvivesRestart: the ceiling is part of the file, so a lowered one
// does not silently come back to the default.
func TestCeilingSurvivesRestart(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, DefaultCeiling)
	if err := m.SetCeiling(7); err != nil {
		t.Fatalf("set ceiling: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	again := NewManager(root, DefaultCeiling)
	defer func() { _ = again.Close() }()
	if got := again.Ceiling(); got != 7 {
		t.Fatalf("ceiling after restart = %d, want 7", got)
	}
}
