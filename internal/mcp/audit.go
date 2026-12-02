package mcp

import (
	"encoding/json"
	"io"
	"strings"
	"sync"
	"time"
)

// auditEntry is one line of the audit trail: what was called, with which
// arguments, and what it answered. The arguments are redacted before they are
// written, because a caller may put a token in a future tool and the trail must
// not become the leak.
type auditEntry struct {
	At       time.Time       `json:"at"`
	Tool     string          `json:"tool"`
	Args     json.RawMessage `json:"arguments,omitempty"`
	OK       bool            `json:"ok"`
	Code     Code            `json:"code,omitempty"`
	TookMS   float64         `json:"took_ms"`
	Endpoint string          `json:"endpoint,omitempty"`
}

// auditor writes one JSON object per line. It is nil-safe at the call sites:
// a server started without --audit simply has none.
type auditor struct {
	mu  sync.Mutex
	enc *json.Encoder
}

func newAuditor(w io.Writer) *auditor {
	return &auditor{enc: json.NewEncoder(w)}
}

func (l *auditor) record(e auditEntry) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_ = l.enc.Encode(e) // the writer is the caller's; a broken one must not fail a call
}

// redactedKeys are the argument names whose values never reach the trail.
var redactedKeys = []string{"token", "secret", "password", "credential", "authorization", "key"}

// redactArgs replaces anything that could be a credential and truncates a long
// value, so one call cannot fill the file.
func redactArgs(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return json.RawMessage(`"<unparseable>"`)
	}
	out, err := json.Marshal(redactValue(v, ""))
	if err != nil {
		return json.RawMessage(`"<unparseable>"`)
	}
	return out
}

func redactValue(v any, key string) any {
	if isSecret(key) {
		return "<redacted>"
	}
	switch t := v.(type) {
	case map[string]any:
		for k, sub := range t {
			t[k] = redactValue(sub, k)
		}
		return t
	case []any:
		for i, sub := range t {
			t[i] = redactValue(sub, key)
		}
		return t
	case string:
		if len(t) > 256 {
			return t[:256] + "…"
		}
		return t
	}
	return v
}

func isSecret(key string) bool {
	lower := strings.ToLower(key)
	for _, k := range redactedKeys {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}
