package dataset

// Turning an interrogation answer into a dataset (F5.5, S8.2).
//
// What a master learns from a station is a list of objects grouped by type: which
// type, which addresses, what the value is. That is exactly a dataset's blocks,
// with the rules empty — a point table is a dataset nothing moves. There is no
// second kind of store for it, which is what F5.5 means by "no second library".

import (
	"cmp"
	"fmt"
	"slices"
)

// Observation is one object an interrogation answered: enough to describe it, not
// enough to be a point yet.
type Observation struct {
	// Type is the dataset's own name for the type, so a reader needs no protocol
	// import and a file from an older build still maps.
	Type    TypeID
	IOA     uint32
	Value   string
	Quality uint8
}

// FromObservations builds a point table from what a station answered.
//
// One block per run of addresses of one type: a station that answers 1001–1010
// and then 1012 of the same type has a gap at 1011, and a block that spanned it
// would claim a point the station never mentioned. Two runs, two blocks, and the
// contiguity check then passes because the types are the same only once.
func FromObservations(name string, rows []Observation) (Dataset, error) {
	if len(rows) == 0 {
		return Dataset{}, fmt.Errorf("%w: nothing was observed", ErrInvalid)
	}

	sorted := slices.Clone(rows)
	slices.SortFunc(sorted, func(a, b Observation) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.IOA, b.IOA))
	})

	d := Dataset{Name: name, Blocks: map[Category][]Block{}}
	for i := 0; i < len(sorted); {
		start := i
		// The run continues while the type holds and the addresses are adjacent.
		for i+1 < len(sorted) && sorted[i+1].Type == sorted[start].Type &&
			sorted[i+1].IOA == sorted[i].IOA+1 {
			i++
		}
		end := i
		i++

		cat, ok := CategoryOf(sorted[start].Type)
		if !ok {
			// A type no category accepts is a station answering something this
			// build does not describe; refusing beats writing a file that fails
			// validation on the next load.
			return Dataset{}, fmt.Errorf("%w: %s belongs to no category",
				ErrInvalid, sorted[start].Type)
		}

		block := Block{
			Type: sorted[start].Type,
			From: sorted[start].IOA,
			To:   sorted[end].IOA,
		}
		block.Points = make([]Point, 0, end-start+1)
		for _, o := range sorted[start : end+1] {
			block.Points = append(block.Points, Point{IOA: o.IOA, Value: o.Value, Quality: o.Quality})
		}
		d.Blocks[cat] = append(d.Blocks[cat], block)
	}

	if problems := Validate(d); len(problems) > 0 {
		return Dataset{}, fmt.Errorf("%w: %s", ErrInvalid, problems[0])
	}
	return d, nil
}
