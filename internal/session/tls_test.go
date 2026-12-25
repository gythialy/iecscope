// TLS acceptance for issue #13 (F1.2): an in-process 104 outstation behind a
// real TLS listener, a certificate generated in the test process, and the app's
// own session as the client. Nothing here reaches the network: the listener
// binds 127.0.0.1 port 0.
package session_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// testCert is a throwaway certificate: the key is generated here, lives in
// memory and is never written anywhere but a temporary directory.
type testCert struct {
	cert    tls.Certificate
	pemPath string
}

// newTestCert generates a self-signed certificate for the given names. The same
// certificate is its own issuer, which is exactly the "self-signed outstation"
// case an operator meets on site.
func newTestCert(t *testing.T, dns []string, ips []net.IP) testCert {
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
		DNSNames:              dns,
		IPAddresses:           ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	path := filepath.Join(t.TempDir(), "ca.pem")
	body := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("write CA file: %v", err)
	}
	return testCert{
		cert:    tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf},
		pemPath: path,
	}
}

// tlsOutstation is an in-process controlled station behind a TLS listener. The
// listener address is read back before anything dials it, so parallel runs
// cannot collide.
type tlsOutstation struct {
	addr  string
	ready chan error

	mu   sync.Mutex
	conn *apci.Conn
	st   *sdk.Outstation
	wg   sync.WaitGroup
}

// startTLSOutstation brings a 104 outstation up on an ephemeral loopback port,
// accepting TLS sessions with the given certificate.
func startTLSOutstation(t *testing.T, ctx context.Context, cert tls.Certificate) *tlsOutstation {
	t.Helper()
	o := &tlsOutstation{ready: make(chan error, 1)}

	serveCtx, cancel := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort(loopbackHost, "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  fields(),
		Logger:  quiet(),
		TLS:     &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
	}, func(c *apci.Conn) {
		o.wg.Add(1)
		defer o.wg.Done()
		o.serve(serveCtx, c)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen with TLS on %s port 0: %v", loopbackHost, err)
	}
	o.addr = ln.Addr().String()

	t.Cleanup(func() {
		cancel()
		_ = ln.Close()
		o.wg.Wait()
	})
	return o
}

// serve wires one accepted TLS session to an outstation.
func (o *tlsOutstation) serve(ctx context.Context, c *apci.Conn) {
	st, err := sdk.NewOutstation(c, sdk.OutstationOptions{
		CA:      testCA,
		Profile: profile.IEC104,
		Fields:  fields(),
		Logger:  quiet(),
		Points:  []station.Point{{IOA: ioaSwitch, Kind: station.KindSingle, Value: &iec.SinglePoint{IOA: ioaSwitch, Val: true}, Group: 1}},
	})
	if err != nil {
		_ = c.Close()
		o.report(err)
		return
	}
	o.mu.Lock()
	o.conn, o.st = c, st
	o.mu.Unlock()
	if err := st.Start(ctx); err != nil {
		_ = c.Close()
		o.report(err)
		return
	}
	o.report(nil)
	<-ctx.Done()
	_ = st.Close()
}

func (o *tlsOutstation) report(err error) {
	select {
	case o.ready <- err:
	default:
	}
}

// wait blocks until the accepted session configured its outstation.
func (o *tlsOutstation) wait(t *testing.T) {
	t.Helper()
	select {
	case err := <-o.ready:
		if err != nil {
			t.Fatalf("serving TLS session on %s: %v", o.addr, err)
		}
	case <-time.After(settleTimeout):
		t.Fatalf("no TLS session was served on %s within %s", o.addr, settleTimeout)
	}
}

// tlsParams is the connect form's TLS section as the panel would build it.
func tlsParams(addr string, s session.TLSSettings) session.Params {
	p := session.DefaultParams()
	p.Addr = addr
	p.Carrier = session.Carrier{Kind: session.CarrierTLS, TLS: s}
	return p
}

// TestSelfSignedCertificateAgainstTheConfiguredCA connects to an outstation
// whose certificate no public root signs. The CA file in the form is the only
// reason the handshake is allowed to finish, so a successful interrogation is
// evidence the CA file was really used.
func TestSelfSignedCertificateAgainstTheConfiguredCA(t *testing.T) {
	ctx := t.Context()
	material := newTestCert(t, []string{"localhost"}, []net.IP{net.ParseIP(loopbackHost)})
	o := startTLSOutstation(t, ctx, material.cert)

	h := newHarness()
	params := tlsParams(o.addr, session.TLSSettings{CAFile: material.pemPath, ServerName: loopbackHost})
	if err := h.sess.Connect(ctx, params); err != nil {
		t.Fatalf("connect over TLS with the CA configured: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)

	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
	if took, err := h.sess.Interrogate(ctx); err != nil {
		t.Fatalf("interrogation over TLS: %v", err)
	} else if took <= 0 {
		t.Fatalf("interrogation reported %s", took)
	}

	// The ledger proves the octets crossed the TLS session and were decoded.
	h.waitFor(t, "the interrogation answer in the ledger", func() bool {
		for _, f := range h.snapshot(t) {
			if f.row.Dir == ledger.Rx && f.asdu != nil && f.asdu.Type == iec.MSPNA1 {
				return true
			}
		}
		return false
	})
}

// TestHostnameMismatchIsRefusedWithTheReason is F1.2's non-happy path: the
// certificate is trusted but was not issued for the name we dialled. The session
// must refuse, and the reason must name the name rather than repeat a dial
// error.
func TestHostnameMismatchIsRefusedWithTheReason(t *testing.T) {
	ctx := t.Context()
	// The certificate names a host this test never dials: no IP SAN at all.
	material := newTestCert(t, []string{"outstation.example"}, nil)
	o := startTLSOutstation(t, ctx, material.cert)

	h := newHarness()
	params := tlsParams(o.addr, session.TLSSettings{CAFile: material.pemPath, ServerName: loopbackHost})
	err := h.sess.Connect(ctx, params)
	if err == nil {
		_ = h.sess.Disconnect(context.Background())
		t.Fatalf("connecting to %s with a certificate issued for outstation.example was accepted", o.addr)
	}

	var host x509.HostnameError
	if !errors.As(err, &host) {
		t.Fatalf("error %v does not carry the x509 hostname decision", err)
	}
	for _, want := range []string{"主机名", loopbackHost, "outstation.example"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not mention %q", err.Error(), want)
		}
	}
	if state, reason := h.sess.State(); state != session.Closed || reason == "" {
		t.Fatalf("state %s (%q), want closed with the reason named", state, reason)
	}
}

// TestSkipVerifyConnectsAndSaysSo covers the other half of the form's verify
// switch: verification off must still be a decision the operator can see, so
// the settings render a warning line.
func TestSkipVerifyConnectsAndSaysSo(t *testing.T) {
	ctx := t.Context()
	material := newTestCert(t, []string{"outstation.example"}, nil)
	o := startTLSOutstation(t, ctx, material.cert)

	settings := session.TLSSettings{ServerName: loopbackHost, SkipVerify: true}
	if settings.Warning() == "" {
		t.Fatalf("skip-verify settings print no warning")
	}
	if !strings.Contains(settings.Warning(), "跳过") {
		t.Fatalf("warning %q does not say verification was skipped", settings.Warning())
	}

	h := newHarness()
	if err := h.sess.Connect(ctx, tlsParams(o.addr, settings)); err != nil {
		t.Fatalf("connect with verification skipped: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)
	if state, reason := h.sess.State(); state != session.Ready {
		t.Fatalf("state %s (%s), want ready", state, reason)
	}
}

// TestTLSSettingsRefuseHalfAClientCertificate is the form's own guard: half a
// key pair would start a session whose client authentication cannot work.
func TestTLSSettingsRefuseHalfAClientCertificate(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "client.pem")
	if err := os.WriteFile(certPath, []byte("not a certificate"), 0o600); err != nil {
		t.Fatalf("write client certificate: %v", err)
	}
	_, err := session.TLSSettings{CertFile: certPath}.Config()
	if err == nil {
		t.Fatalf("a client certificate without its key was accepted")
	}
	if !strings.Contains(err.Error(), "成对") {
		t.Fatalf("error %q does not say the pair is required", err)
	}

	missing := filepath.Join(dir, "absent.pem")
	if _, err := (session.TLSSettings{CAFile: missing}).Config(); err == nil {
		t.Fatalf("a CA file that does not exist was accepted")
	}

	// Skipping the peer's check must not skip our own certificate either:
	// half a pair is still refused with verification off.
	if _, err := (session.TLSSettings{SkipVerify: true, CertFile: certPath}).Config(); err == nil {
		t.Fatalf("half a client certificate was accepted with verification skipped")
	}

	// And a whole pair still lands in the config with verification off: the
	// skip drops the peer's check, never our identity.
	material := newTestCert(t, []string{"localhost"}, []net.IP{net.ParseIP(loopbackHost)})
	keyPath := filepath.Join(dir, "client-key.pem")
	keyDER, err := x509.MarshalECPrivateKey(material.cert.PrivateKey.(*ecdsa.PrivateKey))
	if err != nil {
		t.Fatalf("marshal client key: %v", err)
	}
	keyBody := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(keyPath, keyBody, 0o600); err != nil {
		t.Fatalf("write client key: %v", err)
	}
	cfg, err := (session.TLSSettings{SkipVerify: true, CertFile: material.pemPath, KeyFile: keyPath}).Config()
	if err != nil {
		t.Fatalf("a whole pair with verification skipped: %v", err)
	}
	if !cfg.InsecureSkipVerify {
		t.Fatal("verification was not skipped")
	}
	if len(cfg.Certificates) != 1 {
		t.Fatalf("the client certificate was dropped with verification skipped: %d pair(s)", len(cfg.Certificates))
	}
}
