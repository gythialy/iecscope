package ledger

import "testing"

// The status bar's TX/RX pair follows the retained rows: a dropped row leaves
// its count, and Clear zeroes both.
func TestDirectionCountersFollowTheRows(t *testing.T) {
	b := New(3)
	b.Append(Row{Seq: 1, Dir: Tx})
	b.Append(Row{Seq: 2, Dir: Rx})
	b.Append(Row{Seq: 3, Dir: Rx})
	if b.Tx() != 1 || b.Rx() != 2 {
		t.Fatalf("after three rows tx/rx = %d/%d, want 1/2", b.Tx(), b.Rx())
	}

	// The fourth row drops the TX one, so the pair follows the retained rows.
	b.Append(Row{Seq: 4, Dir: Rx})
	if b.Tx() != 0 || b.Rx() != 3 {
		t.Fatalf("after the drop tx/rx = %d/%d, want 0/3", b.Tx(), b.Rx())
	}

	b.Clear()
	if b.Tx() != 0 || b.Rx() != 0 {
		t.Fatalf("after Clear tx/rx = %d/%d, want 0/0", b.Tx(), b.Rx())
	}
}
