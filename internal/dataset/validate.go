package dataset

// The rules a dataset must satisfy before it can be saved (F13.6).
//
// Three of these are the reason the check exists, and none of them is obvious
// from the file:
//
//   - a block's type must belong to its category, or the station answers an ASDU
//     the master decodes as another category;
//   - within one category, one type must be contiguous, because a station
//     answers one ASDU per type block and two blocks of the same type in one
//     category would be two answers for one type — which no master expects;
//   - two blocks in one category may not overlap, and the same address in two
//     different categories is fine: DI 1001 and AI 1001 are different points.

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// ErrInvalid is what every refusal wraps, so a caller can tell a rejected
// dataset from a storage failure.
var ErrInvalid = errors.New("dataset: the dataset does not hold together")

// MaxBlockPoints is the cap on one block (F13.1). It is the size an operator can
// still read in the editor, and it keeps one answer from being unbounded.
const MaxBlockPoints = 1000

// Kind is what sort of problem a refusal is. A screen puts a problem where it
// belongs by reading this rather than by matching on its message, which is
// prose and may be reworded.
type Kind int

// The kinds the editor draws in their own place.
const (
	// KindOther is every problem without a place of its own: overlap, size, a
	// rule that cannot run.
	KindOther Kind = iota
	// KindType is a block whose ASDU type does not belong to its category.
	KindType
	// KindContiguity is one type broken into runs by another inside a category.
	KindContiguity
)

// Problem is one thing wrong with a dataset, said where it is.
type Problem struct {
	// Kind is what sort of problem this is.
	Kind Kind
	// Category and IOA name the place. IOA is zero for a block-level problem
	// that is not about one address.
	Category Category
	IOA      uint32
	// Message is what is wrong, in the editor's words.
	Message string
}

// String renders the problem as one line.
func (p Problem) String() string {
	if p.IOA != 0 {
		return fmt.Sprintf("%s %d: %s", p.Category, p.IOA, p.Message)
	}
	return fmt.Sprintf("%s: %s", p.Category, p.Message)
}

// Validate returns every problem with the dataset, in category and address
// order. An empty result means it can be saved.
//
// All problems, not the first: an operator fixing a dataset one refusal at a
// time, each time pressing save again, is the interaction this avoids.
func Validate(d Dataset) []Problem {
	var out []Problem
	for _, cat := range Categories {
		out = append(out, validateCategory(cat, d.Blocks[cat])...)
	}
	return out
}

// validateCategory checks one category's blocks: type membership, size, overlap,
// and the contiguity of each type.
func validateCategory(cat Category, blocks []Block) []Problem {
	var out []Problem

	for _, b := range blocks {
		if !TypeAllowed(cat, b.Type) {
			out = append(out, Problem{Kind: KindType, Category: cat, Message: fmt.Sprintf(
				"%s 不属于这一类，可用 %s", b.Type, joinTypes(Allowed(cat)))})
			continue
		}
		if b.To < b.From {
			out = append(out, Problem{Category: cat, IOA: b.From, Message: "起止地址颠倒"})
			continue
		}
		if n := int(b.To-b.From) + 1; n > MaxBlockPoints {
			out = append(out, Problem{Category: cat, IOA: b.From, Message: fmt.Sprintf(
				"块内 %d 点，上限 %d", n, MaxBlockPoints)})
		}
		if len(b.Points) != int(b.To-b.From)+1 {
			out = append(out, Problem{Category: cat, IOA: b.From, Message: fmt.Sprintf(
				"块说 %d 点，行有 %d 行", int(b.To-b.From)+1, len(b.Points))})
		}
	}

	// Overlap: two blocks in one category may not cover one address. Sorted by
	// start so a pair is compared once.
	sorted := slices.Clone(blocks)
	slices.SortFunc(sorted, func(a, b Block) int { return cmp.Compare(a.From, b.From) })
	for i := 1; i < len(sorted); i++ {
		prev, cur := sorted[i-1], sorted[i]
		if cur.From <= prev.To {
			out = append(out, Problem{Category: cat, IOA: cur.From, Message: fmt.Sprintf(
				"%d–%d 与 %d–%d 重叠", cur.From, cur.To, prev.From, prev.To)})
		}
	}

	// Contiguity: one type inside one category is one run. A hole of addresses
	// the dataset does not describe is legal — a station that answers 1001–1003
	// and 1012 has a real gap at 1004–1011, and a table built from that answer
	// has to keep it (S8.2). What is illegal is a run broken by another type: the
	// type comes back after an address that belongs to a different one, which is
	// the fingerprint of an address set back to an earlier type (F13.6). Adjacent
	// ranges of one type are illegal too: they could have been one block.
	byType := make(map[TypeID][]Block)
	for _, b := range sorted {
		byType[b.Type] = append(byType[b.Type], b)
	}
	types := make([]TypeID, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	slices.Sort(types)
	for _, t := range types {
		group := byType[t]
		if len(group) < 2 {
			continue
		}
		for i := 1; i < len(group); i++ {
			prev, cur := group[i-1], group[i]
			if cur.From != prev.To+1 && !occupiedBetween(sorted, t, prev.To, cur.From) {
				// A real hole: two separate runs of the same type, which an
				// interrogation can produce and an operator may keep.
				continue
			}
			out = append(out, Problem{
				Kind: KindContiguity, Category: cat, IOA: cur.From,
				Message: fmt.Sprintf("%d–%d 的 %s 与 %d–%d 分开",
					cur.From, cur.To, t, prev.From, prev.To),
			})
		}
	}

	out = append(out, validateRules(cat, blocks)...)
	return out
}

// occupiedBetween reports whether a block of another type covers an address
// strictly between lo and hi. It is what tells a legal hole in one type's run
// from a run another type broke.
func occupiedBetween(blocks []Block, t TypeID, lo, hi uint32) bool {
	for _, b := range blocks {
		if b.Type == t {
			continue
		}
		if b.From <= hi-1 && b.To >= lo+1 {
			return true
		}
	}
	return false
}

// validateRules checks that every rule can run: a period, an operation its
// point's type accepts, and a step that would actually move the value.
func validateRules(cat Category, blocks []Block) []Problem {
	var out []Problem
	seen := make(map[uint32]bool)
	for _, b := range blocks {
		for _, p := range b.Points {
			if seen[p.IOA] {
				out = append(out, Problem{Category: cat, IOA: p.IOA, Message: "同一类里出现了两次"})
			}
			seen[p.IOA] = true
			if p.Rule == nil {
				continue
			}
			out = append(out, validateRule(cat, b.Type, p)...)
		}
	}
	return out
}

// validateRule checks one rule against the type of the block it sits in.
func validateRule(cat Category, t TypeID, p Point) []Problem {
	r := p.Rule
	var out []Problem

	if r.Every <= 0 {
		out = append(out, Problem{Category: cat, IOA: p.IOA, Message: "规则没有周期"})
	}
	switch r.Op {
	case RuleConst:
		// A constant needs no step.
	case RuleToggle:
		// Toggle is a digital operation: an analog value that flips has no
		// meaning, and the picker does not offer it (F13.2).
		if t != TypeMSPNA1 && t != TypeMDPNA1 && t != TypeCSCNA1 && t != TypeCDCNA1 {
			out = append(out, Problem{Category: cat, IOA: p.IOA, Message: "模拟量不能周期翻转"})
		}
	case RuleRamp, RuleWalk:
		if r.Step == 0 {
			out = append(out, Problem{Category: cat, IOA: p.IOA, Message: "步长为 0，值不会变"})
		}
		if t == TypeMSPNA1 || t == TypeMDPNA1 || t == TypeCSCNA1 || t == TypeCDCNA1 {
			out = append(out, Problem{Category: cat, IOA: p.IOA, Message: "开关量不能斜坡或游走"})
		}
	default:
		out = append(out, Problem{Category: cat, IOA: p.IOA, Message: fmt.Sprintf("未知的规则 %q", r.Op)})
	}
	return out
}

// joinTypes renders a type list for a message.
func joinTypes(types []TypeID) string {
	out := ""
	for i, t := range types {
		if i > 0 {
			out += " / "
		}
		out += string(t)
	}
	return out
}

// Check is Validate as an error: nil when the dataset holds together, and one
// error naming the first problem otherwise. A caller that shows every problem
// calls Validate; a caller that only has to refuse calls this.
func Check(d Dataset) error {
	problems := Validate(d)
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrInvalid, problems[0])
}
