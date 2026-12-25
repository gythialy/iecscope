package ui

// S6 of docs/design/contract.json: a dataset is saved and copied into an
// instance.
//
// The four steps are one story: build a table, give it a rule, save it under a
// name, then make a machine from it — and confirm the machine keeps the device
// it was built as when the library entry changes afterwards.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s6App is a window on an empty data root with the editor open.
func s6App(t *testing.T) (*App, *u.Tester) {
	t.Helper()
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	// The library is reached from the instance list, and the editor from there.
	open := i18n.T(i18n.Default, i18n.PageAssets)
	if err := tt.Click(open); err != nil {
		t.Fatalf("open the library: %v", err)
	}
	tt.Frame()
	newDS := observableText(i18n.Default, ObsAssetsNew)
	if err := tt.Click(newDS); err != nil {
		t.Fatalf("open the editor: %v", err)
	}
	tt.Frame()
	return app, tt
}

// TestDatasetEditorAddsBlock is S6.1: adding an AI block fills the category and
// leaves the draft unsaved.
func TestDatasetEditorAddsBlock(t *testing.T) {
	app, tt := s6App(t)

	// The editor opens clean: nothing has been edited, so nothing says 未保存.
	dirty := observableText(i18n.Default, ObsDatasetDirty)
	if tt.HasText(dirty) {
		t.Fatalf("a fresh draft reads %q", dirty)
	}

	// The DI tab is the one the editor opens on; S6.1's block is AI.
	if err := tt.Click(string(dataset.AI)); err != nil {
		t.Fatalf("open the AI tab: %v", err)
	}
	tt.Frame()

	// The block form: the type is the category's first, and the range is typed
	// in. 0–5 is S6.1's own example.
	if err := setField(tt, observableText(i18n.Default, ObsDatasetFrom), "0"); err != nil {
		t.Fatalf("type the first address: %v", err)
	}
	if err := setField(tt, observableText(i18n.Default, ObsDatasetTo), "5"); err != nil {
		t.Fatalf("type the last address: %v", err)
	}
	add := observableText(i18n.Default, ObsDatasetAddBlock)
	if err := tt.Click(add); err != nil {
		t.Fatalf("add the block: %v", err)
	}
	tt.Frame()

	// Six rows in the draft, and the footer says the draft is unsaved.
	app.mu.Lock()
	blocks := app.ds.draft.Blocks[dataset.AI]
	dirtyNow := app.ds.dirty
	app.mu.Unlock()
	if len(blocks) != 1 {
		t.Fatalf("the AI category holds %d block(s), want 1", len(blocks))
	}
	if blocks[0].From != 0 || blocks[0].To != 5 || blocks[0].Len() != 6 {
		t.Fatalf("the block is %d–%d with %d point(s), want 0–5 with 6",
			blocks[0].From, blocks[0].To, blocks[0].Len())
	}
	if !dirtyNow {
		t.Fatalf("the draft is not marked unsaved after an edit")
	}
	if !tt.HasText(dirty) {
		t.Fatalf("the editor does not read %q after an edit:\n%s", dirty, strings.Join(tt.Texts(), "\n"))
	}
}

// TestDatasetRuleBatch is S6.2: a DI block plus one 2s-flip rule, applied to
// every point of the category in one press.
func TestDatasetRuleBatch(t *testing.T) {
	app, tt := s6App(t)

	// A DI block 1001–1010. The DI tab is the one the editor opens on, and its
	// default range is already 1001–1010.
	add := observableText(i18n.Default, ObsDatasetAddBlock)
	if err := tt.Click(add); err != nil {
		t.Fatalf("add the DI block: %v", err)
	}
	tt.Frame()

	flip := observableText(i18n.Default, ObsDatasetRuleFlip)
	if err := tt.Click(flip); err != nil {
		t.Fatalf("apply the flip rule: %v", err)
	}
	tt.Frame()

	app.mu.Lock()
	blocks := app.ds.draft.Blocks[dataset.DI]
	app.mu.Unlock()
	if len(blocks) != 1 || blocks[0].Len() != 10 {
		t.Fatalf("the DI category holds %d block(s) of %d point(s), want 1 of 10",
			len(blocks), blocks[0].Len())
	}
	// Every point carries the rule: a batch that stopped at the first point
	// would still show the label.
	for _, p := range blocks[0].Points {
		if p.Rule == nil {
			t.Fatalf("point %d has no rule after a batch apply", p.IOA)
		}
		if p.Rule.Op != dataset.RuleToggle {
			t.Fatalf("point %d has %q, want a toggle", p.IOA, p.Rule.Op)
		}
		if p.Rule.Every != int64(2*time.Second) {
			t.Fatalf("point %d flips every %v, want 2s", p.IOA, time.Duration(p.Rule.Every))
		}
	}

	// And the editor says it in the words the step asserts.
	if !tt.HasText("2s 翻转") {
		t.Fatalf("the editor does not read the rule:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestDatasetSavedToLibrary is S6.3: saving puts the entry in the library with
// its counts.
func TestDatasetSavedToLibrary(t *testing.T) {
	app, tt := s6App(t)

	// A DI block with a 2s rule, then a name, then the save.
	if err := tt.Click(observableText(i18n.Default, ObsDatasetAddBlock)); err != nil {
		t.Fatalf("add the DI block: %v", err)
	}
	tt.Frame()
	if err := tt.Click(observableText(i18n.Default, ObsDatasetRuleFlip)); err != nil {
		t.Fatalf("apply the rule: %v", err)
	}
	tt.Frame()
	// An AI block too, so the entry has more than one category.
	if err := tt.Click(string(dataset.AI)); err != nil {
		t.Fatalf("open the AI tab: %v", err)
	}
	tt.Frame()
	if err := setField(tt, observableText(i18n.Default, ObsDatasetFrom), "0"); err != nil {
		t.Fatal(err)
	}
	if err := setField(tt, observableText(i18n.Default, ObsDatasetTo), "5"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(observableText(i18n.Default, ObsDatasetAddBlock)); err != nil {
		t.Fatalf("add the AI block: %v", err)
	}
	tt.Frame()

	if err := setField(tt, observableText(i18n.Default, ObsDatasetName), "装置 A"); err != nil {
		t.Fatalf("name the dataset: %v", err)
	}
	save := observableText(i18n.Default, ObsDatasetSave)
	if err := tt.Click(save); err != nil {
		t.Fatalf("save: %v", err)
	}
	tt.Frame()

	// The library holds it, and the entry reads in the wording the step asserts.
	// The numbers come from the dataset rather than from the contract.
	entries := app.datasets.Entries()
	if len(entries) != 1 {
		t.Fatalf("the library holds %d entr(ies), want 1", len(entries))
	}
	s := entries[0].Summary()
	want := i18n.Tf(i18n.Default, i18n.AssetsSummary, "装置 A", s.Categories, s.Points, s.Blocks, s.Rules)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the library does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if s.Categories != 2 || s.Blocks != 2 || s.Points != 16 {
		t.Fatalf("the entry counts %+v, want 2 categories, 2 blocks, 16 points", s)
	}
	if s.Rules != 10 {
		t.Fatalf("the entry counts %d rule(s), want the 10 DI points'", s.Rules)
	}
}

// TestDatasetCopyNotFollowed is S6.4: an instance built from the library entry
// keeps its own copy, and the settings drawer says so.
func TestDatasetCopyNotFollowed(t *testing.T) {
	root := t.TempDir()
	lib := dataset.NewLibrary(root)
	d := dataset.Dataset{Name: "装置 A"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.DI: {dataset.NewBlock(dataset.TypeMSPNA1, 1001, 1010)},
	}
	if err := lib.Save(d, false); err != nil {
		t.Fatalf("save the dataset: %v", err)
	}

	m := instance.NewManager(root, instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	stored, err := lib.Get("装置 A")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	spec := instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	}
	if err := instance.Import(&spec, stored); err != nil {
		t.Fatalf("import: %v", err)
	}
	inst, err := m.Create(spec)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// The library entry grows afterwards. The instance must not.
	grown := d.Clone()
	grown.Blocks[dataset.AI] = []dataset.Block{dataset.NewBlock(dataset.TypeMMENA1, 0, 5)}
	if err := lib.Save(grown, true); err != nil {
		t.Fatalf("overwrite the library: %v", err)
	}

	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatalf("get the instance: %v", err)
	}
	if got.Spec.Dataset != "装置 A" {
		t.Fatalf("the instance records %q as its source", got.Spec.Dataset)
	}
	if len(got.Spec.Blocks) != 1 {
		t.Fatalf("the instance holds %d block(s) after the library grew, want its own 1",
			len(got.Spec.Blocks))
	}

	// And the drawer says it in the words the step asserts.
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	open := settingsEntryLabel(i18n.Default, "RTU-2")
	if err := tt.Click(open); err != nil {
		t.Fatalf("open the settings drawer: %v", err)
	}
	tt.Frame()

	want := i18n.T(i18n.Default, i18n.InstanceSettingsSnapshot)
	if !tt.HasText(want) {
		t.Fatalf("the drawer does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// setField types text into the field named want.
//
// Two presses: the first takes the focus, and a keystroke sent on the frame it
// lands is a keystroke the field has not seen. The old text goes by backspace —
// a select-all is a platform gesture the headless pass does not carry, and erring
// long is free.
func setField(tt *u.Tester, want, text string) error {
	var box u.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Name == want && a.Role == u.RoleTextField {
			box, found = a, true
			break
		}
	}
	if !found {
		return errNoField(want)
	}
	x, y := box.Bounds.X+box.Bounds.W/2, box.Bounds.Y+box.Bounds.H/2
	tt.ClickAt(u.Point{X: x, Y: y})
	tt.Frame()
	tt.ClickAt(u.Point{X: x, Y: y})
	tt.Frame()
	for i := 0; i < len(box.Value)+6; i++ {
		tt.Key(0, u.KeyBackspace)
	}
	tt.Frame()
	tt.Type(text)
	tt.Frame()
	return nil
}

// errNoField is the failure a missing field reports.
type errNoField string

func (e errNoField) Error() string { return "no text field named " + string(e) }
