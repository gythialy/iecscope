package session_test

// A 101 session over a serial port (S10.4, S10.5).
//
// The port is a pseudo-terminal, and the field device on the other end is a real
// FT1.2 secondary built on the master end. That is the whole link: the session
// opens what looks like a serial device, runs its link procedures over it, and
// the station on the far side answers. What it cannot prove is the cable, and
// that is the one thing left to a person with the device in their hand.

import (
	"context"
	"testing"

	"github.com/gythialy/g60870/ft12"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/session"
)

// secondary101 runs a station on the far end of a pty, the way a field device
// answers on a serial line.
type secondary101 struct {
	ready chan error
	bus   *ft12.Bus
	st    *station.Outstation
}

// startSecondary101 puts a 101 secondary on the master end of the pty.
func startSecondary101(t *testing.T, ctx context.Context, p *ptyPair) *secondary101 {
	t.Helper()
	o := &secondary101{ready: make(chan error, 1)}

	opts := ft12.OptionsFromProfile(testProfile101())
	opts.Profile, opts.Fields = testProfile101(), testProfile101().Fields()
	bus := ft12.NewBus(p.master, opts)
	o.bus = bus

	sec, err := ft12.NewSecondary(bus, 1)
	if err != nil {
		t.Fatalf("secondary: %v", err)
	}
	st, err := station.NewOutstation(sec, station.OutstationOptions{
		CA:       testCA,
		Fields:   testProfile101().Fields(),
		Profile:  testProfile101(),
		LinkAddr: 1,
	})
	if err != nil {
		t.Fatalf("outstation: %v", err)
	}
	o.st = st
	_ = st.Store().Add(station.Point{
		IOA: ioaSwitch, Kind: station.KindSingle,
		Value: &iec.SinglePoint{IOA: ioaSwitch, Val: true}, Group: 1,
	})

	go func() {
		o.report(st.Run(ctx))
	}()
	t.Cleanup(func() { _ = st.Close() })
	return o
}

// report records the station's exit once.
func (o *secondary101) report(err error) {
	select {
	case o.ready <- err:
	default:
	}
}

// Test101SerialSessionReachesReady is S10.4: the session opens the port, runs the
// FT1.2 link reset and comes up.
func Test101SerialSessionReachesReady(t *testing.T) {
	ctx := t.Context()
	pty := openPTY(t)
	startSecondary101(t, ctx, pty)

	h := newHarness()
	params := session.DefaultParams()
	params.Profile = testProfile101()
	params.CA = testCA
	params.Carrier = session.Carrier{
		Kind:  session.CarrierSerial,
		Proto: trace.Proto101,
		Serial: session.SerialSettings{
			Device: pty.name, Baud: 9600, DataBits: 8, StopBits: 1,
		},
		LinkAddr: 1,
	}
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect over %s: %v", pty.name, err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })

	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
	if got := h.sess.Proto(); got != trace.Proto101 {
		t.Fatalf("session protocol %v, want Proto101", got)
	}
	// The link reset is on the wire: a serial session that came up without it is
	// a session that skipped the procedure a field device waits for.
	if len(h.rows.Snapshot()) == 0 {
		t.Fatalf("no FT1.2 frames were recorded")
	}
}

// Test101SerialInterrogation is S10.5: the interrogation goes out over the line
// and the station answers with a data frame.
func Test101SerialInterrogation(t *testing.T) {
	ctx := t.Context()
	pty := openPTY(t)
	startSecondary101(t, ctx, pty)

	h := newHarness()
	params := session.DefaultParams()
	params.Profile = testProfile101()
	params.CA = testCA
	params.Carrier = session.Carrier{
		Kind:  session.CarrierSerial,
		Proto: trace.Proto101,
		Serial: session.SerialSettings{
			Device: pty.name, Baud: 9600, DataBits: 8, StopBits: 1,
		},
		LinkAddr: 1,
	}
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })

	if _, err := h.sess.Interrogate(ctx); err != nil {
		t.Fatalf("interrogate: %v", err)
	}

	// The station's answer reached the table: a 101 line that comes up but
	// answers nothing is a line with the wrong framing.
	if n := h.sess.Objects().Len(); n == 0 {
		t.Fatalf("the interrogation put nothing in the table")
	}
}

// TestSerialCarrierNeedsAPort: a serial carrier with no device is refused before
// anything is opened, which is what the wizard's empty field would otherwise
// turn into a confusing OS error.
func TestSerialCarrierNeedsAPort(t *testing.T) {
	h := newHarness()
	params := session.DefaultParams()
	params.Profile = testProfile101()
	params.Carrier = session.Carrier{
		Kind:  session.CarrierSerial,
		Proto: trace.Proto101,
	}
	if err := h.sess.Connect(t.Context(), params); err == nil {
		t.Fatalf("a serial carrier with no device was accepted")
	}
}
