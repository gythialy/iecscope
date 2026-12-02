package objects

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
)

func asdu(t *testing.T, cot iec.Cause, objects ...iec.Object) *iec.ASDU {
	t.Helper()
	return &iec.ASDU{Type: iec.MSPNA1, Cause: cot, CA: 1, Objects: objects}
}

func TestSnapshotOrdersByIOA(t *testing.T) {
	s := New()
	s.Observe(asdu(t, iec.Cause{Reason: iec.COTSpontaneous},
		&iec.SinglePoint{IOA: 30, Val: true},
		&iec.SinglePoint{IOA: 10, Val: false},
		&iec.SinglePoint{IOA: 20, Val: true},
	))
	var got []uint32
	for _, e := range s.Snapshot() {
		got = append(got, e.IOA)
	}
	want := []uint32{10, 20, 30}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestQualityFollowsTheNewestFrame(t *testing.T) {
	s := New()
	at := time.Date(2026, 12, 1, 10, 24, 31, 513_000_000, time.UTC)
	s.Observe(asdu(t, iec.Cause{Reason: iec.COTInterrogatedStation},
		&iec.SinglePoint{IOA: 1001, Val: true, Q: iec.Quality{NT: true}},
	))
	// Every SIQ is on the wire, so a clean one means the quality is clean now.
	s.Observe(asdu(t, iec.Cause{Reason: iec.COTSpontaneous}, &iec.SinglePoint{IOA: 1001, Val: false}))
	e := s.Snapshot()[0]
	if e.Quality.NT {
		t.Fatalf("quality did not follow the newest frame: %+v", e.Quality)
	}
	if e.Updates != 2 {
		t.Fatalf("updates = %d, want 2", e.Updates)
	}

	s.Observe(asdu(t, iec.Cause{Reason: iec.COTInterrogatedStation},
		&iec.Float{IOA: 2001, Val: 12.48, T: &iec.CP56Time2a{At: at}},
	))
	for _, row := range s.Snapshot() {
		if row.IOA == 2001 {
			if !row.Time.Equal(at) {
				t.Fatalf("time tag = %v, want %v", row.Time, at)
			}
			if row.Value != "12.48" {
				t.Fatalf("value = %q, want 12.48", row.Value)
			}
		}
	}
}

func TestCSVHeaderAndRows(t *testing.T) {
	s := New()
	var empty bytes.Buffer
	if err := s.WriteCSV(&empty); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(empty.String(), "\n"); lines != 1 {
		t.Fatalf("empty table wrote %d lines, want 1 (the header)", lines)
	}
	if !strings.HasPrefix(empty.String(), "CA,IOA,Type,Value,Quality,TimeUTC,COT,Updates") {
		t.Fatalf("header = %q", empty.String())
	}

	s.Observe(asdu(t, iec.Cause{Reason: iec.COTInterrogatedStation}, &iec.SinglePoint{IOA: 7, Val: true}))
	var out bytes.Buffer
	if err := s.WriteCSV(&out); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "\n"); got != 2 {
		t.Fatalf("one object wrote %d lines, want 2", got)
	}
	if !strings.Contains(out.String(), ",7,M_SP_NA_1,合,") {
		t.Fatalf("row = %q", out.String())
	}
}

// TestCommandDoesNotBlankAPoint pins the regression the reference peer found: a
// command confirmation names the same address, but it carries no point value,
// so folding it in emptied the entry the table already held.
func TestCommandDoesNotBlankAPoint(t *testing.T) {
	s := New()
	s.Observe(asdu(t, iec.Cause{Reason: iec.COTInterrogatedStation}, &iec.SinglePoint{IOA: 1001, Val: true}))
	s.Observe(&iec.ASDU{
		Type:    iec.CSCNA1,
		Cause:   iec.Cause{Reason: iec.COTActivationConfirm},
		CA:      1,
		Objects: []iec.Object{&iec.SingleCommand{IOA: 1001, On: true}},
	})

	e, ok := s.Get(1001)
	if !ok {
		t.Fatal("the point disappeared after a command confirmation")
	}
	if e.Value != "合" {
		t.Fatalf("value = %q after a command confirmation, want 合", e.Value)
	}
	if n := len(s.Snapshot()); n != 1 {
		t.Fatalf("table has %d entries after one point and one command, want 1", n)
	}
}
