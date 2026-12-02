package mcp

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The exit codes of `iecscope mcp`. They describe the process, not a call: a
// tool that fails is a result over stdout and leaves the process running.
const (
	// ExitOK is a clean end: the client closed stdin, or the context ended.
	ExitOK = 0
	// ExitFailed is a server that stopped on an error it could not attribute to
	// a single call.
	ExitFailed = 1
	// ExitUsage is a bad flag or a workspace that is not a directory. Nothing
	// was served.
	ExitUsage = 2
)

// maxAuditBytes rotates the trail once it would pass this size. A long-running
// server must not grow one file without bound.
const maxAuditBytes = 5 << 20

// Command runs the server on stdio until the client closes it, or on HTTP when
// --http is given. Diagnostics go to stderr because stdout carries the protocol
// and not one byte of anything else.
func Command(ctx context.Context, args []string, version string) int {
	fs := flag.NewFlagSet("iecscope mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var opts Options
	var (
		auditPath   string
		noAudit     bool
		httpAddr    string
		tokenFile   string
		allowRemote bool
	)
	fs.BoolVar(&opts.Control, "allow-control", false, "allow the tools that transmit to the station; without it the server is read-only")
	fs.StringVar(&opts.Workspace, "workspace", "", "root a plan or file path must stay under; default is the working directory")
	fs.StringVar(&auditPath, "audit", "", "audit trail path; default the iecscope configuration directory")
	fs.BoolVar(&noAudit, "no-audit", false, "write no audit trail")
	fs.StringVar(&httpAddr, "http", "", "serve streamable HTTP on this address instead of stdio, e.g. 127.0.0.1:7700")
	fs.StringVar(&tokenFile, "token-file", "", "file holding the bearer token --http requires")
	fs.BoolVar(&allowRemote, "allow-remote", false, "permit a non-loopback --http bind")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: unexpected argument %q\n", fs.Arg(0))
		return ExitUsage
	}
	if opts.Workspace == "" {
		wd, err := os.Getwd()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: %v\n", err)
			return ExitUsage
		}
		opts.Workspace = wd
	}
	if info, err := os.Stat(opts.Workspace); err != nil || !info.IsDir() {
		_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: workspace %q is not a directory\n", opts.Workspace)
		return ExitUsage
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	opts.Logger = logger

	audit, closeAudit, err := openAudit(auditPath, noAudit)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: %v\n", err)
		return ExitUsage
	}
	defer closeAudit()
	opts.Audit = audit

	app := NewApp(opts)
	defer app.Close(context.WithoutCancel(ctx))
	srv := NewServer(app, version, logger)

	if httpAddr != "" {
		token, err := ReadToken(tokenFile)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: %v\n", err)
			return ExitUsage
		}
		transport := HTTPOptions{Addr: httpAddr, Token: token, AllowRemote: allowRemote}
		addr, err := transport.Start(ctx, srv)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "iecscope mcp: %v\n", err)
			return ExitFailed
		}
		logger.Info("iecscope mcp: serving on HTTP", "addr", addr, "control", opts.Control)
		<-ctx.Done()
		return ExitOK
	}

	logger.Info("iecscope mcp: serving on stdio", "control", opts.Control, "workspace", opts.Workspace)
	if err := srv.Run(ctx, &mcpsdk.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("iecscope mcp: server stopped", "error", err)
		return ExitFailed
	}
	return ExitOK
}

// openAudit opens the trail and rotates it when it has grown past the ceiling.
// An unwritable path is a startup failure: a server that cannot audit must say
// so instead of running unaudited.
func openAudit(path string, disabled bool) (io.Writer, func(), error) {
	if disabled {
		return nil, func() {}, nil
	}
	if strings.TrimSpace(path) == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return nil, func() {}, fmt.Errorf("the audit path cannot be resolved: %w", err)
		}
		path = filepath.Join(dir, "iecscope", "mcp-audit.jsonl")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, func() {}, fmt.Errorf("the audit directory cannot be created: %w", err)
	}
	if info, err := os.Stat(path); err == nil && info.Size() > maxAuditBytes {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, func() {}, fmt.Errorf("the audit trail cannot be opened: %w", err)
	}
	return f, func() { _ = f.Close() }, nil
}

// ReadToken reads the bearer token a file holds.
func ReadToken(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("--http needs --token-file")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("the token file cannot be read: %w", err)
	}
	token := strings.TrimSpace(string(b))
	if token == "" {
		return "", errors.New("the token file is empty")
	}
	return token, nil
}
