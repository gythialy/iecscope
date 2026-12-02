package ledger_test

import (
	"testing"
	"time"

	"github.com/gythialy/iecscope/internal/ledger"
)

// TestSinceReturnsOnlyTheNewerRows is the cursor the waiter relies on: the ring
// is ordered, so a follower asks for what is above its last sequence.
func TestSinceReturnsOnlyTheNewerRows(t *testing.T) {
	b := ledger.New(8)
	for seq := uint64(1); seq <= 5; seq++ {
		b.Append(ledger.Row{Seq: seq, At: time.Now()})
	}

	got := b.Since(2)
	if len(got) != 3 {
		t.Fatalf("Since(2) = %d rows, want 3", len(got))
	}
	for i, r := range got {
		if want := uint64(i + 3); r.Seq != want {
			t.Fatalf("row %d has seq %d, want %d", i, r.Seq, want)
		}
	}
	if rows := b.Since(5); len(rows) != 0 {
		t.Fatalf("Since(newest) = %d rows, want none", len(rows))
	}
	if rows := b.Since(0); len(rows) != 5 {
		t.Fatalf("Since(0) = %d rows, want 5", len(rows))
	}
	if got := b.Newest(); got != 5 {
		t.Fatalf("Newest() = %d, want 5", got)
	}
}

// TestSinceSurvivesTheCeiling: an evicted row is simply not returned, and the
// caller's cursor still works because the ring stays ordered.
func TestSinceSurvivesTheCeiling(t *testing.T) {
	b := ledger.New(3)
	for seq := uint64(1); seq <= 6; seq++ {
		b.Append(ledger.Row{Seq: seq, At: time.Now()})
	}
	if got := b.Newest(); got != 6 {
		t.Fatalf("Newest() = %d, want 6", got)
	}
	got := b.Since(3)
	if len(got) != 3 || got[0].Seq != 4 {
		t.Fatalf("Since(3) = %+v, want seq 4..6", got)
	}
	if b.Newest() == 0 {
		t.Fatal("Newest() is zero after appends")
	}
}
