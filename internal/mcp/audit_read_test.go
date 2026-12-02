package mcp

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReadAuditKeepsTheTailNewestFirst: the pane shows the tail, newest first,
// and a line the process was still writing does not hide the ones before it.
func TestReadAuditKeepsTheTailNewestFirst(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trail.jsonl")
	body := `{"at":"2026-12-02T02:00:00Z","tool":"connect","ok":true,"took_ms":800}
{"at":"2026-12-02T02:01:00Z","tool":"read_point","ok":true,"took_ms":41}
{"at":"2026-12-02T02:02:00Z","tool":"send_command","ok":false,"code":"control_disabled"}
{"at":"2026-12-02T02:03:00Z","tool":"awa`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	got, err := ReadAudit(path, 2)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("read %d lines, want the last 2", len(got))
	}
	if got[0].Tool != "send_command" || got[1].Tool != "read_point" {
		t.Fatalf("order = %q, %q; want newest first", got[0].Tool, got[1].Tool)
	}
	if got[0].OK || got[0].Code != CodeControlDisabled {
		t.Errorf("the refused call lost its code: %+v", got[0])
	}
}

// TestReadAuditWithoutAFileIsEmpty: a window whose endpoint never started says
// it has no trail; it is not an error.
func TestReadAuditWithoutAFileIsEmpty(t *testing.T) {
	got, err := ReadAudit(filepath.Join(t.TempDir(), "missing.jsonl"), 10)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("read %d lines from no file", len(got))
	}
}

// TestRuntimeWritesTheTrail: the endpoint the settings panel starts must audit
// its calls, because the log pane reads nothing otherwise.
func TestRuntimeWritesTheTrail(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trail.jsonl")
	rt, err := StartRuntime(RuntimeOptions{
		Addr: "127.0.0.1:0", Token: "test-token", AuditPath: path,
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	defer rt.Stop()
	if rt.AuditPath() != path {
		t.Fatalf("audit path = %q, want %q", rt.AuditPath(), path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the trail was not opened: %v", err)
	}
}
