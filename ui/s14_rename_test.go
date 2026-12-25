package ui

// S14.23–S14.29 — the rail's in-place rename: F2 or a double click turns the
// row's name into a field, Enter and leaving the field save, Esc throws the
// typing away, a blank name and an unchanged name never reach the manager, and
// a taken name is refused under the field with the field still open.
//
// What the steps read: the field's own Value (the text being typed), the name
// the row draws after it (SidebarRow.Name), the refusal line (S14.29), and the
// list's file — a rename that was not asked for leaves it where it was.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s14RenameApp is a window on two stations — RTU-3 and SITE-A — opened on
// RTU-3's workspace with both rows in the rail. S14.24–S14.29 rename RTU-3 and
// try the name SITE-A already holds.
func s14RenameApp(t *testing.T) (*App, *u.Tester, *instance.Manager) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	var first *instance.Instance
	for _, name := range []string{"RTU-3", "SITE-A"} {
		inst, err := m.Create(instance.Spec{
			Name: name, Role: instance.Slave, Proto: instance.Proto104,
			Host: "127.0.0.1", Port: freePort(t), CA: 1,
		})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		if first == nil {
			first = inst
		}
	}

	a := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.mu.Lock()
	a.openID.Set(first.ID)
	a.sessionFor(first)
	a.screen.Set(screenWorkspace)
	a.mu.Unlock()
	a.panel.Set(panelOverview)

	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt, m
}

// s14Described is the first access node whose description carries id as a whole
// line. A tooltip and a Description are joined by a newline, and one id here is
// a prefix of another (SidebarRow.Rename / SidebarRow.Rename.Error), so the
// match is line by line rather than a substring.
func s14Described(tt *u.Tester, id string) (u.AccessInfo, bool) {
	for _, ai := range tt.AccessAll() {
		for _, line := range strings.Split(ai.Description, "\n") {
			if line == id {
				return ai, true
			}
		}
	}
	return u.AccessInfo{}, false
}

// s14RowName is the name the rail draws on the row: the text SidebarRow.Name
// marks, which is what the steps read before, during and after a rename.
func s14RowName(tt *u.Tester) (string, bool) {
	ai, ok := s14Described(tt, ObsSidebarRowName)
	if !ok {
		return "", false
	}
	return ai.Name, true
}

// s14RowBox is the drawn box of the rail's row for a station, found by the
// group the row is: the pointer is aimed at it for the double click.
func s14RowBox(tt *u.Tester, name string) (u.Rect, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Role == u.RoleGroup && ai.Bounds.X < sidebarWidth {
			return ai.Bounds, true
		}
	}
	return u.Rect{}, false
}

// s14File is the list's own file and the stamp it carries: a rename the manager
// was never asked for leaves both where they were (S14.26–S14.28).
func s14File(t *testing.T, m *instance.Manager) (string, time.Time) {
	t.Helper()
	path := filepath.Join(m.Root(), "instances.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat the list's file: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the list's file: %v", err)
	}
	return string(data), info.ModTime()
}

// s14OpenRename puts the keyboard on the station's row and opens its rename
// field with F2 — the entry S14.23 watches — and, when text is given, replaces
// what the field holds with it. The steps differ only in what they do next.
func s14OpenRename(t *testing.T, a *App, tt *u.Tester, id, text string) {
	t.Helper()
	if !a.focusSidebarRow(id) {
		t.Fatal("the rail has no handle for the row")
	}
	tt.Frame()
	tt.Key(0, u.KeyF2)
	tt.Frame()
	if _, ok := s14Described(tt, ObsSidebarRowRename); !ok {
		t.Fatalf("F2 opened no field on the row:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if text == "" {
		return
	}
	tt.Key(u.Cmd, u.KeyA)
	tt.Type(text)
	tt.Frame()
}

// s14NotWritten fails when the list's file moved: same bytes, same stamp.
func s14NotWritten(t *testing.T, m *instance.Manager, before string, stamp time.Time) {
	t.Helper()
	after, at := s14File(t, m)
	if after != before || !at.Equal(stamp) {
		t.Fatalf("the list's file was rewritten (mtime %v -> %v)", stamp, at)
	}
}

// TestSidebarRowRenameOpensInPlace is S14.23: F2 on the row with the keyboard,
// or a double click on the row, turns the name into a field holding it.
func TestSidebarRowRenameOpensInPlace(t *testing.T) {
	a, tt, _ := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]

	if _, ok := s14Described(tt, ObsSidebarRowRename); ok {
		t.Fatal("the row draws a rename field before anything asked for one")
	}

	s14OpenRename(t, a, tt, inst.ID, "")
	field, ok := s14Described(tt, ObsSidebarRowRename)
	if !ok {
		t.Fatal("F2 opened no rename field")
	}
	if field.Value != inst.Spec.Name {
		t.Fatalf("the field holds %q, want the row's name %q", field.Value, inst.Spec.Name)
	}
	if field.Bounds.X >= sidebarWidth {
		t.Fatalf("the field is at x=%.0f, outside the rail", field.Bounds.X)
	}

	// Esc puts the row back, and the pointer's way opens the same field.
	tt.Key(0, u.KeyEscape)
	tt.Frame()
	if _, ok := s14Described(tt, ObsSidebarRowRename); ok {
		t.Fatal("Esc left the field open")
	}
	box, ok := s14RowBox(tt, inst.Spec.Name)
	if !ok {
		t.Fatalf("the row is gone after Esc:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickCount(u.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, 2)
	tt.Frame()
	field, ok = s14Described(tt, ObsSidebarRowRename)
	if !ok {
		t.Fatalf("a double click opened no field:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if field.Value != inst.Spec.Name {
		t.Fatalf("the double click's field holds %q, want %q", field.Value, inst.Spec.Name)
	}
}

// TestSidebarRowRenameSavesOnEnter is S14.24: typing a new name and pressing
// Enter renames the instance and folds the field back into the row.
func TestSidebarRowRenameSavesOnEnter(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]

	s14OpenRename(t, a, tt, inst.ID, "RTU-3B")
	tt.Key(0, u.KeyEnter)
	tt.Frame()

	if _, ok := s14Described(tt, ObsSidebarRowRename); ok {
		t.Fatal("the field is still open after Enter")
	}
	name, ok := s14RowName(tt)
	if !ok {
		t.Fatalf("the row draws no name:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if name != "RTU-3B" {
		t.Fatalf("the row reads %q, want RTU-3B", name)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Name != "RTU-3B" {
		t.Fatalf("the instance is named %q, want RTU-3B", got.Spec.Name)
	}
}

// TestSidebarRowRenameSavesOnBlur is S14.25: losing the field's focus saves
// what Enter saves — blur is not a cancel.
func TestSidebarRowRenameSavesOnBlur(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]

	s14OpenRename(t, a, tt, inst.ID, "RTU-3B")
	// The keyboard goes to the row beside it, as pressing another row would:
	// the field loses the focus and what was typed is kept.
	other := a.instanceListCell().Peek()[1]
	if !a.focusSidebarRow(other.ID) {
		t.Fatal("the rail has no handle for the row beside it")
	}
	tt.Frame()

	name, ok := s14RowName(tt)
	if !ok {
		t.Fatalf("the row draws no name after the field lost the focus:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if name != "RTU-3B" {
		t.Fatalf("the row reads %q after blur, want RTU-3B", name)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Name != "RTU-3B" {
		t.Fatalf("the instance is named %q after blur, want RTU-3B", got.Spec.Name)
	}
}

// TestSidebarRowRenameCancelsOnEscape is S14.26: Esc is not a save. The row
// reads the name it had and the list's file is not rewritten.
func TestSidebarRowRenameCancelsOnEscape(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]
	before, stamp := s14File(t, m)

	s14OpenRename(t, a, tt, inst.ID, "RTU-3X")
	tt.Key(0, u.KeyEscape)
	tt.Frame()

	if _, ok := s14Described(tt, ObsSidebarRowRename); ok {
		t.Fatal("Esc left the field open")
	}
	name, ok := s14RowName(tt)
	if !ok {
		t.Fatalf("the row draws no name after Esc:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if name != inst.Spec.Name {
		t.Fatalf("the row reads %q after Esc, want %q", name, inst.Spec.Name)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Name != inst.Spec.Name {
		t.Fatalf("the instance is named %q after Esc, want %q", got.Spec.Name, inst.Spec.Name)
	}
	s14NotWritten(t, m, before, stamp)
}

// TestSidebarRowRenameRefusesBlankName is S14.27: a name trimmed to nothing
// never reaches the manager — the row keeps the name it had and nothing is
// written, without the id standing in for a name.
func TestSidebarRowRenameRefusesBlankName(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]
	before, stamp := s14File(t, m)

	s14OpenRename(t, a, tt, inst.ID, "   ")
	tt.Key(0, u.KeyEnter)
	tt.Frame()

	name, ok := s14RowName(tt)
	if !ok {
		t.Fatalf("the row draws no name after a blank name:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if name != inst.Spec.Name {
		t.Fatalf("the row reads %q after a blank name, want %q", name, inst.Spec.Name)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Name != inst.Spec.Name {
		t.Fatalf("the instance is named %q after a blank name, want %q", got.Spec.Name, inst.Spec.Name)
	}
	s14NotWritten(t, m, before, stamp)
}

// TestSidebarRowRenameNoopWritesNothing is S14.28: opening the field and
// pressing Enter without typing asks the manager nothing, and the file keeps
// its bytes and its stamp.
func TestSidebarRowRenameNoopWritesNothing(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]
	before, stamp := s14File(t, m)

	s14OpenRename(t, a, tt, inst.ID, "")
	tt.Key(0, u.KeyEnter)
	tt.Frame()

	if _, ok := s14Described(tt, ObsSidebarRowRename); ok {
		t.Fatal("the field stayed open with the name unchanged")
	}
	name, ok := s14RowName(tt)
	if !ok {
		t.Fatalf("the row draws no name after the no-op:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if name != inst.Spec.Name {
		t.Fatalf("the row reads %q after the no-op, want %q", name, inst.Spec.Name)
	}
	s14NotWritten(t, m, before, stamp)
}

// TestSidebarRowRenameRefusesDuplicateInPlace is S14.29: a name another
// instance already has is refused under the field — no suffix, and the field
// stays open for the operator to fix it.
func TestSidebarRowRenameRefusesDuplicateInPlace(t *testing.T) {
	a, tt, m := s14RenameApp(t)
	inst := a.instanceListCell().Peek()[0]
	before, stamp := s14File(t, m)

	s14OpenRename(t, a, tt, inst.ID, "SITE-A")
	tt.Key(0, u.KeyEnter)
	tt.Frame()

	line, ok := s14Described(tt, ObsSidebarRowRenameError)
	if !ok {
		t.Fatalf("a duplicate name drew no refusal:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.T(i18n.Default, i18n.SidebarRenameDuplicate); line.Name != want {
		t.Fatalf("the refusal reads %q, want %q", line.Name, want)
	}
	field, ok := s14Described(tt, ObsSidebarRowRename)
	if !ok {
		t.Fatal("the field closed on the refusal: F12.1 refuses the name in place")
	}
	if field.Value != "SITE-A" {
		t.Fatalf("the field lost what was typed: it holds %q", field.Value)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Name != inst.Spec.Name {
		t.Fatalf("the instance was renamed to %q — a taken name takes no suffix", got.Spec.Name)
	}
	s14NotWritten(t, m, before, stamp)
}
