package ui

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s14App is a station with one master dialed in, which is the shape S14.7-9 are
// about: a connection row that can be carrying frames or not.
func s14App(t *testing.T) (*App, string) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	inst, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	a := New(ledger.New(256), session.New(ledger.New(256)), nil, m)
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.mu.Lock()
	a.openID.Set(inst.ID)
	a.sessionFor(inst)
	// The fixture is a window already inside this station's workspace:
	// New's resume now opens only a remembered instance, so say it here.
	a.screen.Set(screenWorkspace)
	a.mu.Unlock()
	return a, inst.ID
}

// TestLiveConnShowsPulse is S14.7: a connection whose ledger grows between two
// looks is carrying frames, and its dot animates.
func TestLiveConnShowsPulse(t *testing.T) {
	a, id := s14App(t)

	// One frame arrives between the two looks.
	a.liveAt(id, time.Now())
	a.Rows.Append(ledger.Row{Seq: 1, At: time.Now(), Dir: ledger.Rx, Length: 14})

	if !a.liveAt(id, time.Now()) {
		t.Fatal("a connection whose ledger grew is not animating")
	}
}

// TestIdleConnStopsPulse is S14.8: nothing arrives for three seconds, and the
// dot stops.
func TestIdleConnStopsPulse(t *testing.T) {
	a, id := s14App(t)

	start := time.Now()
	a.Rows.Append(ledger.Row{Seq: 1, At: start, Dir: ledger.Rx, Length: 14})
	if !a.liveAt(id, start) {
		t.Fatal("the dot is not animating while the frames arrive")
	}
	// Two seconds on, still inside liveQuiet.
	if !a.liveAt(id, start.Add(2*time.Second)) {
		t.Fatal("the dot stopped before liveQuiet")
	}
	// Past it, with nothing arriving: the dot stops.
	if a.liveAt(id, start.Add(liveQuiet+time.Second)) {
		t.Fatal("a quiet connection still animates")
	}
}

// TestReducedMotionStopsPulse is S14.9: with the desktop asking for less motion,
// frames still arriving do not animate the dot.
func TestReducedMotionStopsPulse(t *testing.T) {
	a, id := s14App(t)
	a.mu.Lock()
	a.reduceMotion = true
	a.mu.Unlock()

	now := time.Now()
	a.liveAt(id, now)
	a.Rows.Append(ledger.Row{Seq: 1, At: now, Dir: ledger.Rx, Length: 14})

	if a.liveAt(id, now) {
		t.Fatal("the dot animates with reduced motion on")
	}
}

// TestLiveDotIsOnTheLinkRow is the observable the three steps above watch: the
// id has to be on the dot the frame draws, or a step has nothing to ask.
func TestLiveDotIsOnTheLinkRow(t *testing.T) {
	a, _ := s14App(t)
	// One master on the link: the row that carries the dot is drawn for a
	// station that has a connection, which is what the override says here.
	one := 1
	a.mastersOverride = &one
	tt := u.NewTester(a.View, 1440, 900)
	frame(a, tt)
	if _, ok := tt.Find(ObsSidebarConnLive); !ok {
		t.Fatalf("the link row draws no %q:\n%s",
			ObsSidebarConnLive, strings.Join(tt.Texts(), "\n"))
	}
}
