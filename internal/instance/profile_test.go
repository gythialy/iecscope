package instance

// Applying a connection profile, and the conflicts that stop it (F14.1, F14.2,
// S7.1–S7.3).

import (
	"errors"
	"strings"
	"testing"
)

// twoInstances is a manager holding RTU-1 (running on 2404) and RTU-2 (idle).
func twoInstances(t *testing.T) (*Manager, *Instance, *Instance) {
	t.Helper()
	m := NewManager(t.TempDir(), DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	first, err := m.Create(Spec{
		Name: "RTU-1", Role: Slave, Proto: Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the first: %v", err)
	}
	second, err := m.Create(Spec{
		Name: "RTU-2", Role: Slave, Proto: Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the second: %v", err)
	}
	if err := m.Start(t.Context(), first.ID); err != nil {
		t.Fatalf("start the first: %v", err)
	}
	live, err := m.Get(first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return m, live, second
}

// TestProfileReplacesTheConnectionAndKeepsTheDevice is S7.1's claim: applying a
// profile changes the address, the CA and the OA, and leaves the point table
// alone.
func TestProfileReplacesTheConnectionAndKeepsTheDevice(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(Spec{
		Name: "RTU-2", Role: Slave, Proto: Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
		Dataset: "装置 A",
		Blocks:  []Block{{Type: "M_SP_NA_1", From: 1001, To: 1003}},
		Rules:   []Rule{{IOA: 1001, Every: 1000000000, Op: "toggle"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	name, err := m.ApplyProfile(inst.ID, Connection{
		Name: "现场 A", Host: "10.0.0.7", Port: 2405, CA: 3, OA: 2,
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if name != "现场 A" {
		t.Fatalf("the application names %q, want the profile's own", name)
	}

	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Spec.Host != "10.0.0.7" || got.Spec.Port != 2405 {
		t.Fatalf("the endpoint is %s:%d, want 10.0.0.7:2405", got.Spec.Host, got.Spec.Port)
	}
	if got.Spec.CA != 3 || got.Spec.OA != 2 {
		t.Fatalf("CA/OA = %d/%d, want 3/2", got.Spec.CA, got.Spec.OA)
	}
	if got.Endpoint != "10.0.0.7:2405" {
		t.Fatalf("the row's endpoint is %q", got.Endpoint)
	}

	// The device is untouched: a profile is a connection, not a machine.
	if got.Spec.Dataset != "装置 A" {
		t.Fatalf("the dataset became %q", got.Spec.Dataset)
	}
	if len(got.Spec.Blocks) != 1 || len(got.Spec.Rules) != 1 {
		t.Fatalf("the table became %d block(s) and %d rule(s), want 1 and 1",
			len(got.Spec.Blocks), len(got.Spec.Rules))
	}
}

// TestProfileRefusesAPortAnotherInstanceHolds is S7.2: the conflict is caught at
// the moment of applying, and the refusal names the holder.
func TestProfileRefusesAPortAnotherInstanceHolds(t *testing.T) {
	m, first, second := twoInstances(t)

	_, err := m.ApplyProfile(second.ID, Connection{
		Name: "现场 A", Host: "127.0.0.1", Port: first.Spec.Port, CA: 1,
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("applying a held port returned %v, want ErrConflict", err)
	}
	if got := err.Error(); !strings.Contains(got, "RTU-1") {
		t.Fatalf("the refusal does not name the holder: %s", got)
	}

	// The instance is unchanged: a refusal leaves the fields where they were.
	got, _ := m.Get(second.ID)
	if got.Spec.Port == first.Spec.Port {
		t.Fatalf("a refused apply changed the port to %d", got.Spec.Port)
	}
}

// TestProfileAppliesAfterThePortIsFixed is S7.3: the same profile with a free
// port goes through.
func TestProfileAppliesAfterThePortIsFixed(t *testing.T) {
	m, first, second := twoInstances(t)
	free := freePort(t)
	if free == first.Spec.Port {
		free = freePort(t)
	}

	if _, err := m.ApplyProfile(second.ID, Connection{
		Name: "现场 A", Host: "127.0.0.1", Port: free, CA: 1,
	}); err != nil {
		t.Fatalf("apply on a free port: %v", err)
	}
	got, _ := m.Get(second.ID)
	if got.Spec.Port != free {
		t.Fatalf("the port is %d, want %d", got.Spec.Port, free)
	}
}

// TestProfileRefusesARunningInstance: changing a link's parameters under a live
// connection is not something one press may do.
func TestProfileRefusesARunningInstance(t *testing.T) {
	m, first, _ := twoInstances(t)
	_, err := m.ApplyProfile(first.ID, Connection{Name: "现场 A", Port: freePort(t)})
	if !errors.Is(err, ErrRunning) {
		t.Fatalf("applying to a running instance returned %v, want ErrRunning", err)
	}
}

// TestProfileRefusesTheOtherSide: a station's profile is not a master's.
func TestProfileRefusesTheOtherSide(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()
	inst, err := m.Create(Spec{Name: "M-1", Role: Master, Proto: Proto104, Host: "127.0.0.1", Port: 2404, CA: 1})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err = m.ApplyProfile(inst.ID, Connection{Name: "现场 A", Role: Slave})
	if !errors.Is(err, ErrWrongSide) {
		t.Fatalf("a station profile on a master returned %v, want ErrWrongSide", err)
	}
}
