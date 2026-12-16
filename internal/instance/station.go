package instance

// The station a slave instance serves (S4).
//
// A slave row used to open a port and accept-then-close: the port was the
// instance's, but nothing answered on it, so an external master that dialled in
// saw a link and then timed out on its first request. The simulation behind the
// row is what makes "listening" mean listening.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gythialy/g60870/iec"
	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/sim"
)

// Rule is what the dataset configured, in the simulator's terms.
func (r Rule) simRule() sim.Rule {
	return sim.Rule{
		IOA:   r.IOA,
		Every: time.Duration(r.Every),
		Op:    sim.RuleOp(r.Op),
		Step:  r.Step,
		Fixed: r.Fixed,
	}
}

// simRules is the instance's rule list as the runner wants it.
func simRules(rules []Rule) []sim.Rule {
	out := make([]sim.Rule, 0, len(rules))
	for _, r := range rules {
		out = append(out, r.simRule())
	}
	return out
}

// OutstationEvent is one thing an external master did to a station, tagged with
// the row it happened on. The ID is the instance's, so the window knows which
// pane to put it in.
type OutstationEvent struct {
	InstanceID   string
	Master       string
	Interrogated int
	Written      uint32
	// Rule is true when a rule moved a point rather than a master writing it
	// (S5.2), and RuleIOA is the point it moved.
	Rule    bool
	RuleIOA uint32
}

// ruleIOA is the point a rule event moved, carried through by the simulator.
func ruleIOA(e sim.Event) uint32 { return e.RuleIOA }

// openStation builds the outstation a slave row serves.
//
// The point table is the one the wizard kept, or the default three a fresh
// instance starts with: a station with no points refuses to start, and a row
// that answers nothing is not a station.
func openStation(ctx context.Context, spec Spec, observe func() func(OutstationEvent)) (*runtime, error) {
	// The relay is installed whether or not an observer exists yet. A window
	// that registers its observer after the instance started would otherwise
	// never hear a thing, which is exactly what a rule's source column needs.
	// The observer is looked up per event rather than captured: a window that
	// registers after the instance started would otherwise never hear anything,
	// and a rule's source column is one of the things it would miss.
	var relay func(sim.Event)
	{
		relay = func(e sim.Event) {
			if observe == nil {
				return
			}
			fn := observe()
			if fn == nil {
				return
			}
			fn(OutstationEvent{
				InstanceID: spec.Name, Master: e.Master,
				Interrogated: e.Interrogated, Written: e.Written,
				Rule: e.Rule, RuleIOA: ruleIOA(e),
			})
		}
	}
	points := stationPoints(spec)
	o, err := sim.Listen(ctx, sim.Options{
		Addr:    endpoint(spec),
		CA:      spec.CA,
		Points:  points,
		Observe: relay,
	})
	if err != nil {
		return nil, err
	}

	// The rules come with the instance, not with the station: an instance whose
	// dataset configured none has points that only a master can move (S5.1).
	if rules := simRules(spec.Rules); len(rules) > 0 {
		go func() {
			// A runner that stops on an error leaves its points where they were,
			// which is what a wrong rule should do instead of thrashing them.
			_ = o.RunRules(ctx, rules)
		}()
	}
	return &runtime{sim: o, rules: len(spec.Rules)}, nil
}

// defaultPoints is what a slave answers with before the operator has a table of
// their own: three single points, one per interrogation group, so a master that
// asks for something gets something. Overview's “3 点” counts this configured
// table; the objects page counts observed rows instead, so both numbers stand.
func defaultPoints() []sim.Point {
	return []sim.Point{
		{IOA: 1001, Kind: gstation.KindSingle, Value: &iec.SinglePoint{IOA: 1001, Val: true}, Group: 1},
		{IOA: 1002, Kind: gstation.KindSingle, Value: &iec.SinglePoint{IOA: 1002, Val: false}, Group: 1},
		{IOA: 1003, Kind: gstation.KindSingle, Value: &iec.SinglePoint{IOA: 1003, Val: true}, Group: 1},
	}
}

// stationPoints is the table this instance answers with: the one its dataset
// carried, copied at creation (F13.4, S6.4).
//
// A spec with no blocks answers the default three. That is not a fallback for a
// broken copy — it is what an instance built from the empty table is: a station
// with nothing configured, which a master finds out by interrogating and getting
// nothing back.
func stationPoints(spec Spec) []sim.Point {
	if len(spec.Blocks) == 0 {
		return defaultPoints()
	}
	var out []sim.Point
	for _, b := range spec.Blocks {
		kind := kindOfTypeName(b.Type)
		if kind == 0 {
			// A type this build does not answer is skipped rather than guessed
			// at: the station would otherwise claim a block it cannot encode.
			continue
		}
		for _, p := range b.Points {
			value, err := simValue(kind, p.IOA, p.Value)
			if err != nil {
				continue
			}
			out = append(out, sim.Point{
				IOA: p.IOA, Kind: kind, Value: value,
				Group: groupOfBlock(spec, b),
			})
		}
	}
	if len(out) == 0 {
		return defaultPoints()
	}
	return out
}

// kindOfTypeName is the monitor kind a type name answers as.
func kindOfTypeName(name string) gstation.ValueKind {
	switch name {
	case "M_SP_NA_1":
		return gstation.KindSingle
	case "M_DP_NA_1":
		return gstation.KindDouble
	case "M_ST_NA_1":
		return gstation.KindStep
	case "M_BO_NA_1":
		return gstation.KindBits
	case "M_ME_NA_1":
		return gstation.KindNormalized
	case "M_ME_NB_1":
		return gstation.KindScaled
	case "M_ME_NC_1":
		return gstation.KindFloat
	case "M_IT_NA_1":
		return gstation.KindCounter
	}
	return 0
}

// groupOfBlock is the interrogation group a block's points answer in. The group
// is the block's position in its category, which is what makes each block one
// answer (F13.5).
func groupOfBlock(spec Spec, b Block) int {
	for i, other := range spec.Blocks {
		if other.Type == b.Type && other.From == b.From {
			return (i % gstation.GroupCount) + 1
		}
	}
	return 1
}

// simValue reads one point's value from the text the dataset stored.
func simValue(kind gstation.ValueKind, ioa uint32, text string) (any, error) {
	if strings.TrimSpace(text) == "" {
		return sim.Value(kind, ioa, "")
	}
	return sim.Value(kind, ioa, text)
}

// masterLabel names the n-th accepted master. The letter is the order of
// acceptance, not an address: an operator watches "master A" and "master B" the
// way the contract names them, and the address of a test's loopback port would
// say nothing.
func masterLabel(n int) string {
	if n <= 0 {
		return "?"
	}
	return string(rune('A' + (n-1)%26))
}

// Force pins one point of a running station (F5.4, S11). The value is what the
// point's own type holds: an operator forcing a single point gives it a bool, an
// analog one a number.
//
// A station that is not running has nothing to pin: the force lives in the
// simulator's table, which exists only while the row does.
func (m *Manager) Force(id string, ioa uint32, value any) error {
	m.mu.Lock()
	rt := m.run[id]
	m.mu.Unlock()
	if rt == nil || rt.sim == nil {
		return fmt.Errorf("%w: %s has no station running", ErrNotFound, id)
	}
	return rt.sim.Force(ioa, value)
}

// Release clears one point's force, letting its rule run again.
func (m *Manager) Release(id string, ioa uint32) error {
	m.mu.Lock()
	rt := m.run[id]
	m.mu.Unlock()
	if rt == nil || rt.sim == nil {
		return fmt.Errorf("%w: %s has no station running", ErrNotFound, id)
	}
	return rt.sim.Release(ioa)
}

// Forced reports whether one point is pinned, which the pane draws as a checked
// box (S11.2).
func (m *Manager) Forced(id string, ioa uint32) bool {
	m.mu.Lock()
	rt := m.run[id]
	m.mu.Unlock()
	if rt == nil || rt.sim == nil {
		return false
	}
	return rt.sim.Forced(ioa)
}
