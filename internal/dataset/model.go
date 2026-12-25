// Package dataset owns the device descriptions an instance is built from: a
// table of information objects grouped by category into type blocks, with the
// change rules that move them (F13.1–F13.6).
//
// A dataset is the only place a point's shape is described. An instance copies
// one when it is created and never follows the library afterwards (F13.4): that
// is what lets an operator change a library entry without changing three
// machines that were built from it earlier.
package dataset

import (
	"fmt"
	"strings"
	"time"

	gstation "github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/sim"
)

// Category is one of the four information object categories. The four are
// separate namespaces: DI 1001 and AI 1001 are two different points, and the
// protocol says so by giving them different types.
type Category string

// The four categories.
const (
	AI Category = "AI"
	AO Category = "AO"
	DI Category = "DI"
	DO Category = "DO"
)

// Categories is the order the editor draws its tabs in: analog before digital,
// measured before controlled.
var Categories = []Category{AI, AO, DI, DO}

// Valid reports whether the word is one of the four.
func (c Category) Valid() bool {
	for _, k := range Categories {
		if c == k {
			return true
		}
	}
	return false
}

// RuleOp is what a rule does to its point each time it fires.
type RuleOp string

// The operations a rule can perform (F13.2).
const (
	RuleConst  RuleOp = "const"
	RuleToggle RuleOp = "toggle"
	RuleRamp   RuleOp = "ramp"
	RuleWalk   RuleOp = "walk"
)

// Rule moves one point on a period.
type Rule struct {
	// IOA is the point the rule moves.
	IOA uint32 `json:"ioa"`
	// Every is the period in nanoseconds. Zero is refused: it would fire
	// forever in one wake.
	Every int64 `json:"every"`
	// Op is what happens each time.
	Op RuleOp `json:"op"`
	// Step is the ramp or walk increment.
	Step float64 `json:"step,omitempty"`
	// Fixed is the constant value.
	Fixed float64 `json:"fixed,omitempty"`
}

// Point is one information object in a block.
type Point struct {
	IOA uint32 `json:"ioa"`
	// Name is what the operator calls it; empty is allowed and drawn as the
	// address.
	Name string `json:"name,omitempty"`
	// Value is the initial value, as the category's type holds it. It is kept
	// as text so a dataset file stays readable and a wrong value is refused at
	// load rather than at arrival.
	Value string `json:"value,omitempty"`
	// Quality is the initial quality word. Zero is good.
	Quality uint8 `json:"quality,omitempty"`
	// Rule, if set, is what moves this point.
	Rule *Rule `json:"rule,omitempty"`
}

// Block is one type block: an ASDU type and the addresses it covers.
//
// One block is one ASDU in an interrogation answer (F13.5), which is why the
// block — not the category — is the unit the station answers in.
type Block struct {
	Type TypeID `json:"type"`
	From uint32 `json:"from"`
	To   uint32 `json:"to"`
	// Points is the rows the block holds, ascending by IOA. It is filled from
	// From..To on creation and then edited in place.
	Points []Point `json:"points"`
}

// Len is how many objects the block answers with.
func (b Block) Len() int { return len(b.Points) }

// Dataset is a named device description: four categories of type blocks, each
// block's points, and the rules those points carry.
type Dataset struct {
	Name string `json:"name"`
	// Blocks are grouped by category in Categories order. A category with no
	// blocks is absent rather than empty (F13.1: an empty category is not
	// written to the file).
	Blocks map[Category][]Block `json:"blocks"`
	// Updated is the modification time in RFC 3339, for the library entry.
	Updated string `json:"updated,omitempty"`
}

// Clone returns a deep copy. An instance gets one of these, so editing the
// library afterwards touches nothing the instance holds (F13.4).
func (d Dataset) Clone() Dataset {
	out := Dataset{Name: d.Name, Updated: d.Updated}
	if d.Blocks != nil {
		out.Blocks = make(map[Category][]Block, len(d.Blocks))
		for cat, blocks := range d.Blocks {
			cp := make([]Block, len(blocks))
			for i, b := range blocks {
				cp[i] = b.Clone()
			}
			out.Blocks[cat] = cp
		}
	}
	return out
}

// Clone returns a block whose points are its own.
func (b Block) Clone() Block {
	out := b
	out.Points = make([]Point, len(b.Points))
	for i, p := range b.Points {
		out.Points[i] = p.Clone()
	}
	return out
}

// Clone returns a point whose rule is its own.
func (p Point) Clone() Point {
	out := p
	if p.Rule != nil {
		r := *p.Rule
		out.Rule = &r
	}
	return out
}

// Summary counts what the library entry shows: how many categories have blocks,
// how many points and blocks there are, and how many rules they carry.
type Summary struct {
	Categories int
	Points     int
	Blocks     int
	Rules      int
}

// Summary counts the dataset.
func (d Dataset) Summary() Summary {
	var s Summary
	for _, cat := range Categories {
		blocks := d.Blocks[cat]
		if len(blocks) == 0 {
			continue
		}
		s.Categories++
		s.Blocks += len(blocks)
		for _, b := range blocks {
			s.Points += len(b.Points)
			for _, p := range b.Points {
				if p.Rule != nil {
					s.Rules++
				}
			}
		}
	}
	return s
}

// Rules is every rule in the dataset, in category then block then address
// order. It is what an instance runs, and the order is what makes a run
// reproducible.
func (d Dataset) Rules() []Rule {
	var out []Rule
	for _, cat := range Categories {
		for _, b := range d.Blocks[cat] {
			for _, p := range b.Points {
				if p.Rule != nil {
					out = append(out, *p.Rule)
				}
			}
		}
	}
	return out
}

// TypeID is one ASDU type, as the dataset file spells it.
//
// The dataset keeps its own name for the type rather than importing the
// protocol's: a file written by an older build must still load after the
// protocol package renames something, and the mapping is one short function
// either way.
type TypeID string

// The types a block may carry, by category (F13.6).
const (
	TypeMMENA1 TypeID = "M_ME_NA_1"
	TypeMMENB1 TypeID = "M_ME_NB_1"
	TypeMMENC1 TypeID = "M_ME_NC_1"
	TypeMMETF1 TypeID = "M_ME_TF_1"

	TypeCSENA1 TypeID = "C_SE_NA_1"
	TypeCSENB1 TypeID = "C_SE_NB_1"
	TypeCSENC1 TypeID = "C_SE_NC_1"

	TypeMSPNA1 TypeID = "M_SP_NA_1"
	TypeMDPNA1 TypeID = "M_DP_NA_1"

	TypeCSCNA1 TypeID = "C_SC_NA_1"
	TypeCDCNA1 TypeID = "C_DC_NA_1"
)

// allowed is the type set each category accepts. A type outside its category is
// refused with the list, because the operator's next question is "which ones can
// I use" (F13.6).
var allowed = map[Category][]TypeID{
	AI: {TypeMMENA1, TypeMMENB1, TypeMMENC1, TypeMMETF1},
	AO: {TypeCSENA1, TypeCSENB1, TypeCSENC1},
	DI: {TypeMSPNA1, TypeMDPNA1},
	DO: {TypeCSCNA1, TypeCDCNA1},
}

// Allowed is the type set a category accepts, in the order the picker shows.
func Allowed(cat Category) []TypeID { return allowed[cat] }

// TypeAllowed reports whether a type belongs to a category.
func TypeAllowed(cat Category, t TypeID) bool {
	for _, k := range allowed[cat] {
		if k == t {
			return true
		}
	}
	return false
}

// CategoryOf is the category a type belongs to, and false for a type no
// category accepts.
func CategoryOf(t TypeID) (Category, bool) {
	for _, cat := range Categories {
		if TypeAllowed(cat, t) {
			return cat, true
		}
	}
	return "", false
}

// NewBlock builds a block covering from..to with one row per address, its initial
// value taken from the type's zero. The editor calls this when an operator adds
// a block; the addresses are then edited in place.
func NewBlock(t TypeID, from, to uint32) Block {
	b := Block{Type: t, From: from, To: to}
	if to < from {
		return b
	}
	b.Points = make([]Point, 0, int(to-from)+1)
	for ioa := from; ioa <= to; ioa++ {
		b.Points = append(b.Points, Point{IOA: ioa})
	}
	return b
}

// Point returns the row at one address, and false when the block does not hold
// it.
func (b Block) Point(ioa uint32) (Point, bool) {
	for _, p := range b.Points {
		if p.IOA == ioa {
			return p, true
		}
	}
	return Point{}, false
}

// SetPoint replaces the row at one address. A block that does not hold the
// address is unchanged, and reports false.
func (b *Block) SetPoint(p Point) bool {
	for i := range b.Points {
		if b.Points[i].IOA == p.IOA {
			b.Points[i] = p
			return true
		}
	}
	return false
}

// RuleString renders a rule the way the editor and the library show it: short
// enough for a row, and specific enough that two different rules do not read
// alike.
func RuleString(r Rule) string {
	d := time.Duration(r.Every)
	switch r.Op {
	case RuleToggle:
		return fmt.Sprintf("%s 翻转", d)
	case RuleConst:
		return fmt.Sprintf("常量 %g", r.Fixed)
	case RuleRamp:
		return fmt.Sprintf("%s 斜坡 +%g", d, r.Step)
	case RuleWalk:
		return fmt.Sprintf("%s 游走 ±%g", d, r.Step)
	}
	return string(r.Op)
}

// CheckValue reports whether v is an initial value the type can hold, by
// asking the encoder that will carry it.
//
// The first version of this judged by category — "AI takes a number, DI takes
// 0/1" — and was wrong the moment two types shared a category: a normalized
// M_ME_NA_1 takes -1..1 and the encoder silently pins anything larger, a scaled
// M_ME_NB_1 takes a 16-bit integer and refuses 70000, and a double point at
// M_DP_NA_1 takes 0..3 where a single takes 0..1. Judging by kind instead of by
// category is the only rule that matches what the station will do with the
// value; sim.Value is that rule, so this calls it rather than restating it.
func CheckValue(kind gstation.ValueKind, v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil // an empty initial value is "whatever the type's zero is"
	}
	if _, err := sim.Value(kind, 0, v); err != nil {
		return err
	}
	return nil
}
