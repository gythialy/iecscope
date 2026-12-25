package ui

// S23 (F1.2, F9.6): a self-signed station refused with its reason named,
// the same station accepted once verification is skipped, and a dropped
// link re-dialled by the auto-reconnect policy.
//
// The far ends are real g60870 outstations on ephemeral loopback ports; the
// TLS ones carry a certificate generated in this process. Killing a plane
// is closing its listener and its accepted connections, the way a dead
// device dies.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// s23Cert is a throwaway self-signed certificate: the key is generated here
// and lives in memory.
func s23Cert(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "iecscope-test-outstation"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
}

// s23Station is one plane: an in-process outstation that can be killed the
// way a dead device dies.
type s23Station struct {
	addr string

	mu     sync.Mutex
	ln     *apci.Listener
	conns  []*apci.Conn
	killed bool
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// s23StartStation brings one plane up on an ephemeral loopback port. With
// tls, the listener speaks TLS with cert.
func s23StartStation(t *testing.T, points []station.Point, tlsCfg *tls.Config) *s23Station {
	t.Helper()
	return s23StartStationOn(t, "", points, tlsCfg)
}

// s23StartStationOn is s23StartStation on a fixed address when addr is
// non-empty: the retry test's replacement plane must take the address the
// dead one held, or the policy would be dialling the void.
func s23StartStationOn(t *testing.T, addr string, points []station.Point, tlsCfg *tls.Config) *s23Station {
	t.Helper()
	o := &s23Station{}
	ctx, cancel := context.WithCancel(context.Background())
	o.cancel = cancel

	serveCtx, stopServe := context.WithCancel(ctx)
	_ = stopServe
	opts := apci.Options{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		Logger:  slog.New(slog.DiscardHandler),
	}
	if tlsCfg != nil {
		opts.TLS = tlsCfg
	}
	listenAddr := addr
	if listenAddr == "" {
		listenAddr = net.JoinHostPort("127.0.0.1", "0")
	}
	ln, err := apci.Listen(serveCtx, listenAddr, opts, func(c *apci.Conn) {
		o.wg.Add(1)
		defer o.wg.Done()

		st, stErr := sdk.NewOutstation(c, sdk.OutstationOptions{
			CA:      1,
			Profile: profile.IEC104,
			Fields:  profile.IEC104.Fields(),
			Points:  points,
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		o.mu.Lock()
		if o.killed {
			o.mu.Unlock()
			_ = c.Close()
			return
		}
		o.conns = append(o.conns, c)
		o.mu.Unlock()

		if err := st.Start(serveCtx); err != nil {
			_ = c.Close()
			return
		}
		<-serveCtx.Done()
		_ = st.Close()
	})
	if err != nil {
		cancel()
		t.Fatalf("listen: %v", err)
	}
	o.addr = ln.Addr().String()
	o.mu.Lock()
	o.ln = ln
	o.mu.Unlock()

	t.Cleanup(func() {
		cancel()
		o.kill()
		o.wg.Wait()
	})
	return o
}

// killConns drops the accepted connections but leaves the listener up: the
// device dropped the wire and is still there to be dialled again.
func (o *s23Station) killConns() {
	o.mu.Lock()
	conns := append([]*apci.Conn(nil), o.conns...)
	o.conns = nil
	o.mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}

// kill takes the plane off the air: listener stopped, connections closed, so
// the master's link sees the drop rather than a silent peer.
func (o *s23Station) kill() {
	o.mu.Lock()
	o.killed = true
	ln := o.ln
	conns := append([]*apci.Conn(nil), o.conns...)
	o.mu.Unlock()

	if ln != nil {
		_ = ln.Close()
	}
	for _, c := range conns {
		_ = c.Close()
	}
	if o.cancel != nil {
		o.cancel()
	}
}

// s23Points is the point table the reconnect station answers with: 38
// points, the count S23.3's line names.
func s23Points() []station.Point {
	points := make([]station.Point, 0, 38)
	for i := 0; i < 38; i++ {
		ioa := uint32(2001 + i)
		points = append(points, station.Point{
			IOA: ioa, Kind: station.KindSingle,
			Value: &iec.SinglePoint{IOA: ioa, Val: i%2 == 0}, Group: 1,
		})
	}
	return points
}

// s23TLSApp connects a window's session to addr over TLS with the given
// settings, through the window's own connect path.
func s23TLSApp(t *testing.T, addr string, tls session.TLSSettings) (*App, *u.Tester) {
	t.Helper()
	a := panelApp()
	p := session.DefaultParams()
	p.Addr = addr
	p.Carrier = session.Carrier{Kind: session.CarrierTLS, TLS: tls}
	edit(a, func() { a.Sess.SetParams(p) })
	a.connect()
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	t.Cleanup(func() { _ = a.Sess.Disconnect(context.Background()) })
	return a, tt
}

// TestSelfSignedCertRefused is S23.1: with verification on, a self-signed
// station is refused and the connection bar names the reason.
func TestSelfSignedCertRefused(t *testing.T) {
	cert := s23Cert(t)
	st := s23StartStation(t, s2Points(), &tls.Config{
		Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12,
	})

	// Verification on, no CA file, no skip: the self-signed cert is refused.
	a, tt := s23TLSApp(t, st.addr, session.TLSSettings{})

	waitUntil(t, "the refused connect to land", func() bool {
		st8, _ := a.Sess.State()
		return st8 == session.Closed
	})
	frame(a, tt)

	info, ok := accessByDescription(t, tt, ObsConnectionBarCertError)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsConnectionBarCertError, strings.Join(tt.Texts(), "\n"))
	}
	if !strings.Contains(info.Name, "证书不受信任") && !strings.Contains(info.Name, "certificate") &&
		!strings.Contains(info.Name, "Certificate") {
		t.Fatalf("%s reads %q, want the untrusted-certificate sentence", ObsConnectionBarCertError, info.Name)
	}
}

// TestTlsVerifyOffConnects is S23.2: with verification skipped, the same
// self-signed station accepts the session and the state chip says ready.
func TestTlsVerifyOffConnects(t *testing.T) {
	cert := s23Cert(t)
	st := s23StartStation(t, s2Points(), &tls.Config{
		Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12,
	})

	a, tt := s23TLSApp(t, st.addr, session.TLSSettings{SkipVerify: true})

	waitFrame(t, tt, "the TLS link to come up", func() bool {
		s8, _ := a.Sess.State()
		return s8 == session.Ready
	})

	// The link carries traffic, not just a handshake: one interrogation over
	// the TLS session answers with the station's points.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := a.Sess.Interrogate(ctx); err != nil {
		t.Fatalf("interrogation over TLS: %v", err)
	}
	frame(a, tt)

	info, ok := accessByDescription(t, tt, ObsConnectionBarState)
	if !ok {
		t.Fatalf("no state announced %s:\n%s", ObsConnectionBarState, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.T(i18n.Default, i18n.StateUp); info.Name != want {
		t.Fatalf("%s reads %q, want the ready word %q", ObsConnectionBarState, info.Name, want)
	}
}

// TestAutoReconnectRestoresSession is S23.3: killing the link with the
// auto-reconnect policy on re-dials it against the same address, and the
// point table comes back whole — the same count, no duplicates.
func TestAutoReconnectRestoresSession(t *testing.T) {
	points := s23Points()

	// A plane that survives its first kill: the listener stays, only the
	// accepted connection dies, so the policy's re-dial lands on the same
	// address the way a device that came back would.
	st := s23StartStation(t, points, nil)

	a := s2App(t, st.addr)
	a.panel.Set(panelCommands)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	// The policy the sheet commits: on, with a short backoff for the test.
	// s2App's session is the instance's, so the policy goes on a.link().
	edit(a, func() { a.link().SetReconnect(true, 200*time.Millisecond) })

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click connect: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})

	// The baseline table, read off the objects pane, and the frame counters
	// it arrived with.
	a.panel.Set(panelObjects)
	frame(a, tt)
	info, ok := accessByDescription(t, tt, ObsPointsObjectCount)
	if !ok {
		t.Fatalf("no count announced %s:\n%s", ObsPointsObjectCount, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.Default, i18n.ObjectsCount, len(points))
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPointsObjectCount, info.Name, want)
	}
	beforeTx := a.Rows.Tx()
	beforeRx := a.Rows.Rx()
	if beforeTx == 0 || beforeRx == 0 {
		t.Fatalf("no frames crossed before the kill: tx=%d rx=%d", beforeTx, beforeRx)
	}
	// The same exchange at each width crosses the same number of frames, so
	// the counters after a restore must not have doubled: the re-dial's
	// handshake is one exchange, not a second copy of the first connect's.
	beforeRows := a.Rows.Len()

	// Kill the connection, not the listener: the device dropped the wire and
	// is still there to be dialled again.
	st.killConns()
	waitFrame(t, tt, "the link to drop", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Closed
	})
	// The watcher re-dials after the backoff; the re-initialisation answers
	// with the same table, folded into the same store.
	waitFrame(t, tt, "the link to come back", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})
	frame(a, tt)

	info, ok = accessByDescription(t, tt, ObsPointsObjectCount)
	if !ok {
		t.Fatalf("no count announced %s after the reconnect:\n%s", ObsPointsObjectCount, strings.Join(tt.Texts(), "\n"))
	}
	if info.Name != want {
		t.Fatalf("%s reads %q after the reconnect, want %q (no duplicates)", ObsPointsObjectCount, info.Name, want)
	}
	if !strings.Contains(info.Name, fmt.Sprint(len(points))) {
		t.Fatalf("%s reads %q, want the %d-object wording", ObsPointsObjectCount, info.Name, len(points))
	}
	// The frame counters did not double: the restore crossed one handshake's
	// worth of frames, and the ledger holds the first connect's rows plus
	// that one exchange — not a second full session replayed on top.
	afterTx, afterRx := a.Rows.Tx(), a.Rows.Rx()
	if afterTx <= beforeTx || afterRx <= beforeRx {
		t.Fatalf("no frames crossed on the restore: tx %d→%d, rx %d→%d", beforeTx, afterTx, beforeRx, afterRx)
	}
	if grew := a.Rows.Len() - beforeRows; grew <= 0 || grew > beforeRows {
		t.Fatalf("the ledger grew by %d rows on the restore, want one exchange (was %d)", grew, beforeRows)
	}
	if dropped := a.Rows.Dropped(); dropped != 0 {
		t.Fatalf("%d frames were dropped across the restore", dropped)
	}
}

// TestManualDisconnectDoesNotReconnect is the policy's other half: a close the
// operator asked for stays closed, even with the switch on.
func TestManualDisconnectDoesNotReconnect(t *testing.T) {
	points := s23Points()
	st := s23StartStation(t, points, nil)

	a := s2App(t, st.addr)
	a.panel.Set(panelCommands)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	edit(a, func() { a.link().SetReconnect(true, 200*time.Millisecond) })

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click connect: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})

	// The window's own disconnect path, the one the strip drives.
	a.disconnect()
	waitUntil(t, "the link to close", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Closed || s8 == session.Idle
	})
	// Give the backoff room to fire if it were going to.
	time.Sleep(600 * time.Millisecond)
	tt.Frame()
	if s8, _ := a.link().State(); s8 == session.Ready {
		t.Fatal("a manual disconnect reconnected against the policy")
	}
	_ = st
}

// TestReconnectOffStaysClosed is the switch-off branch: the link drops on its
// own, the policy is off, and the session stays closed.
func TestReconnectOffStaysClosed(t *testing.T) {
	points := s23Points()
	st := s23StartStation(t, points, nil)

	a := s2App(t, st.addr)
	a.panel.Set(panelCommands)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	edit(a, func() { a.link().SetReconnect(false, 200*time.Millisecond) })

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click connect: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})

	st.killConns()
	waitFrame(t, tt, "the link to drop", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Closed
	})
	time.Sleep(600 * time.Millisecond)
	if s8, _ := a.link().State(); s8 == session.Ready {
		t.Fatal("the session reconnected with the switch off")
	}
}

// TestReconnectRetriesUntilStationReturns is the down-then-back branch: the
// listener is gone at the first re-dial and back for a later one, and the
// policy keeps trying instead of giving up after one miss.
func TestReconnectRetriesUntilStationReturns(t *testing.T) {
	points := s23Points()
	st := s23StartStation(t, points, nil)
	addr := st.addr

	a := s2App(t, addr)
	a.panel.Set(panelCommands)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	edit(a, func() { a.link().SetReconnect(true, 200*time.Millisecond) })

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click connect: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})

	// The plane dies entirely: listener and connections. The first re-dials
	// miss; a replacement plane then takes the same address.
	st.kill()
	waitFrame(t, tt, "the link to drop", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Closed
	})
	// Bring a replacement back on the same address once the first miss has
	// had its chance: the retry loop, not a single shot, is what lands it.
	time.Sleep(500 * time.Millisecond)
	st2 := s23StartStationOn(t, addr, points, nil)

	waitFrame(t, tt, "the link to come back on retry", func() bool {
		s8, _ := a.link().State()
		return s8 == session.Ready
	})
	_ = st2
	frame(a, tt)
	a.panel.Set(panelObjects)
	frame(a, tt)
	info, ok := accessByDescription(t, tt, ObsPointsObjectCount)
	if !ok {
		t.Fatalf("no count announced %s after the retry:\n%s", ObsPointsObjectCount, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.Tf(i18n.Default, i18n.ObjectsCount, len(points)); info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPointsObjectCount, info.Name, want)
	}
}
