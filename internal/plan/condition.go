package plan

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gythialy/iecscope/internal/objects"
	"github.com/gythialy/iecscope/internal/session"
)

// condition is what an assert or a wait checks: one information object address,
// read either as a process value or as a counter.
//
// The two steps share it so that "the object at IOA 100 is off" means the same
// thing whether it is checked once or waited for, and so that the failing line
// reads the same either way.
type condition struct {
	IOA     uint32        `yaml:"ioa"`
	Value   *string       `yaml:"value"`
	Counter *counterMatch `yaml:"counter"`
}

// counterMatch is the counter form of a condition: the reading at the address is
// exactly N, or at least N.
type counterMatch struct {
	Exactly *int32 `yaml:"exactly"`
	AtLeast *int32 `yaml:"at_least"`
}

// validate refuses a condition that could not be checked.
func (c condition) validate() error {
	if c.IOA == 0 {
		return fmt.Errorf("a condition needs an ioa")
	}
	switch {
	case c.Value != nil && c.Counter != nil:
		return fmt.Errorf("a condition is a value or a counter, not both")
	case c.Value == nil && c.Counter == nil:
		return fmt.Errorf("a condition needs a value or a counter")
	}
	if c.Value != nil && strings.TrimSpace(*c.Value) == "" {
		return fmt.Errorf("a condition with an empty value compares with nothing")
	}
	if c.Counter == nil {
		return nil
	}
	switch {
	case c.Counter.Exactly != nil && c.Counter.AtLeast != nil:
		return fmt.Errorf("a counter condition is exactly or at_least, not both")
	case c.Counter.Exactly == nil && c.Counter.AtLeast == nil:
		return fmt.Errorf("a counter condition needs exactly or at_least")
	}
	return nil
}

// expect renders what the condition asks for, for the expected-versus-actual
// line a failure prints.
func (c condition) expect() string {
	if c.Counter == nil {
		return strings.TrimSpace(*c.Value)
	}
	if c.Counter.Exactly != nil {
		return fmt.Sprintf("counter exactly %d", *c.Counter.Exactly)
	}
	return fmt.Sprintf("counter at least %d", *c.Counter.AtLeast)
}

// observe reads the session now and reports what it holds at the address,
// rendered for a reader, plus whether that satisfies the condition.
func (c condition) observe(sess *session.Session) (string, bool) {
	if c.Counter != nil {
		reading, found := sess.Counter(c.IOA)
		if !found {
			return "absent", false
		}
		actual := strconv.FormatInt(int64(reading.Count), 10)
		if c.Counter.Exactly != nil {
			return actual, reading.Count == *c.Counter.Exactly
		}
		return actual, reading.Count >= *c.Counter.AtLeast
	}
	entry, found := sess.Objects().Get(c.IOA)
	if !found {
		return "absent", false
	}
	return valueLabel(entry), matches(*c.Value, entry.Value)
}

// mismatch is the one line a failed assert or a timed-out wait prints: what the
// plan expected next to what the session actually held.
func (c condition) mismatch(actual string) string {
	return fmt.Sprintf("ioa %d: expected %s, actual %s", c.IOA, c.expect(), actual)
}

// held is the one line a satisfied condition prints.
func (c condition) held(actual string) string {
	return fmt.Sprintf("ioa %d = %s", c.IOA, actual)
}

// valueLabel renders what the session holds with the word the app uses and its
// English spelling side by side when they differ: a plan written in English and
// a table drawn in Chinese have to mean the same thing, and a failure has to
// show both.
func valueLabel(e objects.Entry) string {
	if e.Value == "" {
		return "absent"
	}
	if norm := normalize(e.Value); norm != strings.ToLower(e.Value) {
		return fmt.Sprintf("%s (%s)", e.Value, norm)
	}
	return e.Value
}

// matches compares the value a plan wrote with the value the session holds.
// Numbers compare numerically, so 21.5 and 21.50 agree, and the words the app
// spells for a two-state point agree with their English spellings.
func matches(want, got string) bool {
	want, got = strings.TrimSpace(want), strings.TrimSpace(got)
	if wf, err := strconv.ParseFloat(want, 64); err == nil {
		if gf, err := strconv.ParseFloat(got, 64); err == nil {
			return wf == gf || math.Abs(wf-gf) <= 1e-9*math.Max(math.Abs(wf), math.Abs(gf))
		}
	}
	return normalize(want) == normalize(got)
}

// states maps the words this app draws for a two-state point onto one spelling.
// The plan and the value table have to agree, and they are written in different
// languages.
var states = map[string]string{
	"合": "on", "通": "on", "on": "on", "true": "on", "yes": "on",
	"分": "off", "断": "off", "off": "off", "false": "off", "no": "off",
	"中间": "middle", "middle": "middle",
	"不确定": "indeterminate", "indeterminate": "indeterminate",
}

// normalize folds a value to the spelling comparisons use. A word the state
// table does not know is compared as written, lower-cased, so a plan can name a
// rendering this app never produced and still get a usable mismatch.
func normalize(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if word, ok := states[v]; ok {
		return word
	}
	return v
}
