package session_test

// Reconnect policy (S23.3, F1.7) at the session layer: a drop the policy did
// not ask for is re-dialled, a deliberate close is not, and a station that
// is still down is retried until it answers or the operator stops it.
//
// The far end is the loopback outstation of loopback_test.go with its
// accepted connection dropped underneath the master: the listener stays, so
// the re-dial lands on the same address the way a device that came back
// would.

import (
	"context"
	"testing"
	"time"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// TestReconnectAfterDrop is the happy path with no window in between: the
// link dies on its own, the watcher names it, the backoff passes, and the
// session is ready again on a fresh master.
func TestReconnectAfterDrop(t *testing.T) {
	ctx := t.Context()
	o := startOutstation(t, ctx)

	h := newHarness()
	h.sess.SetReconnect(true, 100*time.Millisecond, true)
	p := session.DefaultParams()
	p.Addr = o.addr
	if err := h.sess.Connect(ctx, p); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)
	if st, _ := h.sess.State(); st != session.Ready {
		t.Fatalf("state %s, want ready", st)
	}

	o.mu.Lock()
	conn := o.conn
	o.mu.Unlock()
	if conn == nil {
		t.Fatal("the outstation served no connection")
	}
	_ = conn.Close()

	h.waitFor(t, "the session to be ready again", func() bool {
		st, _ := h.sess.State()
		return st == session.Ready && h.sess.Master() != nil && h.sess.Master().Conn() != conn
	})
}

// TestManualCloseDoesNotReconnect walks the other half through Disconnect
// itself: the operator's close is never read as a drop, however long the
// backoff window runs.
func TestManualCloseDoesNotReconnect(t *testing.T) {
	ctx := t.Context()
	o := startOutstation(t, ctx)

	h := newHarness()
	h.sess.SetReconnect(true, 100*time.Millisecond, true)
	p := session.DefaultParams()
	p.Addr = o.addr
	if err := h.sess.Connect(ctx, p); err != nil {
		t.Fatalf("connect: %v", err)
	}
	o.wait(t)

	if err := h.sess.Disconnect(context.Background()); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
	// Longer than the backoff: a redial would have had its chance twice over.
	time.Sleep(400 * time.Millisecond)
	if st, _ := h.sess.State(); st == session.Ready {
		t.Fatal("a manual disconnect reconnected")
	}
	if h.sess.Master() != nil {
		t.Fatal("a manual disconnect left a master behind")
	}
}

// TestReconnectOffStaysClosed is the switch-off branch at this layer: the
// policy is off, the link drops, and nothing re-dials.
func TestReconnectOffStaysClosed(t *testing.T) {
	ctx := t.Context()
	o := startOutstation(t, ctx)

	h := newHarness()
	h.sess.SetReconnect(false, 100*time.Millisecond, true)
	p := session.DefaultParams()
	p.Addr = o.addr
	if err := h.sess.Connect(ctx, p); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)

	o.mu.Lock()
	conn := o.conn
	o.mu.Unlock()
	if conn == nil {
		t.Fatal("the outstation served no connection")
	}
	_ = conn.Close()

	h.waitFor(t, "the session to report closed", func() bool {
		st, _ := h.sess.State()
		return st == session.Closed
	})
	time.Sleep(400 * time.Millisecond)
	if st, _ := h.sess.State(); st == session.Ready {
		t.Fatal("the session reconnected with the switch off")
	}
}

// TestReplayInitOffSkipsInterrogation is the sheet switch's off branch,
// pinned at this layer: a redial with replay off starts its transfer
// without the interrogation, so the point table stays empty until somebody
// asks — the half-open state the why line warns about. A first connect with
// the same policy still runs the full sequence.
func TestReplayInitOffSkipsInterrogation(t *testing.T) {
	ctx := t.Context()
	o := startOutstation(t, ctx)

	h := newHarness()
	h.sess.SetReconnect(true, 100*time.Millisecond, false)
	p := session.DefaultParams()
	p.Addr = o.addr
	if err := h.sess.Connect(ctx, p); err != nil {
		t.Fatalf("first connect: %v", err)
	}
	t.Cleanup(func() { _ = h.sess.Disconnect(context.Background()) })
	o.wait(t)
	// The first connect replays everything however the switch stands: the
	// table is full.
	if got := h.sess.Objects().Len(); got == 0 {
		t.Fatal("the first connect skipped its interrogation: the table is empty")
	}

	// Drop the wire and let the policy redial with replay off.
	o.mu.Lock()
	conn := o.conn
	o.mu.Unlock()
	if conn == nil {
		t.Fatal("the outstation served no connection")
	}
	_ = conn.Close()
	h.waitFor(t, "the redial to come up without an interrogation", func() bool {
		st, _ := h.sess.State()
		return st == session.Ready && h.sess.Master() != nil && h.sess.Master().Conn() != conn
	})
	// Count TX interrogations now: exactly the first connect's one. A
	// replayed redial would have sent a second, and the ledger would show
	// it — the store is session-lived, so the frame count is the only
	// witness that separates the two.
	n := 0
	for _, r := range h.rows.Snapshot() {
		if r.Dir == ledger.Tx && r.Type == "C_IC_NA_1" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d TX interrogations after the replay-less redial, want exactly the first connect's one", n)
	}
	// And the table is still the first connect's: a replay would have
	// refilled it, a skip leaves it standing.
	if got := h.sess.Objects().Len(); got == 0 {
		t.Fatal("the point table is empty after the replay-less redial")
	}
}
