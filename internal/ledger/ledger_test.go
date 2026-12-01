package ledger

import (
	"slices"
	"testing"

	"github.com/gythialy/g60870/iec"
)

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

// TestFilterHidesWithoutDropping is the promise the whole bar rests on: a hidden
// row is still retained, so the true total and the drop count never depend on the
// filter, and clearing it brings every row back.
func TestFilterHidesWithoutDropping(t *testing.T) {
	b := New(8)
	for _, r := range samples(t) {
		b.Append(r)
	}
	if b.Len() != 6 || b.Visible() != 6 {
		t.Fatalf("unfiltered: len %d visible %d, want 6/6", b.Len(), b.Visible())
	}

	filter, err := Query{CA: "1"}.Compile()
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	b.SetFilter(filter)
	got := make([]uint64, 0, 4)
	for _, r := range b.Snapshot() {
		got = append(got, r.Seq)
	}
	if want := []uint64{1, 2, 6}; !slices.Equal(got, want) {
		t.Fatalf("filtered snapshot = %v, want %v", got, want)
	}
	if b.Len() != 6 {
		t.Fatalf("len under filter = %d, want the true total 6", b.Len())
	}
	if b.Visible() != 3 {
		t.Fatalf("visible = %d, want 3", b.Visible())
	}

	b.SetFilter(Filter{})
	if b.Visible() != 6 || len(b.Snapshot()) != 6 {
		t.Fatalf("after clearing: visible %d snapshot %d, want 6/6", b.Visible(), len(b.Snapshot()))
	}
}

// TestFilterAppliesOnAppend: a row is judged when it arrives, so the filter set
// before the frames were appended is already in force — and a row that arrives
// hidden is not counted twice when the ceiling later drops it.
func TestFilterAppliesOnAppend(t *testing.T) {
	b := New(4)
	b.SetFilter(Filter{CA: []uint16{1}})
	for _, r := range samples(t) {
		b.Append(r)
	}
	if b.Len() != 4 || b.Dropped() != 2 {
		t.Fatalf("len %d dropped %d, want 4/2", b.Len(), b.Dropped())
	}
	// The four retained rows are the last four: 3, 4, 5, 6 — of which only 6
	// passes CA=1 (a frame that does not decode is kept), so the visible count
	// must have shrunk with the ceiling and not gone stale.
	if b.Visible() != 1 {
		t.Fatalf("visible = %d, want 1 after the ceiling dropped the CA=1 rows", b.Visible())
	}
}

// TestClearKeepsTheFilter: clearing the list empties it, it does not change how
// the next frame will be judged.
func TestClearKeepsTheFilter(t *testing.T) {
	b := New(8)
	b.SetFilter(Filter{COT: []iec.COT{iec.COTActivation}})
	b.Append(Row{Seq: 1})
	b.Clear()
	if b.Len() != 0 || b.Visible() != 0 {
		t.Fatalf("after clear: len %d visible %d, want 0/0", b.Len(), b.Visible())
	}
	for _, r := range samples(t) {
		b.Append(r)
	}
	// Activation is 2, 3 and 4; the frame that does not decode is kept as well.
	if b.Len() != 6 || b.Visible() != 4 {
		t.Fatalf("len %d visible %d, want 6/4", b.Len(), b.Visible())
	}
}

// TestTapSeesHiddenRows is what makes a recording independent of the filter: the
// tap runs for every row that arrives, whether or not the bar is showing it.
func TestTapSeesHiddenRows(t *testing.T) {
	b := New(8)
	b.SetFilter(Filter{CA: []uint16{1}})
	var tapped []uint64
	b.OnAppend(func(r Row) { tapped = append(tapped, r.Seq) })
	for _, r := range samples(t) {
		b.Append(r)
	}
	if want := []uint64{1, 2, 3, 4, 5, 6}; !slices.Equal(tapped, want) {
		t.Fatalf("tap saw %v, want every row %v", tapped, want)
	}

	b.OnAppend(nil)
	b.Append(Row{Seq: 7})
	if len(tapped) != 6 {
		t.Fatalf("tap saw %v after being removed", tapped)
	}
}
