package ledger

import "testing"

func TestCeilingDropsTheOldest(t *testing.T) {
	b := New(3)
	for i := range 5 {
		b.Append(Row{Seq: uint64(i)})
	}
	got := b.Snapshot()
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	// Two rows were dropped, so the list must hold the last three in order.
	for i, want := range []uint64{2, 3, 4} {
		if got[i].Seq != want {
			t.Fatalf("row %d = %d, want %d", i, got[i].Seq, want)
		}
	}
	if b.Dropped() != 2 {
		t.Fatalf("dropped = %d, want 2", b.Dropped())
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	b := New(4)
	b.Append(Row{Seq: 1, Type: "M_SP_NA_1"})
	snap := b.Snapshot()
	snap[0].Type = "mutated"
	if got := b.Snapshot()[0].Type; got != "M_SP_NA_1" {
		t.Fatalf("store saw the mutation: %q", got)
	}
}

func TestClearKeepsTheDropCount(t *testing.T) {
	b := New(1)
	b.Append(Row{Seq: 1})
	b.Append(Row{Seq: 2})
	b.Clear()
	if b.Len() != 0 {
		t.Fatalf("len after clear = %d, want 0", b.Len())
	}
	if b.Dropped() != 1 {
		t.Fatalf("dropped after clear = %d, want 1", b.Dropped())
	}
	// The ceiling still holds after a clear: one row fits, the next one drops.
	b.Append(Row{Seq: 3})
	b.Append(Row{Seq: 4})
	if got := b.Snapshot(); len(got) != 1 || got[0].Seq != 4 {
		t.Fatalf("after clear and refill = %+v, want only Seq 4", got)
	}
}

func TestDefaultCapacity(t *testing.T) {
	if got := New(0).cap; got != DefaultCapacity {
		t.Fatalf("capacity = %d, want %d", got, DefaultCapacity)
	}
}
