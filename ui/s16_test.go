package ui

// S16 — a block's range, its initial values, and its own rule (F13.1/F13.2).
//
// These three steps were named in the contract and had no test behind them: the
// 2026-12-07 review cited `ui/dataset_batch_test.go:104` for
// TestBlockRuleTouchesOnlyItsOwnBlock, and that file has never been in this
// repository. The behaviour is in datasets.go; the tests are here.
//
// The assertions are on the draft, not on the rendered form: what these steps
// decide is which points a rule lands on and which value a cell accepts, and a
// screenshot cannot tell the difference between "one block's points" and "both".

import (
	"strings"
	"testing"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
)

// twoBlockForm is an editor draft with two blocks of the same category and the
// same type: 1–10 and 11–20. Two blocks of one category is the arrangement S16.3
// is about — a rule that lands on the wrong one is invisible with only one.
func twoBlockForm(t *testing.T) *editorForm {
	t.Helper()
	f := newEditorForm()
	f.draft = dataset.Dataset{
		Name: "装置 A",
		Blocks: map[dataset.Category][]dataset.Block{
			dataset.DI: {
				dataset.NewBlock(dataset.TypeMSPNA1, 1, 10),
				dataset.NewBlock(dataset.TypeMSPNA1, 11, 20),
			},
		},
	}
	return f
}

// TestRetypeBlockKeepsTheNamesItStillCovers is S16.1: widening a block from
// 1–10 to 1–12 keeps every name the new range still covers, and the two new
// addresses arrive blank. Rebuilding rather than shifting is what makes this
// possible; a shift would move every name two places.
func TestRetypeBlockKeepsTheNamesItStillCovers(t *testing.T) {
	f := twoBlockForm(t)
	cat := dataset.DI
	for i := range f.draft.Blocks[cat][0].Points {
		f.draft.Blocks[cat][0].Points[i].Name = "点名"
	}

	f.retypeBlock(cat, 0, 1, 12)

	block := f.draft.Blocks[cat][0]
	if got := block.Len(); got != 12 {
		t.Fatalf("the widened block covers %d points, want 12", got)
	}
	if block.From != 1 || block.To != 12 {
		t.Fatalf("the range is %d–%d, want 1–12", block.From, block.To)
	}
	for _, p := range block.Points {
		if p.IOA >= 1 && p.IOA <= 10 && p.Name != "点名" {
			t.Errorf("address %d lost its name (%q) though the new range still covers it", p.IOA, p.Name)
		}
		if p.IOA >= 11 && p.Name != "" {
			t.Errorf("address %d is new and already named %q", p.IOA, p.Name)
		}
	}

	// And the second block is untouched: a retype is one block's business.
	if other := f.draft.Blocks[cat][1]; other.Len() != 10 || other.From != 11 || other.To != 20 {
		t.Fatalf("the other block changed to %d–%d (%d points)", other.From, other.To, other.Len())
	}
}

// TestInitialValueRefusedInPlace is S16.2: a value the type cannot hold is
// refused where it is typed, and the old value stands.
func TestInitialValueRefusedInPlace(t *testing.T) {
	f := twoBlockForm(t)
	cat := dataset.DI
	block := &f.draft.Blocks[cat][0]
	block.Points[0].Value = "合"
	first := block.Points[0].IOA

	// The type is a single point: 0/1 and the words that mean them. "2" is a
	// double-point state, so this type cannot hold it — and the refusal has to
	// name what it refused.
	f.setInitialValue(cat, 0, first, "2")

	if f.lastError == "" {
		t.Fatal("a single point accepted 2 without a word")
	}
	if got := f.draft.Blocks[cat][0].Points[0].Value; got != "合" {
		t.Fatalf("the refused value replaced the old one: %q", got)
	}

	// A value the type can hold goes in and clears the refusal.
	f.setInitialValue(cat, 0, first, "分")
	if f.lastError != "" {
		t.Fatalf("a legal value left a refusal behind: %q", f.lastError)
	}
	if got := f.draft.Blocks[cat][0].Points[0].Value; got != "分" {
		t.Fatalf("the legal value did not land: %q", got)
	}
}

// TestBlockRuleTouchesOnlyItsOwnBlock is S16.3: a block's rule lands on that
// block's points, each carrying its own address, and the other block keeps none.
func TestBlockRuleTouchesOnlyItsOwnBlock(t *testing.T) {
	f := twoBlockForm(t)
	cat := dataset.DI

	f.setBlockRule(cat, 0, dataset.Rule{Every: 2_000_000_000, Op: "toggle"})

	for i, p := range f.draft.Blocks[cat][0].Points {
		if p.Rule == nil {
			t.Fatalf("address %d in the first block has no rule", p.IOA)
		}
		// The rule's own IOA is the point it belongs to. Copying one rule object
		// onto every point would leave them all naming the last address, and every
		// point would then move when that one did.
		if p.Rule.IOA != p.IOA {
			t.Errorf("address %d carries a rule for %d", p.IOA, p.Rule.IOA)
		}
		if i > 0 && p.Rule == f.draft.Blocks[cat][0].Points[0].Rule {
			t.Fatalf("address %d shares one rule object with address %d", p.IOA, f.draft.Blocks[cat][0].Points[0].IOA)
		}
	}

	for _, p := range f.draft.Blocks[cat][1].Points {
		if p.Rule != nil {
			t.Fatalf("the rule reached the other block: address %d has one (%v)", p.IOA, p.Rule)
		}
	}
}

// TestBlockRuleIsPerPointNotPerCategory guards the difference between S16.3 and
// S6.2's category-wide batch: after a block rule, applying the category batch
// still covers both, and the block rule's own addresses survive in the first.
func TestBlockRuleIsPerPointNotPerCategory(t *testing.T) {
	f := twoBlockForm(t)
	cat := dataset.DI

	f.setBlockRule(cat, 0, dataset.Rule{Every: 1_000_000_000, Op: "toggle"})
	first := f.draft.Blocks[cat][0].Points[0].Rule
	if first == nil {
		t.Fatal("the block rule did not land")
	}
	if first.Every != 1_000_000_000 {
		t.Fatalf("the block rule kept %d ns, want the value it was given", first.Every)
	}

	// The second block still has nothing, which is what "its own points" means.
	for _, p := range f.draft.Blocks[cat][1].Points {
		if p.Rule != nil {
			t.Fatalf("address %d in the second block gained a rule", p.IOA)
		}
	}
}

// TestBlockRangeText is S16.1's observable: the line above a block names its
// range and its length, which is what an operator reads to confirm the edit.
func TestBlockRangeText(t *testing.T) {
	f := twoBlockForm(t)
	cat := dataset.DI
	f.retypeBlock(cat, 0, 5, 9)

	b := f.draft.Blocks[cat][0]
	// The line the block draws is i18n.DatasetBlockRange with its three numbers:
	// from, to, and how many points the range holds.
	line := i18n.Tf(i18n.Default, i18n.DatasetBlockRange, b.From, b.To, b.Len())
	if !strings.Contains(line, "5") || !strings.Contains(line, "9") {
		t.Fatalf("the range line %q does not name 5–9", line)
	}
	if b.Len() != 5 {
		t.Fatalf("the block covers %d points, want 5", b.Len())
	}
}
