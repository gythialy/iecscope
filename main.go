// Command iecscope is a cross-platform IEC 60870-5-101/104 test client.
// It is a desktop app: the protocol work lives in g60870 and this repository
// only adds the session wiring and the window.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gythialy/g60870/profile"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// version is the build version, set with -ldflags at release time.
var version = "0.1.0"

func main() { os.Exit(run(os.Args[1:], os.Stdout)) }

func run(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("iecscope", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:2404", "104 outstation address, host:port")
	ca := fs.Int("ca", 1, "common address of the outstation")
	connect := fs.Bool("connect", false, "connect as soon as the window opens")
	showVersion := fs.Bool("version", false, "print the version and exit")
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

	params := session.DefaultParams()
	params.Addr = *addr
	params.CA = uint16(*ca)
	params.Profile = profile.IEC104

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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

	opts := windowOptions{
		Params:      params,
		Sets:        sets,
		AutoConnect: *connect,
		ConnectWait: 5 * time.Second,
	}
	if err := runWindow(ctx, rows, sess, opts); err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return 1
	}
	return 0
}
