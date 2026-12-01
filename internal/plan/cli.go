package plan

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

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// usage is what `iecscope run` prints when the arguments do not make a run.
const usage = "usage: iecscope run [-l level] [-s path] [-o path] plan.yaml"

// Command is `iecscope run`: it reads the flags, loads the plan and executes it
// headlessly, returning the process exit code. Nothing on this path imports the
// window runtime, so it runs with no display and CI is its normal caller.
func Command(ctx context.Context, args []string, out io.Writer) int {
	fs := flag.NewFlagSet("iecscope run", flag.ContinueOnError)
	// The flag package writes its own error and usage; both are printed below in
	// the form the rest of the command uses, so its copy is discarded.
	fs.SetOutput(io.Discard)
	level := fs.String("l", "", "log level: debug, info, warn or error")
	save := fs.String("s", "", "write the run log to this file")
	recall := fs.String("o", "", "print this saved log before running")
	fs.Usage = func() { _, _ = fmt.Fprintln(out, usage) }

	path, err := parseArgs(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.Usage()
			return ExitOK
		}
		_, _ = fmt.Fprintf(out, "iecscope: %v\n%s\n", err, usage)
		return ExitUsage
	}

	// A saved log is meant to hold the run, so -s raises the default level to
	// info; without it the log is only there for what -l asks for, and a clean
	// run stays quiet.
	want := slog.LevelWarn
	if *save != "" {
		want = slog.LevelInfo
	}
	if *level != "" {
		if want, err = parseLevel(*level); err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n%s\n", err, usage)
			return ExitUsage
		}
	}

	logOut, closeLog, err := openLog(*save)
	if err != nil {
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return ExitUsage
	}
	defer closeLog()
	logger := slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{Level: want}))

	// -o prints the log of a previous run before this one starts, which is what
	// lets a failure be read next to the session that caused it.
	if *recall != "" {
		if err := printSaved(out, *recall); err != nil {
			_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
			return ExitUsage
		}
	}

	p, err := Load(path)
	if err != nil {
		logger.Error("plan load", "path", path, "error", err)
		_, _ = fmt.Fprintf(out, "iecscope: %v\n", err)
		return ExitUsage
	}
	logger.Info("plan start", "path", path, "name", p.Name, "steps", p.Len())

	// The session is the one the window builds, minus the window: a ledger, the
	// 104 defaults, and no frame hook.
	sess := session.New(ledger.New(ledger.DefaultCapacity))
	sess.SetParams(session.DefaultParams())
	defer func() { _ = sess.Disconnect(context.WithoutCancel(ctx)) }()

	return New(Options{Session: sess, Out: out, Logger: logger}).Run(ctx, p).Code
}

// parseArgs reads the run flags and the one plan path they act on. The flag
// package stops at the first argument that is not a flag, so `run plan.yaml -l
// debug` would leave -l unread; a second pass over what follows the path keeps
// both orders working.
func parseArgs(fs *flag.FlagSet, args []string) (string, error) {
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	if fs.NArg() == 0 {
		return "", errors.New("no plan file")
	}
	path := fs.Arg(0)
	if fs.NArg() > 1 {
		if err := fs.Parse(fs.Args()[1:]); err != nil {
			return "", err
		}
		if fs.NArg() > 0 {
			return "", fmt.Errorf("one plan at a time: %q", fs.Arg(0))
		}
	}
	return path, nil
}

// parseLevel reads the -l argument.
func parseLevel(text string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("-l %q: a level is debug, info, warn or error", text)
	}
}

// openLog returns where the run log goes: stderr, or the -s file with its parent
// created the way the patrol creates its own. The returned function is never nil
// and closes a file only when one was opened.
func openLog(path string) (io.Writer, func(), error) {
	if path == "" {
		return os.Stderr, func() {}, nil
	}
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, nil, err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { _ = f.Close() }, nil
}

// printSaved copies a saved log to out, so a run can be read beside the run that
// preceded it.
func printSaved(out io.Writer, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	if _, err := out.Write(data); err != nil {
		return err
	}
	if data[len(data)-1] != '\n' {
		_, _ = fmt.Fprintln(out)
	}
	return nil
}
