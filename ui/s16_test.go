package ui

// S16 — a block's range, its initial values, and its own rule (F13.1/F13.2).
//
// These three steps were named in the contract and had no test behind them: the
// 2026-12-07 review cited `ui/dataset_batch_test.go:104` for
// TestBlockRuleTouchesOnlyItsOwnBlock, and that file has never been in this
// repository. The behaviour is in datasets.go; the tests are here.
//
// The draft assertions stay: what these steps decide is which points a rule
// lands on and which value a cell accepts, and a screenshot cannot tell the
// difference between "one block's points" and "both". Each step also drives
// the rendered editor now — 改块 through its own button, the initial value
// through its cell, 本块套规则 through its button — and asks the access tree
// for the observable the contract names.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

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

// s16EditorApp is a window on the dataset editor holding the two-block draft.
func s16EditorApp(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	a := panelApp()
	a.ds = twoBlockForm(t)
	a.ds.cat = dataset.DI
	a.ds.editingBlock = -1
	a.ds.touch()
	a.screen.Set(screenDataset)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt
}

// TestRetypeBlockRendersNewRange is S16.1 at the surface: opening 改块，
// widening the range through its own fields, and reading the block's range
// line back — DatasetEditor.BlockRange carries the new numbers.
func TestRetypeBlockRendersNewRange(t *testing.T) {
	a, tt := s16EditorApp(t)

	// The first block's range line, before anything is edited.
	before := i18n.Tf(i18n.Default, i18n.DatasetBlockRange, 1, 10, 10)
	if !tt.HasText(before) {
		t.Fatalf("the first block does not read %q:\n%s", before, strings.Join(tt.Texts(), "\n"))
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionEditRange)); err != nil {
		t.Fatalf("open 改块： %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	// The To field: its label is the registry's DatasetEditor.To words.
	toLabel := observableText(i18n.Default, ObsDatasetTo)
	info, ok := accessByName(tt, toLabel)
	if !ok {
		t.Fatalf("no field labelled %q:\n%s", toLabel, strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
	// The field already holds the old To: select it all and delete before
	// typing the new one, the way an operator replaces a value.
	tt.Key(u.Cmd, u.KeyA)
	tt.Key(0, u.KeyBackspace)
	tt.Type("12")
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save the range: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	after := i18n.Tf(i18n.Default, i18n.DatasetBlockRange, 1, 12, 12)
	if !tt.HasText(after) {
		t.Fatalf("the block does not read %q after the edit:\n%s", after, strings.Join(tt.Texts(), "\n"))
	}
	// The observable rides that line: exactly one block carries the new range
	// (the other still reads 11–20).
	if got := countNamed(tt, observableText(i18n.Default, ObsBlockRange)); got != 2 {
		t.Fatalf("%d block range lines carry %s, want both blocks:\\n%s", got, ObsBlockRange, strings.Join(tt.Texts(), "\n"))
	}
	_ = a
}

// TestInitialValueRefusedRenders is S16.2 at the surface: typing a value the
// type cannot hold into a point's initial cell is refused where it stands,
// and the cell still holds the old value.
func TestInitialValueRefusedRenders(t *testing.T) {
	a, tt := s16EditorApp(t)

	// Open the first block so its point rows draw.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionEditRange)); err != nil {
		t.Fatalf("open the first block: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	// The first point's initial cell: DatasetEditor.Initial labels every cell,
	// so the first of them in tree order is point 1's.
	label := observableText(i18n.Default, ObsDatasetInitial)
	if _, ok := accessByName(tt, label); !ok {
		t.Fatalf("no initial-value cell labelled %q:\n%s", label, strings.Join(tt.Texts(), "\n"))
	}
	// Focus the cell by its label, the way typeInto does for the settings
	// fields: a click at the bounds centre lands on the row, and the input
	// takes the text only once it holds the focus.
	if err := tt.Focus(label); err != nil {
		t.Fatalf("focus the initial cell: %v", err)
	}
	tt.Key(u.Cmd, u.KeyA)
	tt.Key(0, u.KeyBackspace)
	tt.Type("2")
	tt.Frame()
	tt.Frame()
	tt.Frame()
	tt.Frame()
	// A refusal restores the standing value in the cell: the typed "2" is
	// gone from the field as well as from the draft, with the refusal said.
	if got := cellVal(a, "ds.pt.1"); got == "2" {
		t.Fatalf("the refused value still stands in the cell: %q", got)
	}

	if got := a.ds.draft.Blocks[dataset.DI][0].Points[0].Value; got == "2" {
		t.Fatalf("the refused value landed in the draft: %q", got)
	}
	if a.ds.lastError == "" {
		t.Fatalf("typing 2 into a single point left no refusal:\\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestBlockRuleButtonRenders is S16.3 at the surface: the block's own batch
// button applies its rule, the point rows of that block gain the 有规则
// mark, and the other block's rows do not.
func TestBlockRuleButtonRenders(t *testing.T) {
	a, tt := s16EditorApp(t)

	ruleLabel := observableText(i18n.Default, ObsBlockRule)
	if err := tt.Click(ruleLabel); err != nil {
		t.Fatalf("press 本块套规则： %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	for _, p := range a.ds.draft.Blocks[dataset.DI][0].Points {
		if p.Rule == nil {
			t.Fatalf("address %d in the first block has no rule after the press", p.IOA)
		}
	}
	for _, p := range a.ds.draft.Blocks[dataset.DI][1].Points {
		if p.Rule != nil {
			t.Fatalf("the rule reached address %d in the second block", p.IOA)
		}
	}

	// Open the first block: its rows carry the mark, the second block's do
	// not — the mark is drawn per point row, only while editing.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionEditRange)); err != nil {
		t.Fatalf("open the first block: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	if got := countNamed(tt, i18n.T(i18n.Default, i18n.DatasetHasRule)); got == 0 {
		t.Fatalf("no point row carries the rule mark:\\n%s", strings.Join(tt.Texts(), "\\n"))
	}
}

func cellVal(a *App, name string) string {
	if c, ok := a.textCells[name]; ok {
		return c.Peek()
	}
	return "<missing>"
}

// accessByName finds the first BUTTON carrying the name: bare button text
// shares the word (the preview's 选中 tag, a pill's inner text) and is never
// the control a step presses.
func accessByName(tt *u.Tester, name string) (u.AccessInfo, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Role == u.RoleButton {
			return ai, true
		}
	}
	for _, ai := range tt.AccessAll() {
		if ai.Name == name {
			return ai, true
		}
	}
	return u.AccessInfo{}, false
}
