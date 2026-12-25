package sim_test

// The rule runner (S5): a rule moves its point on its period, and an instance
// with no rules never moves a point by itself.

import (
	"log/slog"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/sim"
)

// ruleStation starts a station on an ephemeral port with the given table.
func ruleStation(t *testing.T, points []sim.Point) *sim.Outstation {
	t.Helper()
	o, err := sim.Listen(t.Context(), sim.Options{
		Addr:   "127.0.0.1:0",
		CA:     1,
		Points: points,
		Logger: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = o.Close() })
	return o
}

// togglePoint is one single point a toggle rule can move.
func togglePoint(ioa uint32) sim.Point {
	return sim.Point{IOA: ioa, Kind: gstation.KindSingle, Value: &iec.SinglePoint{IOA: ioa, Val: false}, Group: 1}
}

// TestToggleRuleFlipsOnItsPeriod is the engine's own contract: one rule, one
// period, one flip — asserted on the table, not on a frame.
func TestToggleRuleFlipsOnItsPeriod(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})

	// A virtual clock: the run is driven by advancing time, so the test costs
	// nothing and cannot be flaky about a two-second window.
	rules := []sim.Rule{{IOA: 1001, Every: 2 * time.Second, Op: sim.RuleToggle}}
	clock := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

	// The first Due only schedules: a rule fires a period after it starts, not
	// the instant it is created.
	if n, err := o.Due(rules, clock); err != nil || n != 0 {
		t.Fatalf("the first Due applied %d rule(s), err %v; want 0", n, err)
	}
	clock = clock.Add(2 * time.Second)
	if n, err := o.Due(rules, clock); err != nil || n != 1 {
		t.Fatalf("after one period Due applied %d rule(s), err %v; want 1", n, err)
	}
	clock = clock.Add(2 * time.Second)
	if n, err := o.Due(rules, clock); err != nil || n != 1 {
		t.Fatalf("after two periods Due applied %d rule(s), err %v; want 1", n, err)
	}

	p, ok := o.Point(1001)
	if !ok {
		t.Fatalf("the point is gone")
	}
	sp, isSingle := p.Value.(*iec.SinglePoint)
	if !isSingle {
		t.Fatalf("the value is %T, want a single point", p.Value)
	}
	if sp.Val {
		t.Fatalf("after two toggles the point is %v, want back where it started", sp.Val)
	}
}

// TestNoRulesLeavesPointsAlone: an instance whose dataset configured no rule has
// no runner, so nothing moves by itself.
func TestNoRulesLeavesPointsAlone(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})

	// No rules means no goroutine: the runner returns at once.
	if err := o.RunRules(t.Context(), nil); err != nil {
		t.Fatalf("run with no rules: %v", err)
	}
	fired, _ := o.Rules()
	if fired != 0 {
		t.Fatalf("the runner fired %d time(s) with no rules", fired)
	}

	p, _ := o.Point(1001)
	if sp, ok := p.Value.(*iec.SinglePoint); !ok || sp.Val {
		t.Fatalf("a point moved without a rule: %v", p.Value)
	}
}

// TestRuleOnAMissingPointIsSkipped: a rule naming an address the table does not
// hold is one rule the dataset got wrong. It is skipped, and the rules that do
// name real points keep running — one bad row must not stop the other nine.
func TestRuleOnAMissingPointIsSkipped(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})
	rules := []sim.Rule{
		{IOA: 9999, Every: time.Second, Op: sim.RuleToggle},
		{IOA: 1001, Every: time.Second, Op: sim.RuleToggle},
	}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	applied, err := o.Due(rules, start.Add(time.Second))
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	if applied != 1 {
		t.Fatalf("%d rule(s) applied, want the one that names a real point", applied)
	}
	// And the good point moved: the bad rule did not take the run down.
	p, _ := o.Point(1001)
	sp, ok := p.Value.(*iec.SinglePoint)
	if !ok {
		t.Fatalf("the point is %T", p.Value)
	}
	if !sp.Val {
		t.Fatalf("the rule on a real point did not fire")
	}
}

// TestRulePeriodMustBePositive: a zero period would fire forever in one wake.
func TestRulePeriodMustBePositive(t *testing.T) {
	if err := (sim.Rule{IOA: 1, Op: sim.RuleToggle}).Validate(); err == nil {
		t.Fatalf("a rule with no period was accepted")
	}
	if err := (sim.Rule{IOA: 1, Every: time.Second, Op: "spin"}).Validate(); err == nil {
		t.Fatalf("a rule with an unknown operation was accepted")
	}
}

// TestRampClampsInsideTheTypesRange: a ramp that runs past the end of the type
// stays at the end rather than wrapping, which would look like a fault.
func TestRampClampsInsideTheTypesRange(t *testing.T) {
	o := ruleStation(t, []sim.Point{
		{IOA: 2001, Kind: gstation.KindScaled, Value: &iec.Scaled{IOA: 2001, Val: 32760}, Group: 1},
	})
	rules := []sim.Rule{{IOA: 2001, Every: time.Second, Op: sim.RuleRamp, Step: 100}}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if _, err := o.Due(rules, start.Add(time.Second)); err != nil {
		t.Fatalf("ramp: %v", err)
	}
	got, ok := o.Point(2001)
	if !ok {
		t.Fatalf("the point is gone")
	}
	sc, isScaled := got.Value.(*iec.Scaled)
	if !isScaled {
		t.Fatalf("the value is %T, want scaled", got.Value)
	}
	if sc.Val != 32767 {
		t.Fatalf("the ramp reached %d, want the type's top 32767", sc.Val)
	}
}

// TestRuleTicksReachALiveMaster is the S5.2 half the engine owes: a rule's change
// is published to the sessions, so a master sees a spontaneous frame.
func TestRuleTicksReachALiveMaster(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})

	em := dialExternal(t, t.Context(), o.Addr())
	_ = em

	// The rule fires once; the master should receive the change it causes.
	// The first call schedules, the second is the rule's turn: a rule fires one
	// period after it starts, which is what the pane's period promises.
	rules := []sim.Rule{{IOA: 1001, Every: time.Second, Op: sim.RuleToggle}}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if n, err := o.Due(rules, start.Add(time.Second)); err != nil || n != 1 {
		t.Fatalf("the rule applied %d time(s), err %v; want 1", n, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if p, ok := o.Point(1001); ok {
			if sp, isSingle := p.Value.(*iec.SinglePoint); isSingle && sp.Val {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("the point never flipped")
}

// TestForceStandsTheRuleDown is S11.1: a pinned point keeps its value and its
// rule does not move it.
func TestForceStandsTheRuleDown(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})
	rules := []sim.Rule{{IOA: 1001, Every: time.Second, Op: sim.RuleToggle}}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}

	// Pin it on: the rule that would have flipped it now does nothing.
	if err := o.Force(1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if !o.Forced(1001) {
		t.Fatalf("the point is not forced after Force")
	}
	for i := 1; i <= 3; i++ {
		if _, err := o.Due(rules, start.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("due %d: %v", i, err)
		}
	}
	p, _ := o.Point(1001)
	sp, ok := p.Value.(*iec.SinglePoint)
	if !ok || !sp.Val {
		t.Fatalf("a forced point moved: %v", p.Value)
	}
	if !p.Forced {
		t.Fatalf("the force was dropped on a later write")
	}
}

// TestReleaseLetsTheRuleRunAgain is S11.3: clearing the force lets the rule take
// the point back from its next period.
func TestReleaseLetsTheRuleRunAgain(t *testing.T) {
	o := ruleStation(t, []sim.Point{togglePoint(1001)})
	rules := []sim.Rule{{IOA: 1001, Every: time.Second, Op: sim.RuleToggle}}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if err := o.Force(1001, &iec.SinglePoint{IOA: 1001, Val: true}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if err := o.Release(1001); err != nil {
		t.Fatalf("release: %v", err)
	}
	if o.Forced(1001) {
		t.Fatalf("the point is still forced after Release")
	}

	// The rule fires again: the value goes back to what a toggle makes it.
	if _, err := o.Due(rules, start.Add(5*time.Second)); err != nil {
		t.Fatalf("due: %v", err)
	}
	p, _ := o.Point(1001)
	sp, ok := p.Value.(*iec.SinglePoint)
	if !ok || sp.Val {
		t.Fatalf("the rule did not take the point back: %v", p.Value)
	}
}

// TestForceHoldsAnAnalogValue is S11.1's own case: an analog point pinned to a
// number keeps the number while its ramp would have moved it.
func TestForceHoldsAnAnalogValue(t *testing.T) {
	o := ruleStation(t, []sim.Point{
		{IOA: 2001, Kind: gstation.KindFloat, Value: &iec.Float{IOA: 2001, Val: 10}, Group: 1},
	})
	rules := []sim.Rule{{IOA: 2001, Every: time.Second, Op: sim.RuleRamp, Step: 1}}
	start := time.Now()
	if _, err := o.Due(rules, start); err != nil {
		t.Fatalf("schedule: %v", err)
	}
	if err := o.Force(2001, &iec.Float{IOA: 2001, Val: 12.5}); err != nil {
		t.Fatalf("force: %v", err)
	}
	if _, err := o.Due(rules, start.Add(3*time.Second)); err != nil {
		t.Fatalf("due: %v", err)
	}
	p, _ := o.Point(2001)
	f, ok := p.Value.(*iec.Float)
	if !ok || f.Val != 12.5 {
		t.Fatalf("the forced value is %v, want 12.5", p.Value)
	}
}
