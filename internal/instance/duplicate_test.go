package instance

import (
	"errors"
	"testing"
)

// TestDuplicateCopiesTheShape: the copy is a second instance of the same role,
// protocol and table, with a name and port of its own so both can run.
func TestDuplicateCopiesTheShape(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	src, err := m.Create(Spec{
		Name: "RTU-2", Role: Slave, Proto: Proto104, Port: freePort(t), CA: 7,
		Blocks: []Block{{
			Type: "M_SP_NA_1", From: 1, To: 2,
			Points: []Point{{IOA: 1, Value: "1"}, {IOA: 2, Value: "0"}},
		}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	cp, err := m.Duplicate(src.ID)
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if cp.ID == src.ID {
		t.Fatal("the copy has the original's id")
	}
	if cp.Spec.Name == src.Spec.Name {
		t.Fatalf("the copy is still named %q", cp.Spec.Name)
	}
	if cp.Spec.Role != src.Spec.Role || cp.Spec.Proto != src.Spec.Proto || cp.Spec.CA != src.Spec.CA {
		t.Fatalf("the copy changed shape: %+v", cp.Spec)
	}
	if cp.Spec.Port == src.Spec.Port {
		t.Fatalf("both listen on %d; a copy that cannot run beside the original is not a copy", cp.Spec.Port)
	}
	if cp.State != Idle {
		t.Fatalf("the copy starts %s, want idle", cp.State)
	}
	if len(cp.Spec.Blocks) != 1 || len(cp.Spec.Blocks[0].Points) != 2 {
		t.Fatalf("the point table did not come along: %+v", cp.Spec.Blocks)
	}

	// The table is a copy, not a shared slice: editing the copy leaves the
	// original alone.
	cp.Spec.Blocks[0].Points[0].Value = "changed"
	if got, _ := m.Get(src.ID); got.Spec.Blocks[0].Points[0].Value == "changed" {
		t.Fatal("the two instances share one point table")
	}
	if n := len(m.List()); n != 2 {
		t.Fatalf("the list holds %d after one duplicate, want 2", n)
	}
}

// TestDuplicateKeepsAMastersTarget: a master's port is the station it dials, so
// the copy must keep it rather than look for a free one.
func TestDuplicateKeepsAMastersTarget(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	src, err := m.Create(master("", "RTU-1", 2404))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	cp, err := m.Duplicate(src.ID)
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if cp.Spec.Port != 2404 || cp.Spec.Host != "127.0.0.1" {
		t.Fatalf("the copy dials %s:%d, want 127.0.0.1:2404", cp.Spec.Host, cp.Spec.Port)
	}
}

// TestDuplicateNamesAreUnique: three copies of one name are three names, not a
// refused second create.
func TestDuplicateNamesAreUnique(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	first, err := m.Create(station("", "RTU-2", freePort(t)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	seen := map[string]bool{first.Spec.Name: true}
	last := first
	for range 2 {
		cp, err := m.Duplicate(last.ID)
		if err != nil {
			t.Fatalf("duplicate: %v", err)
		}
		if seen[cp.Spec.Name] {
			t.Fatalf("duplicate name %q", cp.Spec.Name)
		}
		seen[cp.Spec.Name] = true
		last = cp
	}
}

// TestDuplicateOfAMissingInstance: an id the list no longer holds is the
// manager's own not-found, not a panic and not an empty row.
func TestDuplicateOfAMissingInstance(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()
	if _, err := m.Duplicate("inst-404"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("duplicate of a missing id = %v, want ErrNotFound", err)
	}
}
