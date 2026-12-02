package session

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gythialy/iecscope/internal/ledger"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Outcome
	}{
		{"nil is success", nil, Succeeded},
		{"deadline is a timeout", context.DeadlineExceeded, TimedOut},
		{"cancelled is a timeout", context.Canceled, TimedOut},
		{"wrapped deadline is a timeout", fmt.Errorf("read: %w", context.DeadlineExceeded), TimedOut},
		{"an answer is a refusal", errors.New("station: negative confirmation (COT 47)"), Refused},
	}
	for _, c := range cases {
		if got := classify(c.err); got != c.want {
			t.Errorf("%s: classify = %v, want %v", c.name, got, c.want)
		}
	}
}

// The history is bounded; the status bar's counters are not. A refusal or a
// timeout past the ceiling still counts.
func TestResultCountsAreCumulative(t *testing.T) {
	s := New(ledger.New(10))
	for range maxResults + 5 {
		s.Record(Result{Out: Refused})
	}
	for range 3 {
		s.Record(Result{Out: TimedOut})
	}
	s.Record(Result{Out: Succeeded})

	errors, timeouts := s.ResultCounts()
	if errors != maxResults+5 || timeouts != 3 {
		t.Fatalf("counts = %d/%d, want %d/3", errors, timeouts, maxResults+5)
	}
	if len(s.Results()) != maxResults {
		t.Fatalf("history = %d, want the bounded %d", len(s.Results()), maxResults)
	}
}

func TestResultHistoryKeepsTheNewest(t *testing.T) {
	s := New(ledger.New(10))
	for i := range maxResults + 5 {
		s.Record(Result{At: time.Unix(int64(i), 0), Kind: "读", Target: fmt.Sprint(i)})
	}
	got := s.Results()
	if len(got) != maxResults {
		t.Fatalf("len = %d, want %d", len(got), maxResults)
	}
	if want := fmt.Sprint(maxResults + 4); got[len(got)-1].Target != want {
		t.Fatalf("newest = %q, want %q", got[len(got)-1].Target, want)
	}
	// The five oldest were dropped, so the list starts at five.
	if got[0].Target != "5" {
		t.Fatalf("oldest kept = %q, want 5", got[0].Target)
	}
}

func TestResultsIsACopy(t *testing.T) {
	s := New(ledger.New(10))
	s.Record(Result{Kind: "总召"})
	out := s.Results()
	out[0].Kind = "mutated"
	if got := s.Results()[0].Kind; got != "总召" {
		t.Fatalf("history saw the mutation: %q", got)
	}
}

// TestCommandsWithoutASessionAreRecorded: pressing a button before connecting
// must leave a visible refusal instead of doing nothing.
func TestCommandsWithoutASessionAreRecorded(t *testing.T) {
	s := New(ledger.New(10))
	ctx := context.Background()

	if err := s.InterrogateCommand(ctx, 20); err == nil {
		t.Fatal("interrogation without a session returned no error")
	}
	if _, err := s.ReadCommand(ctx, 2001); err == nil {
		t.Fatal("read without a session returned no error")
	}
	rows := s.Results()
	if len(rows) != 2 {
		t.Fatalf("recorded %d results, want 2", len(rows))
	}
	for _, r := range rows {
		if r.Out != Refused || r.Detail == "" {
			t.Fatalf("result %+v should be a refusal with a reason", r)
		}
	}
}
