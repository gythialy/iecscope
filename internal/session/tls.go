package session

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gythialy/g60870/apci"
)

// TLSSettings is the connect panel's TLS section: the name the peer has to
// prove, the anchors it is verified against, and an optional client
// certificate. It is a value the form fills and Connect hands to the 104
// session, so the transport decision never leaks into the panel.
type TLSSettings struct {
	// ServerName is the name the peer certificate must carry and the name the
	// handshake sends as SNI. Empty uses the host of the dialled address,
	// which is what tls.Dial does.
	ServerName string
	// CAFile is a PEM bundle the peer is verified against. Empty means the
	// system roots only, so a self-signed outstation needs this field.
	CAFile string
	// CertFile and KeyFile are a client certificate and its private key. They
	// are given together or not at all.
	CertFile string
	KeyFile  string
	// SkipVerify turns verification off. It is a laboratory setting: a peer
	// cannot be identified, so Warning says so and the panel prints it.
	SkipVerify bool
}

// Warning is the line the connect panel prints for a session that does not
// verify its peer. It is empty when verification is on, so a caller can render
// it unconditionally.
func (t TLSSettings) Warning() string {
	if !t.SkipVerify {
		return ""
	}
	return "已跳过证书校验：对端身份未经确认，仅用于自签或实验室环境"
}

// Config builds the client configuration. Empty optional fields stay empty,
// which is what lets the caller tell "no CA file" from "a CA file that failed
// to load": the second one is an error here, never a silently weaker session.
func (t TLSSettings) Config() (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: t.ServerName}
	if t.SkipVerify {
		// The name still travels as SNI; only the check is skipped. A client
		// certificate is still loaded below: skipping the peer's check must
		// not silently drop our own identity.
		cfg.InsecureSkipVerify = true
	} else if t.CAFile != "" {
		pool, err := loadCA(t.CAFile)
		if err != nil {
			return nil, err
		}
		cfg.RootCAs = pool
	}
	if (t.CertFile == "") != (t.KeyFile == "") {
		return nil, errors.New("TLS 客户端证书与私钥必须成对填写")
	}
	if t.CertFile != "" {
		pair, err := tls.LoadX509KeyPair(t.CertFile, t.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("读取客户端证书 %s: %w", t.CertFile, err)
		}
		cfg.Certificates = []tls.Certificate{pair}
	}
	return cfg, nil
}

// loadCA reads a PEM bundle on top of the system roots. A bundle with no
// certificate in it is refused: an empty pool would verify nothing, which is
// the failure mode a CA file exists to prevent.
func loadCA(path string) (*x509.CertPool, error) {
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 CA 文件 %s: %w", path, err)
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("CA 文件 %s 里没有 PEM 证书", path)
	}
	return pool, nil
}

// dialer is the hook sdk.MasterOptions takes. apci.Dial does the handshake when
// Options.TLS is set, so the 104 session never starts on a session whose peer
// was not identified.
func (t TLSSettings) dialer() (func(context.Context, string, apci.Options) (*apci.Conn, error), error) {
	cfg, err := t.Config()
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, addr string, o apci.Options) (*apci.Conn, error) {
		o.TLS = cfg
		c, err := apci.Dial(ctx, addr, o)
		if err != nil {
			return nil, tlsFailure(err, cfg)
		}
		return c, nil
	}, nil
}

// tlsFailure names the verification decision that refused the session. An
// operator reading the connection bar has to see "the name is wrong" or "the
// issuer is not trusted", not the bare transport error the handshake returned:
// a hostname mismatch and an unreachable peer look identical otherwise.
func tlsFailure(err error, cfg *tls.Config) error {
	var host x509.HostnameError
	if errors.As(err, &host) {
		name := host.Host
		if name == "" {
			name = cfg.ServerName
		}
		return fmt.Errorf("TLS 主机名校验失败：对端证书没有为 %q 签发（证书主题 %s，证书名称 %s）: %w",
			name, subject(host.Certificate), names(host.Certificate), err)
	}
	var unknown x509.UnknownAuthorityError
	if errors.As(err, &unknown) {
		return fmt.Errorf("TLS 证书不受信任：对端证书的签发者不在配置的 CA 中（证书主题 %s）: %w",
			subject(unknown.Cert), err)
	}
	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) {
		return fmt.Errorf("TLS 证书不可用：%s（证书主题 %s）: %w",
			certReason(invalid.Reason), subject(invalid.Cert), err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("TLS 握手超时：对端没有在限期内完成握手: %w", err)
	}
	return fmt.Errorf("TLS 握手失败：%w", err)
}

// subject renders a certificate's subject for a one-line diagnosis. The chain
// is not always available, so an unknown subject is said out loud.
func subject(c *x509.Certificate) string {
	if c == nil {
		return "未知"
	}
	if c.Subject.CommonName != "" {
		return c.Subject.CommonName
	}
	return c.Subject.String()
}

// names renders the identities a certificate does carry, so a mismatch can be
// fixed by reading the message instead of dumping the certificate. A
// certificate with no subject alternative name is the classic self-signed
// mistake, and saying so is the whole diagnosis.
func names(c *x509.Certificate) string {
	if c == nil {
		return "未知"
	}
	out := make([]string, 0, len(c.DNSNames)+len(c.IPAddresses))
	out = append(out, c.DNSNames...)
	for _, ip := range c.IPAddresses {
		out = append(out, ip.String())
	}
	if len(out) == 0 {
		return "证书没有主题备用名称（SAN），只靠 CN 不会被接受"
	}
	return strings.Join(out, ", ")
}

// certReason names the validity rule a certificate broke. InvalidReason is an
// enum whose String form is an English phrase, so the UI gets the direction in
// its own language and the detail follows.
func certReason(r x509.InvalidReason) string {
	switch r {
	case x509.Expired:
		return "证书已过期或尚未生效"
	case x509.NotAuthorizedToSign:
		return "证书无权签发下级证书"
	case x509.TooManyIntermediates:
		return "证书链过长"
	case x509.IncompatibleUsage:
		return "证书用途与本次连接不符"
	case x509.CANotAuthorizedForThisName:
		return "签发者无权为该名称签发证书"
	case x509.NameConstraintsWithoutSANs:
		return "证书缺少主题备用名称"
	default:
		return "证书校验未通过"
	}
}
