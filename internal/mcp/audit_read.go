package mcp

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// AuditLine is one entry of the trail as the log pane shows it. The arguments
// stay text: they were redacted when they were written, and the pane does not
// need to parse them back into anything.
type AuditLine struct {
	At       time.Time
	Tool     string
	Args     string
	OK       bool
	Code     Code
	TookMS   float64
	Endpoint string
}

// AuditPath is where a server rooted at root writes its trail. The CLI defaults
// to the same name under the user's configuration directory.
func AuditPath(root string) string { return filepath.Join(root, "mcp-audit.jsonl") }

// ReadAudit returns the last limit entries, newest first. The trail is capped
// and rotated, so scanning it whole is bounded work, and it happens only when
// the pane is opened or refreshed — never on a frame.
func ReadAudit(path string, limit int) ([]AuditLine, error) {
	if limit <= 0 {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()

	ring := make([]AuditLine, 0, limit)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var e auditEntry
		// A half-written last line is not a reason to show nothing: skip the
		// entry, keep the ones before it.
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			continue
		}
		line := AuditLine{
			At: e.At, Tool: e.Tool, Args: string(e.Args), OK: e.OK,
			Code: e.Code, TookMS: e.TookMS, Endpoint: e.Endpoint,
		}
		if len(ring) == limit {
			copy(ring, ring[1:])
			ring[limit-1] = line
			continue
		}
		ring = append(ring, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(ring)-1; i < j; i, j = i+1, j-1 {
		ring[i], ring[j] = ring[j], ring[i]
	}
	return ring, nil
}
