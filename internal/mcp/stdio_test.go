package mcp_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestStdioCarriesNothingButProtocol is F11.1's contract measured on the real
// binary: every stdout line parses as JSON-RPC, and the diagnostics are on
// stderr where a client never reads them.
//
// It builds the command rather than calling it, because the thing under test is
// the process boundary: a log line printed by a package-level init or a flag
// default would pass an in-process test and break every real client.
func TestStdioCarriesNothingButProtocol(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("root: %v", err)
	}
	bin := filepath.Join(t.TempDir(), "iecscope")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	cmd := exec.Command(bin, "mcp", "--no-audit")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout: %v", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()

	lines := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"session_status","arguments":{}}}`,
	}
	for _, line := range lines {
		if _, err := io.WriteString(stdin, line+"\n"); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	// Hold stdin open long enough for the answers to be written; closing it is
	// the shutdown signal, and shutdown wins the race against pending replies.
	time.Sleep(1500 * time.Millisecond)
	_ = stdin.Close()

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 4<<20)
	seen := 0
	for scanner.Scan() {
		seen++
		var v map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &v); err != nil {
			t.Fatalf("stdout line %d is not JSON: %v: %s", seen, err, scanner.Text())
		}
		if v["jsonrpc"] != "2.0" {
			t.Fatalf("stdout line %d is not JSON-RPC: %s", seen, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	// Wait before reading stderr: exec copies it on its own goroutine, and
	// reading the Buffer while that goroutine still writes is a data race the
	// race detector reports on a slower machine. Wait also reaps the process,
	// which is what the deferred Kill would otherwise need to handle.
	waitErr := cmd.Wait()
	errText := stderr.String()
	if seen < 3 {
		t.Fatalf("got %d responses, want at least 3 (stderr: %s)", seen, errText)
	}
	if errText == "" {
		t.Error("the server wrote no diagnostics at all, so the log path is untested")
	}
	if waitErr != nil {
		t.Fatalf("exit: %v\nstderr: %s", waitErr, errText)
	}
}
