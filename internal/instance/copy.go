package instance

// Copying a dataset into an instance (F13.4, S6.4).
//
// The copy is the whole point of the library: an operator builds one device
// description and three machines, then changes the description without changing
// the three machines already standing in the room. What makes that true is that
// the instance owns its own slices — no block, point or rule here points into
// the library.

import (
	"fmt"

	"github.com/gythialy/iecscope/internal/dataset"
)

// FromDataset is the point table and rules an instance gets when it copies a
// dataset. It is a deep copy: editing the library afterwards touches nothing
// this returns.
func FromDataset(d dataset.Dataset) (blocks []Block, rules []Rule) {
	cats := []dataset.Category{dataset.AI, dataset.AO, dataset.DI, dataset.DO}
	for _, cat := range cats {
		for _, b := range d.Blocks[cat] {
			nb := Block{Type: string(b.Type), From: b.From, To: b.To}
			nb.Points = make([]Point, 0, len(b.Points))
			for _, p := range b.Points {
				np := Point{IOA: p.IOA, Name: p.Name, Value: p.Value, Quality: p.Quality}
				if p.Rule != nil {
					r := Rule{
						IOA: p.Rule.IOA, Every: p.Rule.Every,
						Op: string(p.Rule.Op), Step: p.Rule.Step, Fixed: p.Rule.Fixed,
					}
					np.Rule = &r
					rules = append(rules, r)
				}
				nb.Points = append(nb.Points, np)
			}
			blocks = append(blocks, nb)
		}
	}
	return blocks, rules
}

// Import copies a dataset into an instance's spec. The name is recorded as where
// the table came from — provenance, not a reference: the instance does not read
// the library again.
func Import(spec *Spec, d dataset.Dataset) error {
	if spec == nil {
		return fmt.Errorf("%w: no spec to import into", ErrSpec)
	}
	if spec.Role != Slave {
		return fmt.Errorf("%w: only a station has a point table", ErrSpec)
	}
	blocks, rules := FromDataset(d)
	spec.Blocks = blocks
	spec.Rules = rules
	spec.Dataset = d.Name
	return nil
}

// Reimport replaces a running or idle instance's table with a fresh copy of the
// library entry. The ledger is not touched: what the connection saw stays on
// record, only the device description changes (F13.4).
func (m *Manager) Reimport(id string, d dataset.Dataset) error {
	blocks, rules := FromDataset(d)
	if len(blocks) == 0 {
		return fmt.Errorf("%w: %q holds no points", ErrSpec, d.Name)
	}

	m.mu.Lock()
	inst := m.findByID(id)
	if inst == nil {
		m.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if inst.State.Running() {
		m.mu.Unlock()
		return fmt.Errorf("%w: %s is %s", ErrRunning, inst.Spec.Name, inst.State)
	}
	inst.Spec.Blocks = blocks
	inst.Spec.Rules = rules
	inst.Spec.Dataset = d.Name
	err := m.persist()
	m.mu.Unlock()
	return err
}

// DatasetHint is what the settings drawer says about where an instance's table
// came from (S6.4). It is the answer to "I changed the library, why did nothing
// happen", so it is a sentence rather than the bare name.
func (i Instance) DatasetHint() string {
	if i.Spec.Dataset == "" {
		return ""
	}
	return i.Spec.Dataset
}
