package applog_test

// The rotation is asserted on file sizes and counts, never on time: how long a
// line took to write is not what "bounded" means, and a test that waited for a
// rollover would be a test that sleeps.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gythialy/iecscope/internal/applog"
)

// line is a fixed 40-byte message, so how many lines fit one file is arithmetic
// the test can state rather than discover.
func line(i int) string { return strings.Repeat("x", 36) + "-00" + string(rune('0'+i%10)) }

func TestRotationKeepsBoundedFiles(t *testing.T) {
	dir := t.TempDir()
	// 300 bytes per file, 5 files: enough lines to roll more than once.
	const maxBytes, keep = 300, 5
	l := applog.Open(applog.Options{Dir: dir, MaxBytes: maxBytes, Keep: keep})

	for i := 0; i < 60; i++ {
		l.Write("info", line(i))
	}

	rotated, kept := l.Rotation()
	if !rotated {
		t.Fatal("60 lines in a 300-byte log did not rotate it")
	}
	if kept != keep {
		t.Fatalf("kept %d files, want the ceiling %d", kept, keep)
	}
	files := l.Files()
	if len(files) != keep {
		t.Fatalf("the directory holds %d log files (%v), want %d", len(files), files, keep)
	}
	if files[0] != filepath.Join(dir, applog.Name) {
		t.Fatalf("the current file is %q, want %q first", files[0], applog.Name)
	}
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		// A file may pass the ceiling by one line: a line is never split.
		if info.Size() > maxBytes+80 {
			t.Errorf("%s is %d bytes, past the %d ceiling plus one line", filepath.Base(path), info.Size(), maxBytes)
		}
	}
}

func TestErrorIsKeptEvenWithoutADirectory(t *testing.T) {
	// A window with no configuration directory has nowhere to write, and the
	// contract says it runs anyway and can still say what went wrong.
	l := applog.Open(applog.Options{})
	l.Error("protocol error: COT 47 undefined IOA")
	if got := l.LastError(); got != "protocol error: COT 47 undefined IOA" {
		t.Fatalf("LastError = %q", got)
	}
	if got := l.Path(); got != "" {
		t.Fatalf("a log with no directory names %q", got)
	}
	if rotated, kept := l.Rotation(); rotated || kept != 0 {
		t.Fatalf("an in-memory log reports rotation %v/%d", rotated, kept)
	}
}

func TestUnwritableDirectoryIsReportedNotFatal(t *testing.T) {
	dir := t.TempDir()
	// A file where the directory should be: creating the log directory under
	// it fails, and the log must say so rather than take the app down.
	blocked := filepath.Join(dir, "logs")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0o600); err != nil {
		t.Fatalf("set up: %v", err)
	}
	l := applog.Open(applog.Options{Dir: blocked, MaxBytes: 100, Keep: 2})
	l.Error("a refusal")
	if l.WriteErr() == "" {
		t.Fatal("writing under a file reported no error")
	}
	if got := l.LastError(); got != "a refusal" {
		t.Fatalf("the error line was lost: %q", got)
	}
}
