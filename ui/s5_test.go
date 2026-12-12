package ui

// S5 of docs/design/contract.json: rules drive values.
//
// A rule belongs to the dataset the instance was created from, so these tests
// build the instance with rules on its spec — the same place the wizard puts
// them. An instance with no rules is asserted too, because "points only move
// when a master writes them" is the half of this the contract does not spell out
// and the operator relies on.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s5Spec is a slave whose dataset configured two rules. The periods are a tenth
// and a fifth of a second: short enough that the test costs a fraction of a
// second rather than four, long enough that a toggle is not a busy loop.
func s5Spec(t *testing.T, rules []instance.Rule) instance.Spec {
	t.Helper()
	return instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
		Rules: rules,
	}
}

// twoRules is the pair S5.1's count is about.
func twoRules() []instance.Rule {
	return []instance.Rule{
		{IOA: 1001, Every: int64(100 * time.Millisecond), Op: "toggle"},
		{IOA: 1002, Every: int64(200 * time.Millisecond), Op: "toggle"},
	}
}

// s5App is a window on a list holding one 104 slave built from spec.
func s5App(t *testing.T, spec instance.Spec) (*App, *instance.Manager, *u.Tester) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	inst, err := m.Create(spec)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	// S5.1 reads the list's row: the window is put on the list rather than left
	// on the workspace it resumes into.
	app.screen.Set(screenInstances)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	_ = inst
	return app, m, tt
}

// TestStartRunsRules is S5.1: pressing 启动 on an instance whose dataset
// configured rules starts them, and the row counts them.
func TestStartRunsRules(t *testing.T) {
	app, m, tt := s5App(t, s5Spec(t, twoRules()))

	inst := m.List()[0]
	// Before the start there is nothing running.
	if got := inst.Rules; got != 0 {
		t.Fatalf("an idle instance reports %d rule(s), want 0", got)
	}

	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.State != instance.Listening {
		t.Fatalf("state = %s, want %s", got.State, instance.Listening)
	}
	if got.Rules != 2 {
		t.Fatalf("the instance runs %d rule(s), want the 2 its dataset configured", got.Rules)
	}

	// And the row says so, in the wording the step asserts. The count comes from
	// the instance, so the format string is built from it rather than from a
	// literal the contract cannot know.
	want := i18n.Tf(i18n.Default, i18n.InstanceRulesRunning, got.Rules)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the row does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestRuleTicksEmitSpontaneous is S5.2: after a couple of periods the point has
// moved and the source column says a rule did it.
func TestRuleTicksEmitSpontaneous(t *testing.T) {
	app, m, tt := s5App(t, s5Spec(t, twoRules()))

	inst := m.List()[0]
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	// The station's workspace is where the points table lives.
	app.mu.Lock()
	app.openInstance(inst.ID)
	app.panel.Set(panelObjects)
	app.mu.Unlock()
	tt.Frame()

	// Two periods of the faster rule is a fifth of a second; the wait is what the
	// step means by "等 2 个周期", and it is bounded so a runner that never fires
	// fails loudly.
	want := i18n.T(i18n.Default, i18n.SourceRulePeriodic)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the source column never reads %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// The point actually moved: the label alone would pass on a rule that fired
	// and wrote the same value back. The value is sampled over a few periods of
	// the faster rule, and a toggle is a change from one sample to the next.
	if !sawValueChange(t, m, inst.ID, 1001, 500*time.Millisecond) {
		t.Fatalf("1001 never changed: the rule label is drawn but nothing fired")
	}
}

// sawValueChange reports whether point ioa took two different values within
// window. It samples the station's own table, which is what a master reads.
func sawValueChange(t *testing.T, m *instance.Manager, id string, ioa uint32, window time.Duration) bool {
	t.Helper()
	first, ok := singleValue(t, m, id, ioa)
	if !ok {
		return false
	}
	deadline := time.Now().Add(window)
	for time.Now().Before(deadline) {
		if v, ok := singleValue(t, m, id, ioa); ok && v != first {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// singleValue reads one single point's value from the station's table.
func singleValue(t *testing.T, m *instance.Manager, id string, ioa uint32) (bool, bool) {
	t.Helper()
	for _, p := range m.StationPoints(id) {
		if p.IOA != ioa {
			continue
		}
		if sp, ok := p.Value.(*iec.SinglePoint); ok {
			return sp.Val, true
		}
	}
	return false, false
}

// TestNoRulesMeansNoTicks is the other half of S5.1: an instance whose dataset
// configured no rule keeps its points still.
func TestNoRulesMeansNoTicks(t *testing.T) {
	app, m, tt := s5App(t, s5Spec(t, nil))

	inst := m.List()[0]
	if err := m.Start(t.Context(), inst.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	got, _ := m.Get(inst.ID)
	if got.Rules != 0 {
		t.Fatalf("an instance with no rules reports %d", got.Rules)
	}

	// The row says so in words rather than in a zero that looks like a stopped
	// runner.
	want := i18n.T(i18n.Default, i18n.InstanceRulesNone)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the row does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// And the source column never says a rule moved anything.
	app.mu.Lock()
	app.openInstance(inst.ID)
	app.panel.Set(panelObjects)
	app.mu.Unlock()
	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) {
		tt.Frame()
		if tt.HasText(i18n.T(i18n.Default, i18n.SourceRulePeriodic)) {
			t.Fatalf("a point was moved by a rule on an instance with none")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
