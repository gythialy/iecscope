package instance

// A slave instance serves a station on its port (S4-a).
//
// These tests dial the instance the way an external master would: a real
// connection, a real interrogation, a real answer. A row that only holds a port
// would pass a "state is listening" check and fail every one of these.

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
)

// slaveSpec is a 104 slave on an ephemeral port.
func slaveSpec(t *testing.T, name string) Spec {
	t.Helper()
	return Spec{Name: name, Role: Slave, Proto: Proto104, Host: "127.0.0.1", Port: freePort(t), CA: 1}
}

// dialMaster connects a real master to addr and returns it, stopped on cleanup.
func dialMaster(t *testing.T, addr string) *sdk.Master {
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

// waitMasters waits until the manager reports n masters for id.
func waitMasters(t *testing.T, m *Manager, id string, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		got, err := m.Get(id)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if got.Masters == n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s reports %d master(s), want %d", id, got.Masters, n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestStationAnswersAnExternalMaster is the reason a slave instance exists: a
// master dials in and an interrogation comes back answered.
func TestStationAnswersAnExternalMaster(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(slaveSpec(t, "RTU-2"))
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
	if got.State != Listening {
		t.Fatalf("state = %s, want %s", got.State, Listening)
	}

	master := dialMaster(t, got.Endpoint)
	// A real answer, not just an open port: an interrogation that comes back
	// without an error means the station read its table and answered it.
	if err := master.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("interrogation: %v", err)
	}
	// And a read of one point is answered from that table too: a station that
	// only confirms interrogations still has no data.
	if _, err := master.Read(t.Context(), 1001); err != nil {
		t.Fatalf("read 1001: %v", err)
	}
}

// TestMasterCountTracksConnections is S4.1 and S4.4: the list's number follows
// the connections, up when one dials in and down when it leaves.
func TestMasterCountTracksConnections(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(slaveSpec(t, "RTU-2"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	endpoint, _ := m.Get(inst.ID)

	waitMasters(t, m, inst.ID, 0)

	first := dialMaster(t, endpoint.Endpoint)
	waitMasters(t, m, inst.ID, 1)

	second := dialMaster(t, endpoint.Endpoint)
	waitMasters(t, m, inst.ID, 2)

	// The second leaves; the first keeps its link, which is what "keeps the
	// others" means.
	if err := second.Stop(t.Context()); err != nil {
		t.Fatalf("stop the second: %v", err)
	}
	waitMasters(t, m, inst.ID, 1)

	// And the master that stayed still answers.
	if err := first.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("the remaining master's interrogation: %v", err)
	}
}

// TestStopClosesTheStation: stopping the row frees the port and drops the
// masters, so the next start can take the same port again.
func TestStopClosesTheStation(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(slaveSpec(t, "RTU-2"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, _ := m.Get(inst.ID)
	dialMaster(t, got.Endpoint)
	waitMasters(t, m, inst.ID, 1)

	if err := m.Stop(inst.ID); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start again on the same port: %v", err)
	}
	again, _ := m.Get(inst.ID)
	waitMasters(t, m, inst.ID, 0)
	if again.Endpoint != got.Endpoint {
		t.Fatalf("endpoint changed from %q to %q", got.Endpoint, again.Endpoint)
	}
	// The freed port is a port a master can reach again.
	dialMaster(t, again.Endpoint)
	waitMasters(t, m, inst.ID, 1)
}

// TestMasterLabelNamesTheOrder: the label is the order of acceptance, so an
// operator reads A and B as the contract names them.
func TestMasterLabelNamesTheOrder(t *testing.T) {
	cases := map[int]string{1: "A", 2: "B", 3: "C", 26: "Z", 27: "A"}
	for n, want := range cases {
		if got := masterLabel(n); got != want {
			t.Fatalf("masterLabel(%d) = %q, want %q", n, got, want)
		}
	}
	if got := masterLabel(0); got != "?" {
		t.Fatalf("masterLabel(0) = %q, want ?", got)
	}
}

// TestSlaveHasNoMastersWhileIdle: an instance that is not running reports none,
// which is what the column draws as an em dash on a master and what S4.4 counts
// down to.
func TestSlaveHasNoMastersWhileIdle(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	inst, err := m.Create(slaveSpec(t, "RTU-2"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, _ := m.Get(inst.ID)
	if got.Masters != 0 {
		t.Fatalf("an idle station reports %d master(s), want 0", got.Masters)
	}
	// And the port is not held: another listener can take it.
	ln, err := net.Listen("tcp", got.Endpoint)
	if err != nil {
		t.Fatalf("the idle instance is holding %s: %v", got.Endpoint, err)
	}
	_ = ln.Close()
}

// TestObserverHearsInterrogationAndWrite is the data half of S4.2 and S4.3: the
// station reports how many objects it answered an interrogation with, and which
// point an external master's command set.
func TestObserverHearsInterrogationAndWrite(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	type heard struct {
		master       string
		interrogated int
		written      uint32
	}
	got := make(chan heard, 16)
	m.SetObserver(func(e OutstationEvent) {
		got <- heard{master: e.Master, interrogated: e.Interrogated, written: e.Written}
	})

	inst, err := m.Create(slaveSpec(t, "RTU-2"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	endpoint, _ := m.Get(inst.ID)
	master := dialMaster(t, endpoint.Endpoint)

	if err := master.Interrogate(t.Context(), gstation.QOIStation); err != nil {
		t.Fatalf("interrogation: %v", err)
	}
	// The default table is three single points, and the answer says so.
	deadline := time.After(10 * time.Second)
	for {
		select {
		case e := <-got:
			if e.interrogated > 0 {
				if e.interrogated != len(defaultPoints()) {
					t.Fatalf("interrogation answered %d object(s), want %d", e.interrogated, len(defaultPoints()))
				}
				if e.master != "A" {
					t.Fatalf("the master is %q, want A (the order of acceptance)", e.master)
				}
				goto written
			}
		case <-deadline:
			t.Fatalf("the observer heard no interrogation")
		}
	}

written:
	// A direct execute on IOA 1001 is a write, and the event names the point.
	// The station runs in direct mode, so no select is needed first.
	if err := master.Execute(t.Context(), &iec.SingleCommand{IOA: 1001, On: true}); err != nil {
		t.Fatalf("command: %v", err)
	}
	deadline = time.After(10 * time.Second)
	for {
		select {
		case e := <-got:
			if e.written != 0 {
				if e.written != 1001 {
					t.Fatalf("the write names IOA %d, want 1001", e.written)
				}
				if e.master != "A" {
					t.Fatalf("the write's master is %q, want A", e.master)
				}
				return
			}
		case <-deadline:
			t.Fatalf("the observer heard no write")
		}
	}
}

// TestStationAnswersTheDatasetsBlocks is the other half of the copy: the table an
// instance was created with is the table its masters read.
//
// A station that ignored its blocks would answer the default three whatever the
// operator imported — the picker, the summary and the counts would all be true
// and the wire would still carry the wrong device.
func TestStationAnswersTheDatasetsBlocks(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultCeiling)
	defer func() { _ = m.Close() }()

	spec := slaveSpec(t, "RTU-2")
	spec.Blocks = []Block{
		{Type: "M_SP_NA_1", From: 1001, To: 1003, Points: []Point{
			{IOA: 1001, Value: "合"}, {IOA: 1002, Value: "分"}, {IOA: 1003, Value: "合"},
		}},
		{Type: "M_ME_NC_1", From: 2001, To: 2002, Points: []Point{
			{IOA: 2001, Value: "12.5"}, {IOA: 2002, Value: "13.5"},
		}},
	}
	inst, err := m.Create(spec)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, _ := m.Get(inst.ID)

	// The station holds the dataset's five points, not the default three.
	points := m.StationPoints(inst.ID)
	if len(points) != 5 {
		t.Fatalf("the station holds %d point(s), want the dataset's 5", len(points))
	}
	var sawFloat bool
	for _, p := range points {
		if p.IOA == 2001 {
			f, ok := p.Value.(*iec.Float)
			if !ok || f.Val != 12.5 {
				t.Fatalf("2001 is %v, want the dataset's 12.5", p.Value)
			}
			sawFloat = true
		}
	}
	if !sawFloat {
		t.Fatalf("the table has no 2001")
	}

	// And a master reading it gets that point back.
	master := dialMaster(t, got.Endpoint)
	answer, err := master.Read(t.Context(), 2001)
	if err != nil {
		t.Fatalf("read 2001: %v", err)
	}
	if len(answer.Objects) != 1 {
		t.Fatalf("the answer holds %d object(s)", len(answer.Objects))
	}
}
