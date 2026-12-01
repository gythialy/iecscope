// Package plan is F8.1 and F8.2: a test plan written in YAML, and a runner that
// executes it headlessly against a session.
//
// The document is decoded strictly, so a key nobody reads is an error rather
// than a line that silently does nothing, and every step type is looked up in a
// registry, so a misspelt step is refused by name instead of being skipped. The
// plan is read and checked to the end before the first step runs: a syntax error
// is a position, never a half-executed run.
//
// Nothing here imports the window runtime: a plan runs with no display and no
// window, which is what lets CI use it.
package plan

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Kind is a step type: the key one step of a plan is written under.
type Kind string

// The step types a plan can carry.
const (
	// KindConnect dials the outstation the following steps talk to.
	KindConnect Kind = "connect"
	// KindSend puts one request on the wire.
	KindSend Kind = "send"
	// KindWait blocks until a value or a counter reaches what the plan expects.
	KindWait Kind = "wait"
	// KindAssert checks a value or a counter once, without waiting.
	KindAssert Kind = "assert"
	// KindDelay waits out a plain duration.
	KindDelay Kind = "delay"
	// KindDisconnect closes the connection.
	KindDisconnect Kind = "disconnect"
)

// step is one executable step. A step is its own YAML body: decoding the body of
// `connect:` writes straight into the value that runs the step, so there is no
// second model to keep in step with the first.
type step interface {
	// Kind is the step type the plan wrote.
	Kind() Kind
	// Validate refuses a step that could not run, before anything connects.
	Validate() error
	// exec performs the step against the runner and returns the one line the
	// run log shows. An error stops the plan at this step.
	exec(ctx context.Context, r *Runner) (string, error)
	// body is where the YAML body of the step decodes to.
	body() any
}

// kinds is the registry: a step's key is looked up here before anything inside
// it is read, which is what makes an unknown step type a refusal by name.
var kinds = map[Kind]func() step{
	KindConnect:    func() step { return new(connectStep) },
	KindSend:       func() step { return new(sendStep) },
	KindWait:       func() step { return new(waitStep) },
	KindAssert:     func() step { return new(assertStep) },
	KindDelay:      func() step { return new(delayStep) },
	KindDisconnect: func() step { return new(disconnectStep) },
}

// kindList is the registry in the order a plan writes it. The map above answers
// "is this a step type"; this slice is what a refusal reads out, in a stable
// order rather than Go's.
var kindList = []Kind{KindConnect, KindSend, KindWait, KindAssert, KindDelay, KindDisconnect}

// kindNames renders the registry for an error message.
func kindNames() string {
	names := make([]string, len(kindList))
	for i, k := range kindList {
		names[i] = string(k)
	}
	return strings.Join(names, ", ")
}

// Plan is one parsed and validated test plan.
type Plan struct {
	// Name is the plan's own name, or the file's when the document carries
	// none.
	Name string
	// Description is what the plan is for.
	Description string

	steps []stepEntry
}

// Len reports how many steps the plan has.
func (p *Plan) Len() int { return len(p.steps) }

// stepEntry is one step plus the label the document gave it.
type stepEntry struct {
	name string
	step step
}

// document is the YAML shape of a plan. The steps stay as nodes: which type a
// step is has to be read before its body can be decoded, and only the registry
// knows the types.
type document struct {
	Name        string      `yaml:"name"`
	Description string      `yaml:"description"`
	Steps       []yaml.Node `yaml:"steps"`
}

// Load reads one plan file and validates it.
func Load(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	p, err := parse(path, data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// Parse decodes and validates one plan document held in memory.
func Parse(data []byte) (*Plan, error) { return parse("", data) }

// parse is Load and Parse with the file name, which only names the plan when the
// document does not.
func parse(path string, data []byte) (*Plan, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	// A misspelt key is a mistake to report, not a key to ignore: without this,
	// `asssert:` reads as a step the plan does not have and the run says
	// nothing about it.
	dec.KnownFields(true)

	var doc document
	if err := dec.Decode(&doc); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("the plan is empty")
		}
		return nil, yamlError(err)
	}
	// One file is one plan: a second document is a mistake, not more steps.
	var extra yaml.Node
	switch err := dec.Decode(&extra); {
	case err == nil:
		return nil, errors.New("the file holds more than one document")
	case !errors.Is(err, io.EOF):
		return nil, yamlError(err)
	}

	p := &Plan{Name: strings.TrimSpace(doc.Name), Description: strings.TrimSpace(doc.Description)}
	if p.Name == "" && path != "" {
		base := filepath.Base(path)
		p.Name = strings.TrimSuffix(base, filepath.Ext(base))
	}

	// Every step is decoded and validated before any of them runs: a plan with a
	// broken third step must never have run its first two.
	for i := range doc.Steps {
		node := &doc.Steps[i]
		entry, err := decodeStep(node)
		if err != nil {
			return nil, fmt.Errorf("step %d (line %d): %w", i+1, node.Line, err)
		}
		if err := entry.step.Validate(); err != nil {
			return nil, fmt.Errorf("step %d (line %d, %s): %w", i+1, node.Line, entry.step.Kind(), err)
		}
		p.steps = append(p.steps, entry)
	}
	if len(p.steps) == 0 {
		return nil, errors.New("the plan has no steps")
	}
	return p, nil
}

// decodeStep reads one step: a mapping carrying an optional label and exactly
// one registered type.
func decodeStep(node *yaml.Node) (stepEntry, error) {
	if node.Kind != yaml.MappingNode {
		return stepEntry{}, fmt.Errorf("a step is a mapping of one type, not %s", nodeKind(node))
	}
	var entry stepEntry
	var kind Kind
	var body *yaml.Node
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		// The label is the one key that is not a type, so it is the one key read
		// here rather than looked up in the registry.
		if key.Value == "name" {
			if err := value.Decode(&entry.name); err != nil {
				return stepEntry{}, fmt.Errorf("name: %w", yamlError(err))
			}
			entry.name = strings.TrimSpace(entry.name)
			continue
		}
		k := Kind(key.Value)
		if _, ok := kinds[k]; !ok {
			return stepEntry{}, fmt.Errorf("unknown step type %q; a step is one of %s", key.Value, kindNames())
		}
		if kind != "" {
			return stepEntry{}, fmt.Errorf("a step is one type, not %q and %q", kind, k)
		}
		kind, body = k, value
	}
	if kind == "" {
		return stepEntry{}, fmt.Errorf("no step type; a step is one of %s", kindNames())
	}
	s := kinds[kind]()
	if err := decodeBody(body, s.body()); err != nil {
		return stepEntry{}, fmt.Errorf("%s: %w", kind, err)
	}
	entry.step = s
	return entry, nil
}

// decodeBody reads a step's body strictly. yaml.Node.Decode has no strict mode
// of its own, so the body is written back out and read with a decoder that has
// one: that is what makes a typo inside a step an error instead of a default.
func decodeBody(node *yaml.Node, into any) error {
	raw, err := yaml.Marshal(node)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil && !errors.Is(err, io.EOF) {
		return yamlError(err)
	}
	return nil
}

// nodeKind names what a node holds, for the error a malformed step earns.
func nodeKind(node *yaml.Node) string {
	switch node.Kind {
	case yaml.DocumentNode:
		return "a document"
	case yaml.SequenceNode:
		return "a list"
	case yaml.MappingNode:
		return "a mapping"
	case yaml.ScalarNode:
		if node.Tag == "!!null" {
			return "an empty value"
		}
		return fmt.Sprintf("the scalar %q", node.Value)
	case yaml.AliasNode:
		return "an alias"
	default:
		return "an unknown node"
	}
}

// yamlError drops yaml's own prefix so the message reads as one sentence of
// ours: `yaml: line 4:` is the position, and the caller already named the file.
func yamlError(err error) error {
	return errors.New(strings.TrimPrefix(err.Error(), "yaml: "))
}
