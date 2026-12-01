package plan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestParsePlan pins the document model: every step type of F8.1 decodes, the
// label and the name survive, and the registry order is the order the plan
// wrote.
func TestParsePlan(t *testing.T) {
	const text = `
name: switch round trip
description: |
  Interrogate, prove the point is open, close it, and prove it moved.
steps:
  - name: dial
    connect:
      addr: 127.0.0.1:2404
      ca: 3
      timeout: 5s
  - send:
      interrogation:
        qoi: 20
  - send:
      counter_interrogation:
        group: 1
        freeze: true
  - send:
      read:
        ioa: 100
  - send:
      single:
        ioa: 100
        value: on
        select_before_execute: true
  - send:
      double:
        ioa: 200
        value: off
  - send:
      step:
        ioa: 300
        value: 2
  - send:
      setpoint:
        ioa: 400
        value: 21.5
        encoding: float
  - send:
      hex: "68 0e 2d 01 03 00 01 00 64 00 00 00 00 00"
      timeout: 2s
  - assert:
      ioa: 100
      value: off
  - wait:
      ioa: 100
      value: on
      timeout: 1s
  - assert:
      ioa: 501
      counter:
        exactly: 4321
  - wait:
      ioa: 501
      counter:
        at_least: 1
  - delay: 500ms
  - disconnect: {}
`
	p, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if p.Name != "switch round trip" {
		t.Errorf("name = %q, want the document's own name", p.Name)
	}
	if !strings.HasPrefix(p.Description, "Interrogate, prove") {
		t.Errorf("description = %q, want the block scalar", p.Description)
	}
	want := []Kind{
		KindConnect, KindSend, KindSend, KindSend, KindSend, KindSend, KindSend, KindSend,
		KindSend, KindAssert, KindWait, KindAssert, KindWait, KindDelay, KindDisconnect,
	}
	if p.Len() != len(want) {
		t.Fatalf("plan holds %d steps, want %d", p.Len(), len(want))
	}
	for i := range want {
		if got := p.steps[i].step.Kind(); got != want[i] {
			t.Errorf("step %d is %s, want %s", i+1, got, want[i])
		}
	}
	if got := p.steps[0].name; got != "dial" {
		t.Errorf("step 1 label = %q, want the name the document gave it", got)
	}

	// The connect step's body reached the step, not only the decoder.
	conn, ok := p.steps[0].step.(*connectStep)
	if !ok {
		t.Fatalf("step 1 runs as %T, want the connect step", p.steps[0].step)
	}
	if conn.Addr != "127.0.0.1:2404" || conn.CA != 3 || conn.Timeout != 5*time.Second {
		t.Errorf("connect step = %+v, want the address, common address and timeout as written", conn)
	}
	// A regulating step command keeps its own two-bit value: 2 is "higher".
	step, ok := p.steps[6].step.(*sendStep)
	if !ok || step.Step == nil || step.Step.Value == nil || *step.Step.Value != 2 {
		t.Fatalf("step 7 carries %+v, want the step command of 2", p.steps[6].step)
	}
	// A delay is one duration written as a duration.
	delay, ok := p.steps[13].step.(*delayStep)
	if !ok || delay.d != 500*time.Millisecond {
		t.Fatalf("step 14 runs as %T (%v), want a 500ms delay", p.steps[13].step, delay)
	}
}

// TestParseNamesPlanAfterFile pins the fallback: a plan with no name is known by
// the file it came from, which is what the summary line prints.
func TestParseNamesPlanAfterFile(t *testing.T) {
	path := t.TempDir() + "/switch.yaml"
	writeFile(t, path, "steps:\n  - delay: 1s\n")
	p, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if p.Name != "switch" {
		t.Errorf("name = %q, want the file name without its extension", p.Name)
	}
}

// TestParseRefusesUnknownStepType is the registry's reason for existing: a
// misspelt step is refused by the name it was written under, with the types that
// would have worked.
func TestParseRefusesUnknownStepType(t *testing.T) {
	_, err := Parse([]byte("steps:\n  - connect:\n      addr: 127.0.0.1:2404\n  - frobnicate:\n      ioa: 1\n"))
	if err == nil {
		t.Fatal("a plan with an unknown step type parsed")
	}
	for _, want := range []string{`unknown step type "frobnicate"`, "step 2", "connect, send, wait, assert, delay, disconnect"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}

// TestParseRefusesUnknownKeys pins strict decoding: a key nobody reads is an
// error, so a typo cannot turn into a step that silently does nothing. The
// position is the step's own line, because that is where the typo was written.
func TestParseRefusesUnknownKeys(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{{
		name: "document",
		text: "name: plan\nstrps:\n  - delay: 1s\n",
		want: []string{"line 2", "strps"},
	}, {
		name: "step body",
		text: "steps:\n  - connect:\n      addr: 127.0.0.1:2404\n      adr: 127.0.0.1:2405\n",
		want: []string{"step 1", "adr"},
	}, {
		name: "send payload",
		text: "steps:\n  - send:\n      read:\n        ioa: 100\n        qoi: 20\n",
		want: []string{"step 1", "qoi"},
	}, {
		name: "condition",
		text: "steps:\n  - assert:\n      ioa: 100\n      value: on\n      conta: 1\n",
		want: []string{"step 1", "conta"},
	}, {
		name: "counter",
		text: "steps:\n  - assert:\n      ioa: 100\n      counter:\n        least: 1\n",
		want: []string{"step 1", "least"},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.text))
			if err == nil {
				t.Fatal("a plan with an unknown key parsed")
			}
			for _, want := range c.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

// TestParseRefusesSyntaxErrorWithPosition pins the first thing a plan has to pass:
// a document that does not parse is a position, and nothing else happens.
func TestParseRefusesSyntaxErrorWithPosition(t *testing.T) {
	// A tab cannot indent YAML, and the decoder says so on the line it is on.
	_, err := Parse([]byte("name: broken\nsteps:\n  - connect:\n\t  addr: 127.0.0.1:2404\n"))
	if err == nil {
		t.Fatal("a plan with a syntax error parsed")
	}
	if !strings.Contains(err.Error(), "line 4") {
		t.Fatalf("error %q does not name line 4", err)
	}
	if strings.Contains(err.Error(), "yaml:") {
		t.Errorf("error %q still carries yaml's own prefix", err)
	}
}

// TestParseRefusesInvalidSteps pins the validation every step type runs before a
// run starts: each refusal names the step by index, its line and its type, which
// is where the reader has to look.
func TestParseRefusesInvalidSteps(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{{
		name: "no steps",
		text: "name: empty\nsteps: []\n",
		want: []string{"no steps"},
	}, {
		name: "no steps at all",
		text: "name: empty\n",
		want: []string{"no steps"},
	}, {
		name: "connect without addr",
		text: "steps:\n  - connect:\n      ca: 1\n",
		want: []string{"step 1", "line 2", "connect", "addr"},
	}, {
		name: "send with no payload",
		text: "steps:\n  - send:\n      timeout: 1s\n",
		want: []string{"step 1", "send", "needs one of"},
	}, {
		name: "send with two payloads",
		text: "steps:\n  - send:\n      read:\n        ioa: 1\n      interrogation: {}\n",
		want: []string{"step 1", "one payload", "read", "interrogation"},
	}, {
		name: "read without ioa",
		text: "steps:\n  - send:\n      read:\n        ioa: 0\n",
		want: []string{"step 1", "read", "ioa"},
	}, {
		name: "single without value",
		text: "steps:\n  - send:\n      single:\n        ioa: 100\n",
		want: []string{"step 1", "single", "value"},
	}, {
		name: "single with a word that is not a state",
		text: "steps:\n  - send:\n      single:\n        ioa: 100\n        value: maybe\n",
		want: []string{"step 1", "maybe"},
	}, {
		name: "double with a state out of range",
		text: "steps:\n  - send:\n      double:\n        ioa: 200\n        value: 7\n",
		want: []string{"step 1", "7"},
	}, {
		name: "step command out of range",
		text: "steps:\n  - send:\n      step:\n        ioa: 300\n        value: 7\n",
		want: []string{"step 1", "0..3"},
	}, {
		name: "setpoint without value",
		text: "steps:\n  - send:\n      setpoint:\n        ioa: 400\n",
		want: []string{"step 1", "setpoint", "value"},
	}, {
		name: "setpoint with an unknown encoding",
		text: "steps:\n  - send:\n      setpoint:\n        ioa: 400\n        value: 1\n        encoding: bool\n",
		want: []string{"step 1", "float, scaled or normalized"},
	}, {
		name: "normalized setpoint outside its fraction",
		text: "steps:\n  - send:\n      setpoint:\n        ioa: 400\n        value: 2.5\n        encoding: normalized\n",
		want: []string{"step 1", "-1..1"},
	}, {
		name: "counter group outside the qualifier",
		text: "steps:\n  - send:\n      counter_interrogation:\n        group: 9\n",
		want: []string{"step 1", "计数器组"},
	}, {
		name: "hex with no text",
		text: "steps:\n  - send:\n      hex: \"  \"\n",
		want: []string{"step 1", "hex"},
	}, {
		name: "assert without value or counter",
		text: "steps:\n  - assert:\n      ioa: 100\n",
		want: []string{"step 1", "assert", "value or a counter"},
	}, {
		name: "assert with an empty value",
		text: "steps:\n  - assert:\n      ioa: 100\n      value: \"  \"\n",
		want: []string{"step 1", "empty value"},
	}, {
		name: "assert with both",
		text: "steps:\n  - assert:\n      ioa: 100\n      value: on\n      counter:\n        exactly: 1\n",
		want: []string{"step 1", "not both"},
	}, {
		name: "counter without a bound",
		text: "steps:\n  - assert:\n      ioa: 100\n      counter: {}\n",
		want: []string{"step 1", "exactly or at_least"},
	}, {
		name: "counter with both bounds",
		text: "steps:\n  - assert:\n      ioa: 100\n      counter:\n        exactly: 1\n        at_least: 1\n",
		want: []string{"step 1", "not both"},
	}, {
		name: "delay with no duration",
		text: "steps:\n  - delay: 0s\n",
		want: []string{"step 1", "delay", "positive duration"},
	}, {
		name: "two types in one step",
		text: "steps:\n  - delay: 1s\n    disconnect: {}\n",
		want: []string{"step 1", "one type"},
	}, {
		name: "a step that is not a mapping",
		text: "steps:\n  - 42\n",
		want: []string{"step 1", "mapping"},
	}, {
		name: "a step with no type",
		text: "steps:\n  - name: nothing\n",
		want: []string{"step 1", "no step type"},
	}, {
		name: "a label that is not a scalar",
		text: "steps:\n  - name:\n      inner: x\n    delay: 1s\n",
		want: []string{"step 1", "name"},
	}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse([]byte(c.text))
			if err == nil {
				t.Fatal("an invalid plan parsed")
			}
			for _, want := range c.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

// TestParseRefusesEmptyAndMultiple pins the two documents that are not one plan:
// an empty file and a file holding two plans.
func TestParseRefusesEmptyAndMultiple(t *testing.T) {
	if _, err := Parse(nil); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("an empty document = %v, want a refusal naming it", err)
	}
	_, err := Parse([]byte("steps:\n  - delay: 1s\n---\nsteps:\n  - delay: 1s\n"))
	if err == nil || !strings.Contains(err.Error(), "more than one document") {
		t.Fatalf("two documents = %v, want a refusal naming them", err)
	}
}

// TestLoadRefusesMissingFile pins the error a run reports before it connects: the
// file, not a step.
func TestLoadRefusesMissingFile(t *testing.T) {
	if _, err := Load(t.TempDir() + "/absent.yaml"); err == nil {
		t.Fatal("loading a missing plan succeeded")
	}
}

// TestPlanNeedsNoWindow pins F8.2's headless requirement where it can be checked:
// the dependency graph of this package must not reach the window runtime, which is
// what lets a plan run with no display.
func TestPlanNeedsNoWindow(t *testing.T) {
	deps := depsOf(t, importPath)
	if len(deps) == 1 && deps[0] == "" {
		t.Skip("go list returned no packages")
	}
	sawSelf := false
	for _, dep := range deps {
		if dep == importPath {
			sawSelf = true
		}
		if dep == "github.com/egoist/mygo" || strings.HasPrefix(dep, "github.com/egoist/mygo/") {
			t.Fatalf("the plan package depends on the window runtime: %s", dep)
		}
	}
	if !sawSelf {
		t.Fatalf("go list did not list %s, so the check proved nothing: %v", importPath, deps)
	}
}

// TestDocumentedExampleIsAPlan keeps docs/plan-format.md honest: every plan it
// shows is one a reader will copy, so every one of them has to parse and
// validate, and the complete example has to stay complete.
func TestDocumentedExampleIsAPlan(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "plan-format.md"))
	if err != nil {
		t.Fatalf("read the plan format: %v", err)
	}
	blocks := yamlBlocks(string(data))
	if len(blocks) == 0 {
		t.Fatal("the plan format shows no plan")
	}
	longest := 0
	for i, block := range blocks {
		p, err := Parse([]byte(block))
		if err != nil {
			t.Fatalf("block %d of the plan format does not parse: %v\n%s", i+1, err, block)
		}
		longest = max(longest, p.Len())
	}
	if longest < 10 {
		t.Fatalf("the longest documented plan has %d steps, want the complete example", longest)
	}
}

// yamlBlocks returns the fenced yaml blocks of a markdown document.
func yamlBlocks(markdown string) []string {
	const fence = "```yaml"
	var out []string
	for rest := markdown; ; {
		start := strings.Index(rest, fence)
		if start < 0 {
			return out
		}
		rest = rest[start+len(fence):]
		end := strings.Index(rest, "```")
		if end < 0 {
			return out
		}
		out = append(out, strings.TrimSpace(rest[:end]))
		rest = rest[end+len("```"):]
	}
}

// TestParseKeepsEveryPayloadKeyDocumented keeps the registry of send payloads and
// the message that lists them from drifting apart.
func TestParseKeepsEveryPayloadKeyDocumented(t *testing.T) {
	s := new(sendStep)
	keys := payloadKeys()
	if len(keys) != 8 {
		t.Fatalf("payloadKeys names %d payloads, want the 8 a send step can carry", len(keys))
	}
	all := strings.Join(keys, ", ")
	err := s.Validate()
	if err == nil || !strings.Contains(err.Error(), all) {
		t.Fatalf("a send step with no payload = %v, want a refusal listing %q", err, all)
	}
	// Every documented key is a field of the step, so a payload cannot be
	// documented and unreachable.
	for _, key := range keys {
		if !hasYAMLKey(t, s, key) {
			t.Errorf("payload %q is documented but is not a field of sendStep", key)
		}
	}
}
