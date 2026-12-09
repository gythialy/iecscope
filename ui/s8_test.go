package ui

// S8 of docs/design/contract.json: a client's point table comes from the station.
//
// The story is one loop: watch a station answer, keep that answer as a table,
// build a machine from the table, then match what the station says next against
// it — and say so when the station says something the table does not describe.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/objects"
	"github.com/gythialy/iecscope/internal/session"
)

// saveTableAt is the points pane's save as a press: the button's own label, so
// the step goes through the control an operator uses.
func pressSavePointTable(t *testing.T, tt *u.Tester) {
	t.Helper()
	label := observableText(i18n.Default, ObsActionSavePointTable)
	if err := tt.Click(label); err != nil {
		t.Fatalf("press %q: %v", label, err)
	}
}

// s8Master is a window on a master connected to a station that answers the three
// default points.
func s8Master(t *testing.T) (*App, *instance.Manager, *u.Tester, string) {
	t.Helper()
	addr := s3Station(t)
	app := s2App(t, addr)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	app.mu.Lock()
	sess := app.link()
	app.mu.Unlock()
	if err := sess.Connect(t.Context(), sess.Params()); err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(t.Context()) })
	if _, err := sess.Interrogate(t.Context()); err != nil {
		t.Fatalf("interrogate: %v", err)
	}
	if err := tt.Click(i18n.T(i18n.Default, i18n.PaneObjects)); err != nil {
		t.Fatalf("open the points pane: %v", err)
	}
	tt.Frame()
	if err := sess.Disconnect(t.Context()); err != nil {
		t.Fatalf("disconnect: %v", err)
	}
	return app, app.instances, tt, addr
}

// TestPointsGroupedByTypeBlock is S8.1: the pane draws one header per type block
// instead of a flat list.
func TestPointsGroupedByTypeBlock(t *testing.T) {
	_, _, tt, _ := s8Master(t)

	// The station's three defaults are all single points at 1001–1003, so the
	// one block reads M_SP_NA_1 1001–1003.
	want := "M_SP_NA_1 1001–1003"
	if !waitText(t, nil, tt, want) {
		t.Fatalf("the pane has no block header %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestPointTableSavedFromInterrogation is S8.2: the answer becomes a library
// entry whose counts are its own.
func TestPointTableSavedFromInterrogation(t *testing.T) {
	app, m, tt, _ := s8Master(t)

	// The rows live on the open instance's session, which is the link.
	app.mu.Lock()
	rows := len(app.link().Objects().Snapshot())
	app.mu.Unlock()
	if rows == 0 {
		t.Fatalf("the interrogation put nothing in the table")
	}
	pressSavePointTable(t, tt)
	tt.Frame()

	entries := app.datasets.Entries()
	if len(entries) != 1 {
		t.Fatalf("the library holds %d entr(ies) after a save, want 1", len(entries))
	}
	e := entries[0]
	if !e.Usable() {
		t.Fatalf("the saved table is unusable: %s", e.Problem)
	}
	s := e.Summary()
	if s.Rules != 0 {
		t.Fatalf("a point table carries %d rule(s), want 0 (it is a dataset nothing moves)", s.Rules)
	}
	if s.Points != rows {
		t.Fatalf("the entry holds %d point(s), the answer had %d", s.Points, rows)
	}
	// The name is the instance's, which is what the operator called the device.
	if inst, err := m.Get(app.openID.Get()); err == nil && e.Name != inst.Spec.Name {
		t.Fatalf("the entry is named %q, want the instance's %q", e.Name, inst.Spec.Name)
	}

	// And the library screen reads it in the step's wording.
	app.mu.Lock()
	app.screen.Set(screenAssets)
	app.mu.Unlock()
	want := i18n.Tf(i18n.Default, i18n.AssetsSummary, e.Name, s.Categories, s.Points, s.Blocks, s.Rules)
	if !waitText(t, app, tt, want) {
		t.Fatalf("the library does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestWizardImportsPointTable is S8.3: the wizard's picker offers the library's
// entries and its summary counts the one chosen.
func TestWizardImportsPointTable(t *testing.T) {
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)

	// A table of two categories, which is what the summary has to count.
	d := dataset.Dataset{Name: "站 A"}
	d.Blocks = map[dataset.Category][]dataset.Block{
		dataset.AI: {dataset.NewBlock(dataset.TypeMMENA1, 0, 11)},
		dataset.DI: {dataset.NewBlock(dataset.TypeMSPNA1, 1001, 1018)},
		dataset.DO: {dataset.NewBlock(dataset.TypeCSCNA1, 5001, 5008)},
	}
	if err := app.datasets.Save(d, false); err != nil {
		t.Fatalf("seed the library: %v", err)
	}

	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	openDraft(t, tt)
	nextStep(t, tt)
	nextStep(t, tt)

	if err := tt.Click("站 A"); err != nil {
		t.Fatalf("choose the entry: %v", err)
	}
	tt.Frame()

	// The summary is the entry's own counts: 3 categories, 38 points, 3 blocks,
	// no rules — not a constant from the contract.
	want := i18n.Tf(i18n.Default, observableKey(ObsWizardSummary), "站 A", 3, 38, 3, 0)
	if !tt.HasText(want) {
		t.Fatalf("the summary does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
}

// TestPointsMarkUnknownIOA is S8.4: an address the imported table does not
// describe goes to its own group and is counted, never dropped.
func TestPointsMarkUnknownIOA(t *testing.T) {
	// The instance's table describes 1001–1003 but the station also answers 2001
	// and 2002 — a station that grew a block nobody wrote down.
	known := []knownPoint{
		{Type: int(iec.MSPNA1), IOA: 1001},
		{Type: int(iec.MSPNA1), IOA: 1002},
		{Type: int(iec.MSPNA1), IOA: 1003},
	}
	entries := []objects.Entry{
		{IOA: 1001, Type: iec.MSPNA1, Value: "合"},
		{IOA: 1002, Type: iec.MSPNA1, Value: "分"},
		{IOA: 2001, Type: iec.MSPNA1, Value: "合"},
		{IOA: 2002, Type: iec.MSPNA1, Value: "分"},
	}

	blocks, unknown := groupByBlock(entries, known)
	if unknown != 2 {
		t.Fatalf("%d address(es) are unknown, want 2", unknown)
	}
	if len(blocks) != 2 {
		t.Fatalf("%d block(s), want the described one and the unknown one", len(blocks))
	}
	last := blocks[len(blocks)-1]
	if !last.Unknown || len(last.Points) != 2 {
		t.Fatalf("the last block is unknown=%v with %d point(s), want the 2 strays",
			last.Unknown, len(last.Points))
	}
	// The word the step asserts.
	label := i18n.Tf(i18n.Default, i18n.PointsUnknownGroup, unknown)
	if !strings.Contains(label, "未在点表中") || !strings.Contains(label, "2") {
		t.Fatalf("the group reads %q", label)
	}
}

// TestCsvImportRejectsBadType is S8.5: a file whose third line names an unknown
// type is refused by line, and nothing is written.
func TestCsvImportRejectsBadType(t *testing.T) {
	m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)

	path := filepath.Join(t.TempDir(), "bad.csv")
	body := "ioa,type,value,quality,name\n" +
		"1001,M_SP_NA_1,合,0,\n" +
		"1002,M_XX,分,0,\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	app.mu.Lock()
	app.wi.csvPath = path
	app.mu.Unlock()
	app.importCSV()

	app.mu.Lock()
	msg := app.wi.csvError
	app.mu.Unlock()
	if msg == "" {
		t.Fatalf("a bad type was imported without a word")
	}
	// The refusal names the line and the type, which is what the step asserts.
	if !strings.HasPrefix(msg, "第 3 行：") {
		t.Fatalf("the refusal reads %q, want it to start with 第 3 行：", msg)
	}
	if !strings.Contains(msg, "M_XX") {
		t.Fatalf("the refusal does not name the type: %s", msg)
	}
	// And nothing was written: the import is all-or-nothing.
	if got := len(app.datasets.Entries()); got != 0 {
		t.Fatalf("a refused import wrote %d entr(ies)", got)
	}
}
