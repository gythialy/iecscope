// IEC 60870-5-101 acceptance for issue #12 (F1.3): a 101 link over a TCP
// carrier against an in-process FT1.2 outstation, the device list a serial
// carrier is chosen from, and the hot-plug detection the panel relies on.
//
// There is no serial hardware in this environment, so the serial carrier is
// proven at the level it can be: the device directory (a temporary one, so a
// plugged port can be simulated exactly), and — when the platform has one — a
// pseudo-terminal standing in for the cable.
package session_test

import (
	"bytes"
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/ft12"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"
	"github.com/gythialy/g60870/trace"
	"github.com/gythialy/g60870/transport/serial"
	"github.com/gythialy/g60870/transport/tcp"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// testProfile101 is the 101 parameter set both ends speak. Its one-octet link
// address is what g60870's FT1.2 framing implements, and its t1 is short enough
// that a wedged exchange fails the test instead of the suite.
func testProfile101() profile.Profile {
	p := profile.IEC101
	p.LinkAddrLen = 1
	p.T1 = 4 * time.Second
	// A 101 profile carries no windows; t2 belongs to 104 and validating a
	// 101 line with a t2 above its t1 would reject the profile itself.
	p.T2 = 0
	p.T3 = 20 * time.Second
	p.MaxRetries = 2
	return p
}

// outstation101 is an in-process FT1.2 controlled station on an ephemeral
// loopback port: the same shape as a gateway that wraps a serial line in a
// socket, which is what makes the TCP carrier a carrier and not a second
// protocol.
type outstation101 struct {
	addr  string
	ready chan error

	mu  sync.Mutex
	st  *station.Outstation
	bus *ft12.Bus

	wg sync.WaitGroup
}

// startOutstation101 brings a 101 outstation up on 127.0.0.1 port 0.
func startOutstation101(t *testing.T, ctx context.Context, p profile.Profile) *outstation101 {
	t.Helper()
	o := &outstation101{ready: make(chan error, 1)}

	ln, err := tcp.Listen(net.JoinHostPort(loopbackHost, "0"))
	if err != nil {
		t.Fatalf("listen for a 101 outstation: %v", err)
	}
	o.addr = ln.Addr().String()

	serveCtx, cancel := context.WithCancel(ctx)
	t.Cleanup(func() {
		cancel()
		_ = ln.Close()
		o.wg.Wait()
	})

	o.wg.Add(1)
	go func() {
		defer o.wg.Done()
		conn, err := ln.Accept()
		if err != nil {
			o.report(err)
			return
		}
		defer func() { _ = conn.Close() }()
		o.serve(serveCtx, conn, p)
	}()
	return o
}

// serve runs the outstation on one accepted connection.
func (o *outstation101) serve(ctx context.Context, conn *tcp.Conn, p profile.Profile) {
	opts := ft12.OptionsFromProfile(p)
	opts.Profile, opts.Fields = p, p.Fields()
	bus := ft12.NewBus(conn, opts)

	o.mu.Lock()
	o.bus = bus
	o.mu.Unlock()

	sec, err := ft12.NewSecondary(bus, 1)
	if err != nil {
		o.report(err)
		return
	}
	st, err := station.NewOutstation(sec, station.OutstationOptions{
		CA:       testCA,
		Fields:   p.Fields(),
		Profile:  p,
		LinkAddr: 1,
	})
	if err != nil {
		_ = sec.Close()
		o.report(err)
		return
	}
	store := st.Store()
	_ = store.Add(station.Point{IOA: ioaSwitch, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaSwitch, Val: true}, Group: 1})
	_ = store.Add(station.Point{IOA: 300, Kind: station.KindNormalized, Value: &iec.Normalized{IOA: 300, Val: 4321}, Group: 9})

	o.mu.Lock()
	o.st = st
	o.mu.Unlock()

	go func() {
		if err := st.Start(ctx); err != nil {
			o.report(err)
		}
	}()
	o.report(nil)
	<-ctx.Done()
	_ = st.Close()
}

func (o *outstation101) report(err error) {
	select {
	case o.ready <- err:
	default:
	}
}

// wait blocks until the accepted connection configured its outstation.
func (o *outstation101) wait(t *testing.T) {
	t.Helper()
	select {
	case err := <-o.ready:
		if err != nil {
			t.Fatalf("serving a 101 session on %s: %v", o.addr, err)
		}
	case <-time.After(settleTimeout):
		t.Fatalf("no 101 session was served on %s within %s", o.addr, settleTimeout)
	}
}

// params101 is the connect form's 101 section as the panel would build it.
func params101(addr string, p profile.Profile, carrier session.Carrier) session.Params {
	carrier.Proto = trace.Proto101
	return session.Params{
		Addr:    addr,
		CA:      testCA,
		Profile: p,
		Timeout: 10 * time.Second,
		Carrier: carrier,
	}
}

// Test101OverTCPCarrier is the end-to-end pass the acceptance asks for: the same
// session object that opens a 104 link opens a 101 link here, over a socket, and
// the frames reach the ledger named as FT1.2 and trace as FT1.2.
func Test101OverTCPCarrier(t *testing.T) {
	ctx := t.Context()
	p := testProfile101()
	o := startOutstation101(t, ctx, p)

	h := newHarness()
	params := params101(o.addr, p, session.Carrier{Kind: session.CarrierTCP, LinkAddr: 1})
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect 101 over TCP to %s: %v", o.addr, err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)

	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
	if got := h.sess.Proto(); got != trace.Proto101 {
		t.Fatalf("session protocol %v, want Proto101", got)
	}

	// The link reset and the interrogation of Start are already on the wire;
	// wait for a data frame that carries an ASDU out of the interrogation.
	h.waitFor(t, "an FT1.2 frame carrying an interrogation answer", func() bool {
		for _, f := range h.snapshot101(t, p.Fields()) {
			if f.asdu != nil && f.asdu.Type == iec.MSPNA1 {
				return true
			}
		}
		return false
	})

	rows := h.rows.Snapshot()
	traced := 0
	for _, r := range rows {
		if !strings.HasPrefix(r.Type, "FT1.2") {
			t.Fatalf("row #%d is named %q: a 101 frame must name the FT1.2 layer", r.Seq, r.Type)
		}
		// The detail pane traces with exactly this call; a row it cannot
		// trace is a row the pane would show empty.
		fields, err := trace.Frame(r.Raw, h.sess.Proto(), h.sess.Fields())
		if err != nil {
			t.Fatalf("row #%d (%s) does not trace: %v", r.Seq, r.Type, err)
		}
		layers := map[trace.Layer]bool{}
		covered := 0
		for _, f := range fields {
			layers[f.Layer] = true
			covered += f.Length
		}
		if !layers[trace.LayerFT12] {
			t.Fatalf("row #%d traced without an FT1.2 field: %v", r.Seq, fields)
		}
		if covered != r.Length {
			t.Fatalf("row #%d: traced fields cover %d of %d bytes", r.Seq, covered, r.Length)
		}
		if layers[trace.LayerASDU] {
			traced++
		}
	}
	if traced == 0 {
		t.Fatalf("no row traced down to an ASDU\n%s", h.report())
	}
}

// Test101LinkAddressWidthComesFromTheProfile checks the profile really decides
// the address width. One and two octets are both legal on the wire since g60870
// v0.2.0; anything else is refused by name rather than encoded as something the
// peer would reject.
func Test101LinkAddressWidthComesFromTheProfile(t *testing.T) {
	ctx := t.Context()

	// A width the framing cannot produce is refused before a dial is attempted,
	// so the address in the request never has to be reachable.
	bad := testProfile101()
	bad.LinkAddrLen = 3
	h := newHarness()
	err := h.sess.Connect(ctx, params101("127.0.0.1:1", bad, session.Carrier{Kind: session.CarrierTCP, LinkAddr: 1}))
	if err == nil {
		_ = h.sess.Disconnect(context.Background())
		t.Fatalf("a three-octet link address was accepted")
	}
	if !strings.Contains(err.Error(), "链路地址长度") {
		t.Fatalf("error %q does not name the address width", err.Error())
	}
	if state, reason := h.sess.State(); state != session.Closed || reason == "" {
		t.Fatalf("state %s (%q), want closed with the reason named", state, reason)
	}

	// Two octets pass validation: the dial is attempted and fails on the port,
	// which is a different error and proves the width was not the blocker.
	wide := testProfile101()
	wide.LinkAddrLen = 2
	h2 := newHarness()
	err = h2.sess.Connect(ctx, params101("127.0.0.1:1", wide, session.Carrier{Kind: session.CarrierTCP, LinkAddr: 1}))
	if err != nil && strings.Contains(err.Error(), "链路地址长度") {
		t.Fatalf("a two-octet link address was refused: %v", err)
	}
	_ = h2.sess.Disconnect(context.Background())
}

// Test101BalancedNeedsAnOwnAddress checks the profile's link procedure is
// consulted: balanced mode makes this end a station, so a carrier without an own
// address is refused rather than silently treated as unbalanced.
func Test101BalancedNeedsAnOwnAddress(t *testing.T) {
	ctx := t.Context()
	p := testProfile101()
	p.Mode = profile.Balanced

	h := newHarness()
	err := h.sess.Connect(ctx, params101("127.0.0.1:1", p, session.Carrier{Kind: session.CarrierTCP, LinkAddr: 1}))
	if err == nil {
		_ = h.sess.Disconnect(context.Background())
		t.Fatalf("balanced mode without an own address was accepted")
	}
	if !strings.Contains(err.Error(), "平衡模式") {
		t.Fatalf("error %q does not say balanced mode needs an own address", err.Error())
	}
}

// TestSerialDevicesListsCallOutPortsOnly is the discovery half of the acceptance
// on a fake directory. macOS pairs every port with a dial-in twin that must
// never be opened, and the device list must not offer it.
func TestSerialDevicesListsCallOutPortsOnly(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"cu.usbserial-1420", "tty.usbserial-1420", "cu.Bluetooth-Incoming-Port", "ttyUSB0"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "cu.adirectory"), 0o700); err != nil {
		t.Fatalf("create a directory that looks like a port: %v", err)
	}

	devices, err := session.SerialDevices(dir)
	if err != nil {
		t.Fatalf("list %s: %v", dir, err)
	}
	var got []string
	for _, d := range devices {
		got = append(got, d.Name)
	}
	want := []string{"cu.Bluetooth-Incoming-Port", "cu.usbserial-1420", "ttyUSB0"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("device list %v, want %v (sorted, no dial-in twin, no directory)", got, want)
	}
	for _, d := range devices {
		if d.Path != filepath.Join(dir, d.Name) {
			t.Fatalf("device %s reports path %q", d.Name, d.Path)
		}
	}

	// A directory that does not exist is an empty list, not an error: a machine
	// without serial support still runs 104 sessions.
	empty, err := session.SerialDevices(filepath.Join(dir, "absent"))
	if err != nil || len(empty) != 0 {
		t.Fatalf("missing device directory: %v, %d devices", err, len(empty))
	}
}

// TestDeviceWatchReportsAHotPluggedPort is the acceptance sentence "a device
// plugged in while the panel is open appears in the list without a restart",
// driven on a directory the test owns.
func TestDeviceWatchReportsAHotPluggedPort(t *testing.T) {
	dir := t.TempDir()
	w := session.NewDeviceWatch(dir)

	all, added, err := w.Poll()
	if err != nil || len(all) != 0 || len(added) != 0 {
		t.Fatalf("first poll of an empty directory: %d devices, %d new, %v", len(all), len(added), err)
	}

	plug := filepath.Join(dir, "cu.usbserial-A600")
	if err := os.WriteFile(plug, nil, 0o600); err != nil {
		t.Fatalf("plug a device: %v", err)
	}
	all, added, err = w.Poll()
	if err != nil {
		t.Fatalf("poll after plugging: %v", err)
	}
	if len(all) != 1 || len(added) != 1 || added[0].Path != plug {
		t.Fatalf("after plugging: %d devices, new %v", len(all), added)
	}

	// The same device is not new twice: a panel that reported it on every poll
	// would train the operator to ignore the line.
	if _, added, err = w.Poll(); err != nil || len(added) != 0 {
		t.Fatalf("second poll reported %v as new (%v)", added, err)
	}

	second := filepath.Join(dir, "cu.usbserial-B700")
	if err := os.WriteFile(second, nil, 0o600); err != nil {
		t.Fatalf("plug a second device: %v", err)
	}
	if all, added, err = w.Poll(); err != nil || len(all) != 2 || len(added) != 1 || added[0].Path != second {
		t.Fatalf("after a second plug: %d devices, new %v (%v)", len(all), added, err)
	}

	// An unplugged port disappears from the list, so the panel cannot offer a
	// device that is no longer there.
	if err := os.Remove(plug); err != nil {
		t.Fatalf("unplug: %v", err)
	}
	if all, added, err = w.Poll(); err != nil || len(all) != 1 || len(added) != 0 {
		t.Fatalf("after unplugging: %d devices, new %v (%v)", len(all), added, err)
	}
}

// Test101OverPseudoTerminalCarrier runs the same session over a character
// device instead of a socket. A pseudo-terminal is not a UART, but it is the
// only serial node this environment has, and it proves the carrier opens a
// device node, hands it to FT1.2 and closes it again.
func Test101OverPseudoTerminalCarrier(t *testing.T) {
	ctx := t.Context()
	p := testProfile101()

	pair := serial.Sim()
	if !pair.PTY {
		_ = pair.Close()
		t.Skipf("no pseudo-terminal on this platform: %v", pair.FallbackErr)
	}
	// The far end of the pair is a device node the session opens by name. The
	// simulator's own handle stays open: closing the last slave would make the
	// master read end-of-file and the far end would be gone before the session
	// dialled it.
	slave, ok := pair.B.(*os.File)
	if !ok {
		_ = pair.Close()
		t.Skipf("the simulator's slave end is not a device node")
	}
	path := slave.Name()

	bus := ft12.NewBus(pair.A, ft12.Options{Profile: p, Fields: p.Fields(), Baud: 9600})
	sec, err := ft12.NewSecondary(bus, 1)
	if err != nil {
		_ = pair.Close()
		t.Fatalf("secondary: %v", err)
	}
	st, err := station.NewOutstation(sec, station.OutstationOptions{CA: testCA, Fields: p.Fields(), Profile: p, LinkAddr: 1})
	if err != nil {
		_ = pair.Close()
		t.Fatalf("outstation: %v", err)
	}
	_ = st.Store().Add(station.Point{IOA: ioaSwitch, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaSwitch, Val: true}, Group: 1})
	go func() {
		if err := st.Start(ctx); err != nil {
			t.Logf("outstation on the pseudo-terminal stopped: %v", err)
		}
	}()
	t.Cleanup(func() {
		_ = st.Close()
		_ = pair.Close()
	})

	h := newHarness()
	carrier := session.Carrier{Kind: session.CarrierSerial, LinkAddr: 1, Serial: session.DefaultSerialSettings()}
	carrier.Serial.Device = path
	if err := h.sess.Connect(ctx, params101(path, p, carrier)); err != nil {
		t.Fatalf("connect 101 on %s: %v", path, err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })

	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
	h.waitFor(t, "an FT1.2 frame from the pseudo-terminal", func() bool {
		for _, f := range h.snapshot101(t, p.Fields()) {
			if f.asdu != nil {
				return true
			}
		}
		return false
	})
}

// snapshot101 reads the ledger back as FT1.2 frames. A row the FT1.2 reader
// cannot parse is a defect in the ledger, not a transient state.
func (h *harness) snapshot101(t *testing.T, fl iec.FieldLengths) []ft12Frame {
	t.Helper()
	rows := h.rows.Snapshot()
	out := make([]ft12Frame, 0, len(rows))
	for i, r := range rows {
		if r.Length != len(r.Raw) {
			t.Fatalf("row %d: length column %d, raw %d bytes", i, r.Length, len(r.Raw))
		}
		f, err := ft12.ReadFrame(bytes.NewReader(r.Raw))
		if err != nil {
			t.Fatalf("row %d: the ledger holds bytes that are not an FT1.2 frame: %v", i, err)
		}
		got := ft12Frame{row: r, kind: f.Kind}
		if f.Kind == ft12.KindVariable {
			a, err := iec.Decode(f.ASDU, fl)
			if err != nil {
				t.Fatalf("row %d: a variable frame does not decode: %v", i, err)
			}
			got.asdu = a
		}
		out = append(out, got)
	}
	return out
}

// ft12Frame is one ledger row read back as an FT1.2 frame.
type ft12Frame struct {
	row  ledger.Row
	kind ft12.Kind
	asdu *iec.ASDU
}
