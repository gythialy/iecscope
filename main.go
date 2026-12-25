// Command iecscope is a cross-platform IEC 60870-5-101/104 test client.
// It is a desktop app: the protocol work lives in g60870 and this repository
// only adds the session wiring and the window. Two modes are headless, because
// what an unattended run needs is an exit code rather than a screen: the patrol
// of F10.2, and `iecscope run plan.yaml`, the test plan of F8.1/F8.2.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/mcp"
	"github.com/gythialy/iecscope/internal/plan"
	"github.com/gythialy/iecscope/internal/session"
	"github.com/gythialy/iecscope/internal/sim"
)

// version is the build version, set with -ldflags at release time.
var version = "0.1.0"

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }

// patrolOptions is the headless patrol's half of the command line. It is read
// before the window is considered: a patrol run never opens one.
type patrolOptions struct {
	enabled bool
	log     string
	period  time.Duration
	rounds  int
	expect  string
	timeout time.Duration
}

func run(args []string, out io.Writer) int {
	// The one subcommand this command has. It is read before the window's flags
	// so that a plan never has to share their namespace, and it never reaches
	// the window path below.
	if len(args) > 0 && args[0] == "run" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return plan.Command(ctx, args[1:], out)
	}
	// The MCP server of F11.1: a windowless mode whose stdout is the protocol,
	// so it takes no writer from here and writes its diagnostics to stderr.
	if len(args) > 0 && args[0] == "mcp" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return mcp.Command(ctx, args[1:], version)
	}

	fs := flag.NewFlagSet("iecscope", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:2404", "104 outstation address, host:port")
	ca := fs.Int("ca", 1, "common address of the outstation")
	connect := fs.Bool("connect", false, "connect as soon as the window opens")
	showVersion := fs.Bool("version", false, "print the version and exit")
	mcpHTTP := fs.String("mcp-http", "", "serve the window's session over MCP HTTP on this address, e.g. 127.0.0.1:7700")
	mcpToken := fs.String("mcp-token-file", "", "file holding the bearer token -mcp-http requires")
	mcpControl := fs.Bool("mcp-allow-control", false, "let MCP callers send to the station this window is connected to")
	mcpRemote := fs.Bool("mcp-allow-remote", false, "permit a non-loopback -mcp-http bind")

	var patrol patrolOptions
	fs.BoolVar(&patrol.enabled, "patrol", false, "run a headless patrol of -addr and exit")
	fs.StringVar(&patrol.log, "patrol-log", "", "patrol log path; empty writes next to the parameter sets")
	fs.DurationVar(&patrol.period, "patrol-period", sim.DefaultPeriod, "how long each patrol round watches")
	fs.IntVar(&patrol.rounds, "patrol-rounds", 0, "patrol rounds; 0 runs until interrupted")
	fs.StringVar(&patrol.expect, "patrol-expect", "", "comma-separated IOAs the interrogation must answer")
	fs.DurationVar(&patrol.timeout, "patrol-timeout", sim.DefaultPatrolTimeout, "bound on one patrol request")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		_, _ = fmt.Fprintf(out, "iecscope %s\n", version)
		return 0
	}
	if *ca < 1 || *ca > 65535 {
		_, _ = fmt.Fprintf(out, "iecscope: -ca %d: a common address is 1..65535\n", *ca)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if patrol.enabled {
		return runPatrol(ctx, out, *addr, uint16(*ca), patrol)
	}

	params := session.DefaultParams()
	params.Addr = *addr
	params.CA = uint16(*ca)
	params.Profile = profile.IEC104

	rows := ledger.New(ledger.DefaultCapacity)
	sess := session.New(rows)
	sess.SetParams(params)

	dir, err := config.DefaultDir()
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}
	sets, err := config.Open(dir)
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}

	if *mcpHTTP != "" {
		token, err := mcp.ReadToken(*mcpToken)
		if err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
			return 2
		}
		wd, err := os.Getwd()
		if err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
			return 1
		}
		app := mcp.NewApp(mcp.Options{
			Control:   *mcpControl,
			Workspace: wd,
			Session:   sess,
			Ledger:    rows,
			Logger:    slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})),
		})
		defer app.Close(context.WithoutCancel(ctx))
		addr, err := mcp.HTTPOptions{Addr: *mcpHTTP, Token: token, AllowRemote: *mcpRemote}.Start(ctx, mcp.NewServer(app, version, nil))
		if err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(out, "iecscope: MCP attached to this session on http://%s/mcp\n", addr)
	}

	opts := windowOptions{
		Params:      params,
		Sets:        sets,
		AutoConnect: *connect,
		ConnectWait: 5 * time.Second,
		// The data root is the app's own directory: the parameter sets live in
		// its sets/ subdirectory, and each instance gets an inst-N beside them.
		DataRoot: filepath.Dir(dir),
	}
	if err := runWindow(ctx, rows, sess, opts); err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}
	return 0
}

// runPatrol runs the headless patrol and returns its exit code: 0 clean, 1 the
// link never came up, 2 points missing after interrogation.
func runPatrol(ctx context.Context, out io.Writer, addr string, ca uint16, p patrolOptions) int {
	expect, err := parseIOAs(p.expect)
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: -patrol-expect: %v\n", err)
		return 2
	}

	path := p.log
	if path == "" {
		dir, err := config.DefaultDir()
		if err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
			return 1
		}
		path = filepath.Join(filepath.Dir(dir),
			fmt.Sprintf("patrol-%s.log", time.Now().Format("20060102-150405")))
	}
	f, err := createLogFile(path)
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}
	defer func() { _ = f.Close() }()

	report, err := sim.Patrol(ctx, sim.PatrolOptions{
		Addr:       addr,
		CA:         ca,
		Profile:    profile.IEC104,
		Timeout:    p.timeout,
		Period:     p.period,
		Iterations: p.rounds,
		Expect:     expect,
		Log:        f,
	})
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "iecscope: 巡检 %s · %s · 日志 %s\n", addr, report, path)
	return report.Code
}

// parseIOAs reads the comma-separated address list of -patrol-expect. An empty
// list checks only that the interrogation completes.
func parseIOAs(text string) ([]uint32, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}
	parts := strings.Split(text, ",")
	out := make([]uint32, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("%q 不是地址", part)
		}
		out = append(out, uint32(n))
	}
	return out, nil
}

// createLogFile creates the patrol log, remembering that a patrol is often the
// only writer a directory gets: the parent has to exist first.
func createLogFile(path string) (*os.File, error) {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	return os.Create(path)
}
