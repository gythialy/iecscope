package mcp

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ErrRemoteBind is the refusal of a non-loopback bind. The endpoint speaks
// plain HTTP, so a remote agent's bearer token would cross the network in the
// clear; AllowRemote is the caller saying it accepts that.
var ErrRemoteBind = errors.New("mcp: refusing a non-loopback bind without TLS")

// HTTPOptions is the streamable-HTTP transport of F11.12. A token is required:
// an endpoint that can touch a station must not be open to whoever finds the
// port.
type HTTPOptions struct {
	// Addr is the listen address. An empty host binds loopback.
	Addr string
	// Token is the bearer token every request must carry.
	Token string
	// AllowRemote permits a non-loopback bind. It is off by default because a
	// station tester on a laptop is not a public service.
	AllowRemote bool
}

// Start serves the MCP endpoint and returns the address the kernel bound.
// Cancelling ctx stops it.
func (o HTTPOptions) Start(ctx context.Context, srv *mcpsdk.Server) (string, error) {
	if srv == nil {
		return "", errors.New("mcp: http transport needs a server")
	}
	if strings.TrimSpace(o.Token) == "" {
		return "", errors.New("mcp: http transport needs a token")
	}
	addr := o.Addr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", err
	}
	if host == "" {
		host = "127.0.0.1"
	}
	if !loopback(host) && !o.AllowRemote {
		return "", fmt.Errorf("%w (%s); pass --allow-remote to mean it", ErrRemoteBind, host)
	}

	handler := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return srv }, nil)
	mux := http.NewServeMux()
	mux.Handle("/mcp", bearer(handler, o.Token))

	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return "", err
	}
	httpSrv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdown)
	}()
	go func() { _ = httpSrv.Serve(ln) }()
	return ln.Addr().String(), nil
}

// bearer rejects a request without the token before it reaches the protocol,
// so an unauthenticated caller learns nothing about the session.
func bearer(next http.Handler, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		got, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="iecscope"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
