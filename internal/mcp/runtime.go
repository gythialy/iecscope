package mcp

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// RuntimeOptions is one endpoint the settings panel owns: its address, the token
// a caller must present, and whether it may send.
type RuntimeOptions struct {
	// Addr is host:port; the panel fixes it to loopback on 7700.
	Addr string
	// Token is the bearer token; an empty one is refused, because an endpoint
	// that can touch a station must not be open to whoever finds the port.
	Token string
	// Control allows the tools that transmit.
	Control bool
	// Workspace is the root a plan or file path must stay under.
	Workspace string
	// Version is reported as serverInfo.version.
	Version string
	// Logger receives the warnings; nil discards them.
	Logger *slog.Logger
	// AuditPath is where the trail is written. Empty disables it; a path that
	// cannot be opened is a startup failure, because a server that cannot
	// audit must not run unaudited.
	AuditPath string
}

// Runtime is a running endpoint: its own App and session, never the window's.
// The settings panel starts and stops it; nothing else owns it.
type Runtime struct {
	app     *App
	srv     *mcpsdk.Server
	cancel  context.CancelFunc
	addr    string
	audit   string
	closeFn func()
}

// StartRuntime builds a standalone endpoint. The session it serves is its own:
// an agent connects and configures through the tools, and the window's link is
// never touched.
func StartRuntime(opts RuntimeOptions) (*Runtime, error) {
	if strings.TrimSpace(opts.Token) == "" {
		return nil, errors.New("mcp: an endpoint needs a token")
	}
	version := cmp.Or(opts.Version, "dev")
	audit, closeAudit, err := openAudit(opts.AuditPath, opts.AuditPath == "")
	if err != nil {
		return nil, err
	}
	app := NewApp(Options{
		Control:   opts.Control,
		Workspace: opts.Workspace,
		Logger:    opts.Logger,
		Audit:     audit,
	})
	srv := NewServer(app, version, opts.Logger)

	ctx, cancel := context.WithCancel(context.Background())
	addr, err := HTTPOptions{Addr: opts.Addr, Token: opts.Token}.Start(ctx, srv)
	if err != nil {
		cancel()
		closeAudit()
		app.Close(context.Background())
		return nil, err
	}
	return &Runtime{
		app: app, srv: srv, cancel: cancel, addr: addr,
		audit: opts.AuditPath, closeFn: closeAudit,
	}, nil
}

// Addr is the address the kernel bound, which is the one a caller puts in its
// configuration.
func (r *Runtime) Addr() string { return r.addr }

// Clients is how many MCP sessions are attached right now.
func (r *Runtime) Clients() int {
	n := 0
	for range r.srv.Sessions() {
		n++
	}
	return n
}

// Ledger is the endpoint's own frame buffer. It is a different buffer from the
// window's, which is the whole point of the separate App: an agent's traffic
// fills this one and leaves the window's alone.
func (r *Runtime) Ledger() *ledger.Buffer { return r.app.Ledger() }

// Results is the endpoint's own command history, oldest first. Like the ledger
// it belongs to the agent's session, not the window's.
func (r *Runtime) Results() []session.Result { return r.app.Session().Results() }

// AuditPath is where this endpoint writes its trail, or "" when it has none.
// The log pane reads it after a call; the path is fixed for the endpoint's life.
func (r *Runtime) AuditPath() string { return r.audit }

// Stop closes the endpoint, the session it served and the trail it wrote. A
// client that was mid-call gets a transport error, which is the honest answer to
// the switch going off.
func (r *Runtime) Stop() {
	r.cancel()
	r.app.Close(context.Background())
	if r.closeFn != nil {
		r.closeFn()
		r.closeFn = nil
	}
}
