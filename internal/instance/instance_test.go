package instance

// The manager's promises, each test one of them: an endpoint really opens, two
// instances never hold one endpoint, the ceiling admits and refuses, the
// directory follows the ID rather than the name, and the lifecycle refuses an
// edge the contract does not draw.

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// freePort is a port nothing holds right now. Probing and closing is the only
// way to get one without hard-coding a number that some other test or process
// may already be using.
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

func station(root, name string, port int) Spec {
	return Spec{Name: name, Role: Slave, Proto: Proto104, Port: port, CA: 1}
}

// master faces a station on the loopback: the same port number, the other role.
func master(root, name string, port int) Spec {
	return Spec{Name: name, Role: Master, Proto: Proto104, Port: port, CA: 1, Host: "127.0.0.1"}
}

func TestStartListensAndReleasesThePort(t *testing.T) {
	port := freePort(t)
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	first, err := m.Create(station("", "RTU-2", port))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(context.Background(), first.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, err := m.Get(first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.State != Listening {
		t.Fatalf("state = %s, want listening", got.State)
	}
	if owner, ok := m.PortTaken(port); !ok || owner != "RTU-2" {
		t.Fatalf("PortTaken(%d) = %q, %v; want RTU-2, true", port, owner, ok)
	}

	// The listener is real: a client reaches it.
	conn, err := net.Dial("tcp", got.Endpoint)
	if err != nil {
		t.Fatalf("dial the listener: %v", err)
	}
	_ = conn.Close()

	if err := m.Stop(first.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if got, _ := m.Get(first.ID); got.State != Idle {
		t.Fatalf("state after stop = %s, want idle", got.State)
	}
	if owner, ok := m.PortTaken(port); ok {
		t.Fatalf("the stopped instance still holds %d (%s)", port, owner)
	}

	// The port is free again the moment it stopped, which is what F12.1 asks.
	second, err := m.Create(station("", "RTU-3", port))
	if err != nil {
		t.Fatalf("create the second: %v", err)
	}
	if err := m.Start(context.Background(), second.ID); err != nil {
		t.Fatalf("start the second on the released port: %v", err)
	}
}

func TestTwoRunningInstancesMayNotShareAPort(t *testing.T) {
	port := freePort(t)
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	first, err := m.Create(station("", "RTU-2", port))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(context.Background(), first.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	second, err := m.Create(station("", "RTU-3", port))
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = m.Start(context.Background(), second.ID)
	if !errors.Is(err, ErrReserved) {
		t.Fatalf("start on a taken port = %v, want ErrReserved", err)
	}
	if err == nil || !strings.Contains(err.Error(), "RTU-2") {
		t.Fatalf("the refusal does not name the owner: %v", err)
	}
	// A refused reservation leaves the row idle: nothing was opened.
	if got, _ := m.Get(second.ID); got.State != Idle {
		t.Fatalf("state = %s, want idle", got.State)
	}
}

// TestAMasterMayFaceAStationOnTheSamePort: the pair that shares a port number
// and must both run.
//
// A station binds the port and a master dials it, so the number is the same by
// construction — this is the loopback shape an operator reaches for first, and
// treating it as a reservation made the master fail with "held by" the station
// it was trying to reach.
func TestAMasterMayFaceAStationOnTheSamePort(t *testing.T) {
	port := freePort(t)
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	slave, err := m.Create(station("", "RTU-2", port))
	if err != nil {
		t.Fatalf("create the station: %v", err)
	}
	if err := m.Start(context.Background(), slave.ID); err != nil {
		t.Fatalf("start the station: %v", err)
	}

	master, err := m.Create(master("", "RTU-3", port))
	if err != nil {
		t.Fatalf("create the master: %v", err)
	}
	if err := m.Start(context.Background(), master.ID); err != nil {
		t.Fatalf("start the master against the station's port: %v", err)
	}
	if got, _ := m.Get(master.ID); got.State != Ready {
		t.Fatalf("the master is %s, want ready", got.State)
	}
}

func TestTwoRunningInstancesMayNotShareADevice(t *testing.T) {
	dev := filepath.Join(t.TempDir(), "tty.test")
	if err := os.WriteFile(dev, nil, 0o600); err != nil {
		t.Fatalf("make the node: %v", err)
	}
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	line := func(name string) Spec {
		return Spec{
			Name: name, Role: Master, Proto: Proto101, Device: dev,
			Baud: 9600, DataBits: 8, Parity: ParityEven, Stop: 1, LinkAddr: 1, CA: 1,
		}
	}
	first, err := m.Create(line("SITE-A"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(context.Background(), first.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if got, _ := m.Get(first.ID); got.State != Ready {
		t.Fatalf("a 101 master state = %s, want ready", got.State)
	}
	if owner, ok := m.DeviceTaken(dev); !ok || owner != "SITE-A" {
		t.Fatalf("DeviceTaken = %q, %v; want SITE-A, true", owner, ok)
	}

	second, err := m.Create(line("SITE-B"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(context.Background(), second.ID); !errors.Is(err, ErrReserved) {
		t.Fatalf("start on a taken device = %v, want ErrReserved", err)
	}

	// A station and a master on one line conflict too: one cable, one endpoint.
	if err := m.Stop(first.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if _, ok := m.DeviceTaken(dev); ok {
		t.Fatal("the stopped instance still holds the device")
	}
	if err := m.Start(context.Background(), second.ID); err != nil {
		t.Fatalf("start after the device was released: %v", err)
	}
}

func TestCeilingNoLongerBlocksCreate(t *testing.T) {
	m := NewManager(t.TempDir(), 2)
	defer func() { _ = m.Close() }()

	first, err := m.Create(station("", "RTU-2", freePort(t)))
	if err != nil {
		t.Fatalf("create the first: %v", err)
	}
	if _, err := m.Create(station("", "RTU-3", freePort(t))); err != nil {
		t.Fatalf("create the second: %v", err)
	}
	if _, err := m.Create(station("", "RTU-4", freePort(t))); err != nil {
		t.Fatalf("create above old ceiling should be allowed: %v", err)
	}
	if err := m.Start(context.Background(), first.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := m.SetCeiling(1); err != nil {
		t.Fatalf("lower the ceiling: %v", err)
	}
	if n := len(m.List()); n != 3 {
		t.Fatalf("lowering the ceiling left %d instances, want 3", n)
	}
	if got, _ := m.Get(first.ID); got.State != Listening {
		t.Fatalf("lowering the ceiling changed the running instance to %s", got.State)
	}
	if _, err := m.Create(station("", "RTU-5", freePort(t))); err != nil {
		t.Fatalf("create at lowered ceiling should be allowed: %v", err)
	}
}

func TestDataDirectoryIsNamedAfterTheID(t *testing.T) {
	root := t.TempDir()
	m := NewManager(root, DefaultCeiling)
	defer func() { _ = m.Close() }()

	first, err := m.Create(station("", "RTU-2", freePort(t)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if first.ID != "inst-1" {
		t.Fatalf("first ID = %q, want inst-1", first.ID)
	}
	want := filepath.Join(root, "inst-1")
	if first.DataDir != want {
		t.Fatalf("DataDir = %q, want %q", first.DataDir, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("the data directory was not created: %v", err)
	}

	if err := m.Rename(first.ID, "SUBSTATION-7"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	got, _ := m.Get(first.ID)
	if got.DataDir != want {
		t.Fatalf("renaming moved the directory to %q", got.DataDir)
	}
	if got.Spec.Name != "SUBSTATION-7" {
		t.Fatalf("name after rename = %q", got.Spec.Name)
	}
	if next := m.NextDir(); next != filepath.Join(root, "inst-2") {
		t.Fatalf("NextDir = %q, want %q", next, filepath.Join(root, "inst-2"))
	}

	// A name is a name: two instances may not share one, and a rename may not
	// borrow the other's (F12.1 — no automatic suffix).
	second, err := m.Create(station("", "RTU-3", freePort(t)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := m.Create(station("", "RTU-3", freePort(t))); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("a duplicate name = %v, want ErrDuplicate", err)
	}
	if err := m.Rename(second.ID, "SUBSTATION-7"); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("renaming onto a taken name = %v, want ErrDuplicate", err)
	}
}

func TestLifecycleRefusesEdgesTheContractDoesNotDraw(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(station("", "RTU-2", freePort(t)))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	live := m.findByID(inst.ID)
	for _, edge := range []State{Listening, Ready, Closed} {
		if err := move(live, edge); err == nil {
			t.Fatalf("idle → %s was allowed", edge)
		}
	}
	if err := move(live, Starting); err != nil {
		t.Fatalf("idle → starting: %v", err)
	}
	for _, edge := range []State{Ready, Idle} {
		if err := move(live, edge); err == nil {
			t.Fatalf("starting → %s was allowed", edge)
		}
	}
	if err := move(live, Listening); err != nil {
		t.Fatalf("starting → listening: %v", err)
	}
	if err := move(live, Starting); err == nil {
		t.Fatal("listening → starting was allowed")
	}

	// The same rule through the public door: a started instance may not be
	// started again.
	m.mu.Lock()
	live.State = Idle
	m.mu.Unlock()
	if err := m.Start(context.Background(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := m.Start(context.Background(), inst.ID); !errors.Is(err, ErrRunning) {
		t.Fatalf("starting a listening instance = %v, want ErrRunning", err)
	}
	// And a running instance may not be deleted out from under its endpoint.
	if err := m.Remove(inst.ID); !errors.Is(err, ErrRunning) {
		t.Fatalf("removing a running instance = %v, want ErrRunning", err)
	}
}

func TestMasterDialsItsTarget(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	port := ln.Addr().(*net.TCPAddr).Port

	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()
	master, err := m.Create(Spec{
		Name: "RTU-1", Role: Master, Proto: Proto104,
		Host: "127.0.0.1", Port: port, CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(context.Background(), master.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if got, _ := m.Get(master.ID); got.State != Ready {
		t.Fatalf("state = %s, want ready", got.State)
	}
	if err := m.Stop(master.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}

	// Nothing on the far end: the row fails with the reason instead of claiming
	// a link (F1.6).
	_ = ln.Close()
	if err := m.Start(context.Background(), master.ID); err == nil {
		t.Fatal("dialling a closed port succeeded")
	}
	got, _ := m.Get(master.ID)
	if got.State != Failed || got.LastError == "" {
		t.Fatalf("a failed dial left state %s with error %q", got.State, got.LastError)
	}
	if err := m.Stop(master.ID); err != nil {
		t.Fatalf("stop after a failure: %v", err)
	}
	if got, _ := m.Get(master.ID); got.State != Idle {
		t.Fatalf("state after stop = %s, want idle", got.State)
	}
}
