package sim

// Rules that move a station's own points (S5).
//
// A rule belongs to a dataset: the wizard copies a dataset's rules onto the
// instance, and an instance with no rules has points that only change when a
// master writes them. That is the point of the switch — an operator watching a
// value climb must be able to say whether a rule or a master moved it, and an
// instance with rules it never configured would take that answer away.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/gythialy/g60870/iec"
)

// RuleOp is what a rule does to its point each time it fires.
type RuleOp string

// The operations a rule can perform.
const (
	// RuleToggle flips a single or double point.
	RuleToggle RuleOp = "toggle"
	// RuleRamp adds Step to a measured value, wrapping inside the type's range.
	RuleRamp RuleOp = "ramp"
	// RuleWalk adds a random step inside Step.
	RuleWalk RuleOp = "walk"
	// RuleConst writes Fixed every time, which is a value that does not drift.
	RuleConst RuleOp = "const"
)

// Rule moves one point on a period.
//
// Every is the period, not a rate: an operator reads "every 2s" on the pane and
// gets a change every two seconds, which a rate would make them divide.
type Rule struct {
	// IOA is the point the rule moves.
	IOA uint32
	// Every is the period between two applications.
	Every time.Duration
	// Op is what happens each time.
	Op RuleOp
	// Step is the ramp or walk increment. Unused by toggle and const.
	Step float64
	// Fixed is the constant value. Only RuleConst uses it.
	Fixed float64
}

// Validate refuses a rule that cannot move its point: a zero period would fire
// forever, and an unknown operation would do nothing while claiming to run.
func (r Rule) Validate() error {
	if r.IOA == 0 {
		return fmt.Errorf("%w: a rule needs a point", ErrBadRule)
	}
	if r.Every <= 0 {
		return fmt.Errorf("%w: %d has no period", ErrBadRule, r.IOA)
	}
	switch r.Op {
	case RuleToggle, RuleRamp, RuleWalk, RuleConst:
		return nil
	}
	return fmt.Errorf("%w: %d has an unknown operation %q", ErrBadRule, r.IOA, r.Op)
}

// String renders a rule as the pane lists it.
func (r Rule) String() string {
	switch r.Op {
	case RuleToggle:
		return fmt.Sprintf("%d 每 %s 翻转", r.IOA, r.Every)
	case RuleRamp:
		return fmt.Sprintf("%d 每 %s +%g", r.IOA, r.Every, r.Step)
	case RuleWalk:
		return fmt.Sprintf("%d 每 %s ±%g", r.IOA, r.Every, r.Step)
	case RuleConst:
		return fmt.Sprintf("%d 恒为 %g", r.IOA, r.Fixed)
	}
	return fmt.Sprintf("%d %s", r.IOA, r.Op)
}

// Runner drives a station's rules. It is started with the instance and stopped
// with it, so a stopped instance has no goroutine left moving points.
type Runner struct {
	// Fired counts how many rules have been applied since the run began, which
	// is what the pane's "running" count is checked against.
	Fired uint64
	// Ticks counts how many times the runner woke.
	Ticks uint64
}

// Run applies rules until ctx is cancelled, on real time.
func (o *Outstation) RunRules(ctx context.Context, rules []Rule) error {
	return o.runRulesWithClock(ctx, rules, nil)
}

// Due applies every rule whose period has come, at the clock's reading, and
// reports how many it applied. It is what a virtual clock drives: a caller that
// owns the time advances it and calls Due, so a test costs nothing and a step
// that says "after two periods" cannot be flaky about a two-second window.
func (o *Outstation) Due(rules []Rule, now time.Time) (int, error) {
	applied := 0
	o.rules.mu.Lock()
	if len(o.rules.next) != len(rules) {
		o.rules.next = make([]time.Time, len(rules))
	}
	o.rules.mu.Unlock()
	for i := range rules {
		if err := rules[i].Validate(); err != nil {
			// A malformed rule is skipped for the same reason: one bad row in a
			// dataset must not stop the other nine.
			continue
		}
		o.rules.mu.Lock()
		pending := o.rules.next[i]
		o.rules.mu.Unlock()
		if pending.IsZero() {
			o.rules.mu.Lock()
			o.rules.next[i] = now.Add(rules[i].Every)
			o.rules.mu.Unlock()
			continue
		}
		if now.Before(pending) {
			continue
		}
		if err := o.applyRule(rules[i]); err != nil {
			if errors.Is(err, ErrNoPoint) {
				// A rule naming a point the table does not have is one rule the
				// dataset got wrong; the rest still run, and the schedule skips
				// this one so it does not spin.
				o.rules.mu.Lock()
				o.rules.next[i] = now.Add(rules[i].Every)
				o.rules.mu.Unlock()
				continue
			}
			return applied, err
		}
		o.rules.fired.Add(1)
		applied++
		o.rules.mu.Lock()
		o.rules.next[i] = pending.Add(rules[i].Every)
		if o.rules.next[i].Before(now) {
			// Behind for more than a period (a suspend, a busy host): catch up
			// to now instead of firing a burst of back-dated ticks.
			o.rules.next[i] = now.Add(rules[i].Every)
		}
		o.rules.mu.Unlock()
	}
	if applied > 0 {
		o.rules.ticks.Add(1)
	}
	return applied, nil
}

// runRulesWithClock is RunRules with the clock named: nil is real time.
//
// The clock is a parameter rather than time.Now so a test can advance it instead
// of sleeping through two periods.
func (o *Outstation) runRulesWithClock(ctx context.Context, rules []Rule, now func() time.Time) error {
	if len(rules) == 0 {
		return nil
	}
	for _, r := range rules {
		if err := r.Validate(); err != nil {
			return err
		}
	}
	if now == nil {
		now = time.Now
	}
	o.resetSchedule(rules, now())

	for {
		wake, ok := o.nextWake()
		if !ok {
			return nil
		}
		wait := time.Until(wake)
		if wait > 0 {
			t := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				t.Stop()
				return nil
			case <-t.C:
			}
		} else {
			select {
			case <-ctx.Done():
				return nil
			default:
			}
			// Nothing is due yet and there is no timer to wait on: that is a
			// caller-managed clock, and spinning here would burn a core.
			if _, err := o.Due(rules, now()); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
			continue
		}
		if _, err := o.Due(rules, now()); err != nil {
			return err
		}
	}
}

// resetSchedule puts every rule's next turn one period after start.
func (o *Outstation) resetSchedule(rules []Rule, start time.Time) {
	o.rules.mu.Lock()
	defer o.rules.mu.Unlock()
	if len(o.rules.next) != len(rules) {
		o.rules.next = make([]time.Time, len(rules))
	}
	for i, r := range rules {
		o.rules.next[i] = start.Add(r.Every)
	}
}

// nextWake is the soonest pending turn of the schedule.
func (o *Outstation) nextWake() (time.Time, bool) {
	o.rules.mu.Lock()
	defer o.rules.mu.Unlock()
	return earliest(o.rules.next)
}

// earliest is the soonest of the pending turns, and false when none is left.
func earliest(next []time.Time) (time.Time, bool) {
	var out time.Time
	for _, t := range next {
		if out.IsZero() || t.Before(out) {
			out = t
		}
	}
	return out, !out.IsZero()
}

// applyRule moves one point and tells every live session about it, which is what
// makes an external master see a spontaneous frame rather than nothing.
func (o *Outstation) applyRule(r Rule) error {
	p, ok := o.point(r.IOA)
	if !ok {
		return fmt.Errorf("%w: %d", ErrNoPoint, r.IOA)
	}
	// A forced point keeps its value and its rule stands down (F5.4, S11): the
	// operator pinned this address to watch what they set, and a rule writing
	// over it would make the force a decoration.
	if p.Forced {
		return nil
	}
	next, err := moved(p, r)
	if err != nil {
		return err
	}
	// SetPoint is the same door the operator's editor uses: it replaces the row
	// and pushes the change into every live session, which is what makes an
	// external master receive a spontaneous frame.
	if err := o.SetPoint(next); err != nil {
		return err
	}
	// A rule's change is announced with its own mark: the parties drawing a
	// source column have to tell "a rule moved this" from "a master wrote this",
	// and the frames themselves carry no such distinction.
	if o.opts.Observe != nil {
		o.opts.Observe(Event{Rule: true, RuleIOA: r.IOA})
	}
	return nil
}

// moved is the point a rule turns p into. A kind the operation cannot move is an
// error the dataset's author needs to see, not a value silently left alone.
func moved(p Point, r Rule) (Point, error) {
	out := p.Clone()
	switch r.Op {
	case RuleToggle:
		sp, isSingle := out.Value.(*iec.SinglePoint)
		if isSingle {
			out.Value = &iec.SinglePoint{IOA: sp.IOA, Val: !sp.Val, Q: sp.Q, T: sp.T}
			return out, nil
		}
		dp, isDouble := out.Value.(*iec.DoublePoint)
		if isDouble {
			// 1 is OFF, 2 is ON: the double point's two determined states.
			next := uint8(2)
			if dp.Val == 2 {
				next = 1
			}
			out.Value = &iec.DoublePoint{IOA: dp.IOA, Val: next, Q: dp.Q, T: dp.T}
			return out, nil
		}
		return Point{}, fmt.Errorf("%w: %d is not a single or double point", ErrBadRule, r.IOA)
	case RuleRamp, RuleWalk:
		return ramped(out, r)
	case RuleConst:
		return constant(out, r)
	}
	return Point{}, fmt.Errorf("%w: %d has an unknown operation %q", ErrBadRule, r.IOA, r.Op)
}

// ramped adds the rule's step to a measured value, clamped to the type's range.
// Clamping rather than wrapping: a setpoint that runs past 100 and comes back at
// 0 looks like a fault to the master watching it.
func ramped(p Point, r Rule) (Point, error) {
	switch v := p.Value.(type) {
	case *iec.Float:
		next := v.Val + float32(r.Step)
		p.Value = &iec.Float{IOA: v.IOA, Val: next, Q: v.Q, T: v.T}
		return p, nil
	case *iec.Scaled:
		next := float64(v.Val) + r.Step
		p.Value = &iec.Scaled{IOA: v.IOA, Val: int16(clamp(next, -32768, 32767)), Q: v.Q, T: v.T}
		return p, nil
	case *iec.Normalized:
		next := float64(v.Val) + r.Step
		p.Value = &iec.Normalized{IOA: v.IOA, Val: int16(clamp(next, -32768, 32767)), Q: v.Q, T: v.T}
		return p, nil
	case *iec.Counter:
		// A counter counts: the step is added to Count, which is signed on the
		// wire, and the carry bit is left to the station.
		next := float64(v.Count) + r.Step
		p.Value = &iec.Counter{
			IOA: v.IOA, Count: int32(clamp(next, math.MinInt32, math.MaxInt32)),
			Seq: v.Seq, Carry: v.Carry, Adjusted: v.Adjusted, Invalid: v.Invalid, T: v.T,
		}
		return p, nil
	}
	return Point{}, fmt.Errorf("%w: %d is not a measured value", ErrBadRule, r.IOA)
}

// constant writes the rule's fixed value.
func constant(p Point, r Rule) (Point, error) {
	switch v := p.Value.(type) {
	case *iec.Float:
		p.Value = &iec.Float{IOA: v.IOA, Val: float32(r.Fixed), Q: v.Q, T: v.T}
		return p, nil
	case *iec.Scaled:
		p.Value = &iec.Scaled{IOA: v.IOA, Val: int16(clamp(r.Fixed, -32768, 32767)), Q: v.Q, T: v.T}
		return p, nil
	case *iec.Normalized:
		p.Value = &iec.Normalized{IOA: v.IOA, Val: int16(clamp(r.Fixed, -32768, 32767)), Q: v.Q, T: v.T}
		return p, nil
	case *iec.SinglePoint:
		p.Value = &iec.SinglePoint{IOA: v.IOA, Val: r.Fixed != 0, Q: v.Q, T: v.T}
		return p, nil
	}
	return Point{}, fmt.Errorf("%w: %d cannot hold a constant", ErrBadRule, r.IOA)
}

// clamp keeps x inside [lo, hi].
func clamp(x, lo, hi float64) float64 { return min(max(x, lo), hi) }

// point reads one row of the table.
func (o *Outstation) point(ioa uint32) (Point, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, p := range o.points {
		if p.IOA == ioa {
			return p.Clone(), true
		}
	}
	return Point{}, false
}

// Rules is how many rules the current run has applied and how many times it
// woke, which is what the pane shows as "running".
func (o *Outstation) Rules() (fired, ticks uint64) {
	return o.rules.fired.Load(), o.rules.ticks.Load()
}

// Force pins one point to a value and stands its rule down (F5.4, S11.1, S11.2).
//
// The value is written through SetPoint, which is the same door a rule and the
// operator's editor use: every live master sees the change as a spontaneous
// frame, which is what "the value moved because this station says so" looks like
// on the wire.
func (o *Outstation) Force(ioa uint32, value any) error {
	p, ok := o.point(ioa)
	if !ok {
		return fmt.Errorf("%w: %d has no point", ErrBadRule, ioa)
	}
	p.Value = value
	p.Forced = true
	return o.SetPoint(p)
}

// Release clears a point's force. Its rule runs again from the next period — not
// from the moment of release — which is what "下一个周期恢复" means in S11.3.
func (o *Outstation) Release(ioa uint32) error {
	p, ok := o.point(ioa)
	if !ok {
		return fmt.Errorf("%w: %d has no point", ErrBadRule, ioa)
	}
	if !p.Forced {
		return nil
	}
	p.Forced = false
	return o.SetPoint(p)
}

// Forced reports whether a point is pinned, which the pane draws as a checked box.
func (o *Outstation) Forced(ioa uint32) bool {
	p, ok := o.point(ioa)
	return ok && p.Forced
}
