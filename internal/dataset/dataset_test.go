package dataset_test

// The dataset model, its consistency rules (F13.6), and the library that stores
// it (F13.3).

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/iecscope/internal/dataset"
)

// deviceA is the dataset S6 builds: three blocks over two categories.
func deviceA() dataset.Dataset {
	d := dataset.Dataset{Name: "装置 A"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {dataset.NewBlock(dataset.TypeMMENA1, 0, 5)},
		dataset.DI: {
			dataset.NewBlock(dataset.TypeMSPNA1, 1001, 1010),
		},
	}
	return d
}

// TestSummaryCountsWhatTheEntryShows: the library entry's numbers come from the
// dataset, not from a literal (S6.3).
func TestSummaryCountsWhatTheEntryShows(t *testing.T) {
	d := deviceA()
	// Two categories, two blocks, 6 + 10 points, no rules yet.
	s := d.Summary()
	if s.Categories != 2 || s.Blocks != 2 || s.Points != 16 {
		t.Fatalf("summary = %+v, want 2 categories, 2 blocks, 16 points", s)
	}
	if s.Rules != 0 {
		t.Fatalf("a dataset with no rules counts %d", s.Rules)
	}

	// One rule on one DI point moves the count.
	di := d.Blocks[dataset.DI][0]
	p, _ := di.Point(1001)
	p.Rule = &dataset.Rule{IOA: 1001, Every: int64(2 * time.Second), Op: dataset.RuleToggle}
	di.SetPoint(p)
	d.Blocks[dataset.DI] = []dataset.Block{di}
	if got := d.Summary().Rules; got != 1 {
		t.Fatalf("the summary counts %d rule(s), want 1", got)
	}
	if rules := d.Rules(); len(rules) != 1 || rules[0].IOA != 1001 {
		t.Fatalf("Rules() = %+v, want the one rule on 1001", rules)
	}
}

// TestTypeMustBelongToItsCategory is F13.6's first rule: a DI type in an AI
// block is refused and the message names what would have been allowed.
func TestTypeMustBelongToItsCategory(t *testing.T) {
	d := dataset.Dataset{Name: "bad"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {dataset.NewBlock(dataset.TypeMSPNA1, 0, 5)},
	}
	problems := dataset.Validate(d)
	if len(problems) == 0 {
		t.Fatalf("an M_SP_NA_1 block in AI was accepted")
	}
	if !strings.Contains(problems[0].String(), "M_ME_NA_1") {
		t.Fatalf("the refusal does not list the types AI accepts: %s", problems[0])
	}
}

// TestSameCategoryTypesMustBeContiguous is F13.6's second rule: two blocks of one
// type, and an address set back to an earlier type, are both refused.
func TestSameCategoryTypesMustBeContiguous(t *testing.T) {
	// AI 0–5 M_ME_NA_1 + 6–10 M_ME_NB_1 is the accepted shape.
	good := dataset.Dataset{Name: "good"}
	good.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {
			dataset.NewBlock(dataset.TypeMMENA1, 0, 5),
			dataset.NewBlock(dataset.TypeMMENB1, 6, 10),
		},
	}
	if problems := dataset.Validate(good); len(problems) != 0 {
		t.Fatalf("a contiguous pair was refused: %v", problems)
	}

	// Splitting one type into two blocks is refused, and the message names the
	// address that splits it.
	split := dataset.Dataset{Name: "split"}
	split.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {
			dataset.NewBlock(dataset.TypeMMENA1, 0, 5),
			dataset.NewBlock(dataset.TypeMMENA1, 6, 10),
		},
	}
	problems := dataset.Validate(split)
	if len(problems) == 0 {
		t.Fatalf("one type in two blocks was accepted")
	}
	if problems[0].IOA != 6 {
		t.Fatalf("the refusal names IOA %d, want the second block's start 6", problems[0].IOA)
	}
}

// TestBlocksInOneCategoryMayNotOverlap: two blocks covering one address is a
// point described twice.
func TestBlocksInOneCategoryMayNotOverlap(t *testing.T) {
	d := dataset.Dataset{Name: "overlap"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {
			dataset.NewBlock(dataset.TypeMMENA1, 0, 5),
			dataset.NewBlock(dataset.TypeMMENB1, 4, 10),
		},
	}
	problems := dataset.Validate(d)
	if len(problems) == 0 {
		t.Fatalf("overlapping blocks were accepted")
	}
	if !strings.Contains(problems[0].Message, "重叠") {
		t.Fatalf("the refusal does not say they overlap: %s", problems[0])
	}
}

// TestCategoriesShareAddresses: DI 1001 and AI 1001 are different points, which
// is what the two type sets are for.
func TestCategoriesShareAddresses(t *testing.T) {
	d := dataset.Dataset{Name: "shared"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {dataset.NewBlock(dataset.TypeMMENA1, 1001, 1005)},
		dataset.DI: {dataset.NewBlock(dataset.TypeMSPNA1, 1001, 1005)},
	}
	if problems := dataset.Validate(d); len(problems) != 0 {
		t.Fatalf("one address in two categories was refused: %v", problems)
	}
}

// TestBlockSizeIsCapped: one block over the cap is refused (F13.1).
func TestBlockSizeIsCapped(t *testing.T) {
	d := dataset.Dataset{Name: "big"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {{Type: dataset.TypeMMENA1, From: 0, To: 1500}},
	}
	problems := dataset.Validate(d)
	if len(problems) == 0 {
		t.Fatalf("a 1501-point block was accepted")
	}
}

// TestToggleIsDigitalOnly: an analog point cannot flip, and the refusal says so.
func TestToggleIsDigitalOnly(t *testing.T) {
	d := deviceA()
	ai := d.Blocks[dataset.AI][0]
	p, _ := ai.Point(1)
	p.Rule = &dataset.Rule{IOA: 1, Every: int64(time.Second), Op: dataset.RuleToggle}
	ai.SetPoint(p)
	d.Blocks[dataset.AI] = []dataset.Block{ai}

	problems := dataset.Validate(d)
	if len(problems) == 0 {
		t.Fatalf("a toggle rule on an analog point was accepted")
	}
	if !strings.Contains(problems[0].Message, "模拟量") {
		t.Fatalf("the refusal does not say the point is analog: %s", problems[0])
	}
}

// TestLibrarySavesAndLoads: a dataset written by one library is readable by the
// next, which is what "restart keeps the library" means.
func TestLibrarySavesAndLoads(t *testing.T) {
	root := t.TempDir()
	lib := dataset.NewLibrary(root)
	if err := lib.Save(deviceA(), false); err != nil {
		t.Fatalf("save: %v", err)
	}

	again := dataset.NewLibrary(root)
	if err := again.LoadError(); err != nil {
		t.Fatalf("load: %v", err)
	}
	entries := again.Entries()
	if len(entries) != 1 {
		t.Fatalf("the library holds %d entr(ies), want 1", len(entries))
	}
	if entries[0].Name != "装置 A" {
		t.Fatalf("the entry is %q", entries[0].Name)
	}
	if !entries[0].Usable() {
		t.Fatalf("the entry is unusable: %s", entries[0].Problem)
	}
	got, err := again.Get("装置 A")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if s := got.Summary(); s.Points != 16 || s.Blocks != 2 {
		t.Fatalf("the restored dataset holds %+v", s)
	}
}

// TestSameNameNeedsOverwrite: a taken name is refused unless the caller asked to
// replace it, which is the confirm-or-rename prompt (F13.3).
func TestSameNameNeedsOverwrite(t *testing.T) {
	lib := dataset.NewLibrary(t.TempDir())
	if err := lib.Save(deviceA(), false); err != nil {
		t.Fatalf("save: %v", err)
	}
	err := lib.Save(deviceA(), false)
	if !errors.Is(err, dataset.ErrDuplicate) {
		t.Fatalf("a second save under one name returned %v, want ErrDuplicate", err)
	}
	if err := lib.Save(deviceA(), true); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	if got := len(lib.Entries()); got != 1 {
		t.Fatalf("after an overwrite the library holds %d entr(ies), want 1", got)
	}
}

// TestEmptyDatasetIsRefused: a save with no points is refused, which is also
// what disables the button (F13.1).
func TestEmptyDatasetIsRefused(t *testing.T) {
	lib := dataset.NewLibrary(t.TempDir())
	err := lib.Save(dataset.Dataset{Name: "empty"}, false)
	if !errors.Is(err, dataset.ErrEmptyPoints) {
		t.Fatalf("an empty save returned %v, want ErrEmptyPoints", err)
	}
}

// TestOneCorruptRowLeavesTheOthers is F13.3's tolerance: a row this build cannot
// read is marked and stays deletable, and the rest still load.
func TestOneCorruptRowLeavesTheOthers(t *testing.T) {
	root := t.TempDir()
	lib := dataset.NewLibrary(root)
	if err := lib.Save(deviceA(), false); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Break one row in place: a hand-edited file, or one written by a build that
	// spelled a field differently.
	path := filepath.Join(root, "datasets.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	broken := strings.Replace(string(body), `"rows": [`, `"rows": [
    { "name": "坏掉的", "body": { "name": 5 } },`, 1)
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	again := dataset.NewLibrary(root)
	entries := again.Entries()
	if len(entries) != 2 {
		t.Fatalf("the library holds %d entr(ies), want the good one and the broken one", len(entries))
	}
	var good, bad int
	for _, e := range entries {
		if e.Usable() {
			good++
		} else {
			bad++
		}
	}
	if good != 1 || bad != 1 {
		t.Fatalf("%d usable, %d unusable; want 1 and 1", good, bad)
	}

	// And the broken row can be deleted, which is what "unusable but deletable"
	// asks for.
	if err := again.Delete("坏掉的"); err != nil {
		t.Fatalf("delete the broken row: %v", err)
	}
	if got := len(again.Entries()); got != 1 {
		t.Fatalf("after deleting the broken row the library holds %d", got)
	}
}

// TestRenameKeepsTheContent: renaming a library entry changes the name and
// nothing else.
func TestRenameKeepsTheContent(t *testing.T) {
	lib := dataset.NewLibrary(t.TempDir())
	if err := lib.Save(deviceA(), false); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := lib.Rename("装置 A", "装置 B"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, err := lib.Get("装置 A"); !errors.Is(err, dataset.ErrNotFound) {
		t.Fatalf("the old name still resolves: %v", err)
	}
	got, err := lib.Get("装置 B")
	if err != nil {
		t.Fatalf("get the new name: %v", err)
	}
	if s := got.Summary(); s.Points != 16 {
		t.Fatalf("the renamed dataset holds %+v, want the same 16 points", s)
	}
}

// TestCopyDoesNotFollowTheLibrary is S6.4's own claim: an instance built from a
// dataset keeps its table when the library entry changes afterwards.
func TestCopyDoesNotFollowTheLibrary(t *testing.T) {
	lib := dataset.NewLibrary(t.TempDir())
	original := deviceA()
	if err := lib.Save(original, false); err != nil {
		t.Fatalf("save: %v", err)
	}

	copied, err := lib.Get("装置 A")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	// The copy is deep: changing it does not reach the library either.
	copied.Blocks[dataset.DI][0].Points[0].Name = "改过的"
	if got, _ := lib.Get("装置 A"); got.Blocks[dataset.DI][0].Points[0].Name == "改过的" {
		t.Fatalf("editing the copy changed the library entry")
	}

	// And changing the library does not reach a copy already taken.
	grown := deviceA()
	grown.Blocks[dataset.AI] = []dataset.Block{
		dataset.NewBlock(dataset.TypeMMENA1, 0, 5),
		dataset.NewBlock(dataset.TypeMMENB1, 6, 10),
	}
	if err := lib.Save(grown, true); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	if got := len(copied.Blocks[dataset.AI]); got != 1 {
		t.Fatalf("the copy now holds %d AI blocks after the library changed, want its own 1", got)
	}
}

// TestFromObservationsGroupsByTypeAndRun is S8.2's conversion: an answer of two
// types becomes two blocks, and a gap inside one type becomes two.
func TestFromObservationsGroupsByTypeAndRun(t *testing.T) {
	rows := []dataset.Observation{
		{Type: dataset.TypeMSPNA1, IOA: 1001, Value: "合"},
		{Type: dataset.TypeMSPNA1, IOA: 1002, Value: "分"},
		{Type: dataset.TypeMSPNA1, IOA: 1003, Value: "合"},
		{Type: dataset.TypeMSPNA1, IOA: 1012, Value: "合"}, // a gap at 1004–1011
		{Type: dataset.TypeMMENA1, IOA: 0, Value: "1.5"},
		{Type: dataset.TypeMMENA1, IOA: 1, Value: "2.5"},
	}
	d, err := dataset.FromObservations("站 A", rows)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	// Three blocks: the DI run 1001–1003, the lone DI 1012, the AI run 0–1.
	s := d.Summary()
	if s.Blocks != 3 {
		t.Fatalf("the table holds %d block(s), want 3 (a gap splits a type)", s.Blocks)
	}
	if s.Points != 6 {
		t.Fatalf("the table holds %d point(s), want 6", s.Points)
	}
	if s.Rules != 0 {
		t.Fatalf("a point table carries %d rule(s), want 0", s.Rules)
	}
	if s.Categories != 2 {
		t.Fatalf("the table spans %d categories, want 2", s.Categories)
	}
	// The values came through, which is what makes it a table and not a shape.
	got := d.Blocks[dataset.DI][0]
	if p, ok := got.Point(1002); !ok || p.Value != "分" {
		t.Fatalf("1002 reads %+v", p)
	}
}

// TestFromObservationsRefusesNoRows: an empty answer is not a point table.
func TestFromObservationsRefusesNoRows(t *testing.T) {
	if _, err := dataset.FromObservations("empty", nil); err == nil {
		t.Fatalf("an empty answer became a dataset")
	}
}

// TestParseCSVReadsAPointTable: a clean file becomes blocks, and the header is
// required rather than sniffed.
func TestParseCSVReadsAPointTable(t *testing.T) {
	body := "ioa,type,value,quality,name\n" +
		"1001,M_SP_NA_1,合,0,DI-1\n" +
		"1002,M_SP_NA_1,分,0,\n" +
		"0,M_ME_NA_1,1.5,0,\n"
	d, err := dataset.ParseCSV("站 A", strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	s := d.Summary()
	if s.Blocks != 2 || s.Points != 3 {
		t.Fatalf("the table holds %d block(s) of %d point(s), want 2 of 3", s.Blocks, s.Points)
	}
	if p, ok := d.Blocks[dataset.DI][0].Point(1001); !ok || p.Value != "合" {
		t.Fatalf("1001 reads %+v", p)
	}
}

// TestCsvRejectsABadTypeWithItsLine is S8.5: the refusal names the line and the
// type, which is the whole message an operator needs.
func TestCsvRejectsABadTypeWithItsLine(t *testing.T) {
	body := "ioa,type,value,quality,name\n" +
		"1001,M_SP_NA_1,合,0,\n" +
		"1002,M_XX,分,0,\n"
	_, err := dataset.ParseCSV("站 A", strings.NewReader(body))
	if err == nil {
		t.Fatalf("a bad type was accepted")
	}
	var ce dataset.CsvError
	if !errors.As(err, &ce) {
		t.Fatalf("the refusal is %T, want a CsvError", err)
	}
	if ce.Line != 3 {
		t.Fatalf("the refusal names line %d, want 3 (the header is line 1)", ce.Line)
	}
	if !strings.Contains(ce.Error(), "M_XX") {
		t.Fatalf("the refusal does not name the type: %s", ce.Error())
	}
	if !strings.Contains(ce.Error(), "第 3 行") {
		t.Fatalf("the refusal does not start with the line: %s", ce.Error())
	}
}

// TestCsvRejectsAWholeFileOnOneBadRow: no partial import, which is the rule that
// keeps a table trustworthy.
func TestCsvRejectsAWholeFileOnOneBadRow(t *testing.T) {
	body := "ioa,type,value,quality,name\n" +
		"1001,M_SP_NA_1,合,0,\n" +
		"notanumber,M_SP_NA_1,分,0,\n" +
		"1003,M_SP_NA_1,合,0,\n"
	if _, err := dataset.ParseCSV("站 A", strings.NewReader(body)); err == nil {
		t.Fatalf("a file with one bad row was accepted")
	}
}

// TestCsvRequiresTheHeader: a file with a different first line is refused rather
// than guessed at.
func TestCsvRequiresTheHeader(t *testing.T) {
	body := "addr,kind,val\n1001,M_SP_NA_1,合\n"
	if _, err := dataset.ParseCSV("站 A", strings.NewReader(body)); err == nil {
		t.Fatalf("a file with an unknown header was accepted")
	}
}
