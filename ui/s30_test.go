package ui

// S30.5 and S30.6 of docs/design/contract.json: the dataset editor's type
// mapping and contiguity refusals (F13.6).
//
// Both steps are one refusal each, and the refusal is the observable: the editor
// draws the contract's id in the contract's words, and the test reads that line
// back off the frame rather than off a field.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/objects"
)

// addBlock types a range into the add-block row and presses 加块.
func addBlock(t *testing.T, tt *u.Tester, from, to string) {
	t.Helper()
	if err := setField(tt, observableText(i18n.Default, ObsDatasetFrom), from); err != nil {
		t.Fatalf("type the first address: %v", err)
	}
	if err := setField(tt, observableText(i18n.Default, ObsDatasetTo), to); err != nil {
		t.Fatalf("type the last address: %v", err)
	}
	if err := tt.Click(observableText(i18n.Default, ObsDatasetAddBlock)); err != nil {
		t.Fatalf("add the block: %v", err)
	}
	tt.Frame()
}

// editorBlocks is how many blocks the draft holds in one category.
func editorBlocks(app *App, cat dataset.Category) int {
	app.mu.Lock()
	defer app.mu.Unlock()
	return len(app.ds.draft.Blocks[cat])
}

// editorProblems is the model's last answer about the draft.
func editorProblems(app *App) []dataset.Problem {
	app.mu.Lock()
	defer app.mu.Unlock()
	return append([]dataset.Problem(nil), app.ds.problems...)
}

// TestIllegalTypeForCategoryRefused is S30.5: a type that does not belong to its
// block's category is refused, and the refusal lists the category's legal types.
func TestIllegalTypeForCategoryRefused(t *testing.T) {
	app, tt := s6App(t)

	// One legal AI block first: 0–5 M_ME_NA_1, the type the picker offers.
	if err := tt.Click(string(dataset.AI)); err != nil {
		t.Fatalf("open the AI tab: %v", err)
	}
	tt.Frame()
	// The picker is what chooses a block's type, and it offers only the
	// category's legal ones: M_SP_NA_1 is not in an AI tab, so the illegal type
	// below cannot be clicked in.
	if tt.HasText(string(dataset.TypeMSPNA1)) {
		t.Fatalf("the AI tab offers %s, which is not an AI type", dataset.TypeMSPNA1)
	}
	// The chosen type's button reads "· M_ME_NC_1", so the picker is pressed
	// away and back: both presses are on plain labels, and the pair shows the
	// choice moving rather than a row that happens to be pre-selected.
	if err := tt.Click(string(dataset.TypeMMENC1)); err != nil {
		t.Fatalf("pick M_ME_NC_1: %v", err)
	}
	tt.Frame()
	if err := tt.Click(string(dataset.TypeMMENA1)); err != nil {
		t.Fatalf("pick M_ME_NA_1: %v", err)
	}
	tt.Frame()
	addBlock(t, tt, "0", "5")

	// A category that is the only one present is not an error: the other three
	// are absent, not empty, and describing one is a whole dataset.
	if probs := editorProblems(app); len(probs) != 0 {
		t.Fatalf("a one-category draft has %d problem(s), want none: %v", len(probs), probs)
	}

	// Put a digital type inside the analog block: the "M_SP_NA_1 in an AI
	// block" the step names. No control can do it — the picker only offers
	// legal types, which is the point of it — so the type arrives the way an
	// imported point table or a corrupt library entry does: written into the
	// block. Everything the operator can press is pressed; this one thing is
	// not a press.
	app.mu.Lock()
	app.ds.retypePoint(dataset.AI, 0, dataset.TypeMSPNA1)
	app.mu.Unlock()
	tt.Frame()

	want := observableText(i18n.Default, ObsDatasetEditorTypeError,
		"M_ME_NA_1, M_ME_NB_1, M_ME_NC_1, M_ME_TF_1")
	if want != "合法类型: M_ME_NA_1, M_ME_NB_1, M_ME_NC_1, M_ME_TF_1" {
		t.Fatalf("the type refusal reads %q, not the contract's line", want)
	}
	if !tt.HasExactText(want) {
		t.Fatalf("the editor does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// The failure branch: an IOA beyond the instance's three-octet field is
	// refused in place, and the draft keeps what it had.
	before := editorBlocks(app, dataset.AI)
	if err := setField(tt, observableText(i18n.Default, ObsDatasetFrom), "16777216"); err != nil {
		t.Fatalf("type an IOA beyond the field: %v", err)
	}
	if err := tt.Click(observableText(i18n.Default, ObsDatasetAddBlock)); err != nil {
		t.Fatalf("add the block: %v", err)
	}
	tt.Frame()
	if got := editorBlocks(app, dataset.AI); got != before {
		t.Fatalf("an IOA beyond the field made a block: %d, want %d", got, before)
	}
	if bad := i18n.T(i18n.Default, i18n.ErrBadIOA); !tt.HasText(bad) {
		t.Fatalf("the editor does not read %q after a too-wide IOA:\n%s",
			bad, strings.Join(tt.Texts(), "\n"))
	}
}

// TestInterleavedTypeSaveRefused is S30.6: AI 0–5 M_ME_NA_1 + 6–10 M_ME_NB_1
// passes, and address 7 going back to M_ME_NA_1 is refused naming IOA 7.
func TestInterleavedTypeSaveRefused(t *testing.T) {
	app, tt := s6App(t)

	if err := tt.Click(string(dataset.AI)); err != nil {
		t.Fatalf("open the AI tab: %v", err)
	}
	tt.Frame()
	addBlock(t, tt, "0", "5")

	// The second block is the other analog type: the type button is the picker
	// the editor draws, not a field written from the test.
	if err := tt.Click(string(dataset.TypeMMENB1)); err != nil {
		t.Fatalf("pick M_ME_NB_1: %v", err)
	}
	tt.Frame()
	addBlock(t, tt, "6", "10")

	// The pair is accepted: each type is one run.
	if probs := editorProblems(app); len(probs) != 0 {
		t.Fatalf("NA 0–5 + NB 6–10 was refused: %v", probs)
	}

	// 7 goes back to M_ME_NA_1, between the NB block's 6 and 8: the NA run is
	// broken, and the address that resumes it is the one named. As above, no
	// control retypes one address of a block, so this is the import path; the
	// tabs, the type buttons and the add-block row above are the operator's.
	app.mu.Lock()
	app.ds.retypePoint(dataset.AI, 7, dataset.TypeMMENA1)
	app.mu.Unlock()
	tt.Frame()

	want := observableText(i18n.Default, ObsDatasetEditorContiguity, 7)
	if want != "IOA 7 断裂" {
		t.Fatalf("the contiguity refusal reads %q, not the contract's line", want)
	}
	if !tt.HasExactText(want) {
		t.Fatalf("the editor does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// The save is refused: a draft with a broken run is not savable, so the
	// button is disabled rather than left to fail afterwards.
	save := i18n.T(i18n.Default, i18n.ActionSaveDataset)
	info, ok := tt.AccessByRole(u.RoleButton, save)
	if !ok {
		t.Fatalf("the editor has no %q button", save)
	}
	if !info.Disabled {
		t.Fatalf("%q is enabled while the draft has a contiguity refusal", save)
	}

	// The failure branch: DI 1001 and AI 1001 together are two points, not a
	// break. A fresh draft holds both in one address and no contiguity refusal.
	app.mu.Lock()
	app.ds.resetDraft()
	app.mu.Unlock()
	tt.Frame()
	addBlock(t, tt, "1001", "1005") // the DI tab is the one the editor opens on

	if err := tt.Click(string(dataset.AI)); err != nil {
		t.Fatalf("open the AI tab: %v", err)
	}
	tt.Frame()
	addBlock(t, tt, "1001", "1005")

	for _, p := range editorProblems(app) {
		if p.Kind == dataset.KindContiguity {
			t.Fatalf("DI 1001 and AI 1001 were read as a break: %v", p)
		}
	}
	if line := observableText(i18n.Default, ObsDatasetEditorContiguity, 1001); tt.HasText(line) {
		t.Fatalf("the editor reads %q for DI 1001 and AI 1001 together", line)
	}
}

// s30APDU wraps an ASDU in one I frame's APCI.
func s30APDU(asdu []byte) []byte {
	return append([]byte{0x68, byte(4 + len(asdu)), 0x00, 0x00, 0x00, 0x00}, asdu...)
}

// s30MSPNA1 is one M_SP_NA_1 frame carrying a single point.
func s30MSPNA1(ioa uint32, on bool) []byte {
	v := byte(0)
	if on {
		v = 1
	}
	return s30APDU([]byte{
		0x01, 0x01, 0x03, 0x00, 0x01, 0x00,
		byte(ioa), byte(ioa >> 8), byte(ioa >> 16), v,
	})
}

// s30MSPTB1 is one M_SP_TB_1 frame: a single point with a CP56 time tag, fixed
// at 2026-12-10 18:30:00.120 in the machine's zone.
func s30MSPTB1(ioa uint32, on bool) []byte {
	v := byte(0)
	if on {
		v = 1
	}
	return s30APDU([]byte{
		0x1E, 0x01, 0x03, 0x00, 0x01, 0x00,
		byte(ioa), byte(ioa >> 8), byte(ioa >> 16), v,
		0x78, 0x00, 0x1E, 0x12, 0x0A, 0x0C, 0x1A,
	})
}

// s30ByDescription finds the first element whose accessibility description
// holds id as one of its lines. A description accumulates a line per call, so
// an exact match would miss the rows carrying both their place and a state.
func s30ByDescription(t *testing.T, tt *u.Tester, id string) (u.AccessInfo, bool) {
	t.Helper()
	for _, ai := range tt.AccessAll() {
		for _, line := range strings.Split(ai.Description, "\n") {
			if line == id {
				return ai, true
			}
		}
	}
	return u.AccessInfo{}, false
}

// s30CountDescription is how many elements carry id in their description.
func s30CountDescription(tt *u.Tester, id string) int {
	n := 0
	for _, ai := range tt.AccessAll() {
		for _, line := range strings.Split(ai.Description, "\n") {
			if line == id {
				n++
				break
			}
		}
	}
	return n
}

// TestUnknownTypeRowShowsHexId is S30.1: a frame whose ASDU type the standard
// does not assign is named by its byte, its summary is the ASDU's first eight
// bytes, expanding it opens F3's detail on the same frame, and a frame that
// arrived short is marked with its length mismatch.
func TestUnknownTypeRowShowsHexId(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	at := time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC)

	// Type 42 (0x2A) is unassigned: the decoder can carry its object, but it
	// has no mnemonic for it.
	asduBytes := []byte{0x2A, 0x01, 0x03, 0x00, 0x01, 0x00, 0xE9, 0x03, 0x00, 0x01}
	a.Sess.Ingest(capture.Entry{Seq: 1, Time: at, Dir: capture.DirIn, PDU: s30APDU(asduBytes)})
	frame(a, tt)

	if !tt.HasText("0x2A") {
		t.Fatalf("the type cell is not 0x2A:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := s30ByDescription(t, tt, ObsLedgerRowType); !ok {
		t.Fatalf("no type cell carries %s", ObsLedgerRowType)
	}
	// The summary is the ASDU's first eight bytes, spaced hex.
	if want := "2A 01 03 00 01 00 E9 03"; !tt.HasText(want) {
		t.Fatalf("the summary is not %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}

	// Expanding the row is F3: the same detail page, tracing the same bytes.
	if err := tt.Click("0x2A"); err != nil {
		t.Fatalf("select the row: %v", err)
	}
	tt.Frame()
	tt.Key(u.Modifiers(0), u.KeyEnter)
	frame(a, tt)
	if got := state(a, func() panel { return a.panel.Get() }); got != panelDetail {
		t.Fatalf("Enter opened panel %v, want detail", got)
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.DetailTitle)) {
		t.Fatalf("the detail page did not open:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The detail names the same type byte the ledger did, not TYPE_42.
	if !tt.HasText("0x2A") {
		t.Fatalf("the detail does not read the type as 0x2A:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// A frame whose length octet claims 16 bytes and arrived with 15.
	a.panel.Set(panelLedger)
	tt.Frame()
	short := s30APDU(asduBytes)[:15]
	a.Sess.Ingest(capture.Entry{Seq: 2, Time: at, Dir: capture.DirIn, PDU: short})
	frame(a, tt)

	if want := "长度不符 · 声明 16 字节，实收 15 字节"; !tt.HasText(want) {
		t.Fatalf("the short frame does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if n := s30CountDescription(tt, ledgerRowTruncatedID); n != 1 {
		t.Fatalf("%d rows are marked truncated, want 1", n)
	}
}

// TestSameValueTenTimesCount10 is S30.2: ten identical values count to ten,
// and only the first is a change.
func TestSameValueTenTimesCount10(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	a.panel.Set(panelObjects)
	at := time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC)
	for i := range 10 {
		a.Sess.Ingest(capture.Entry{
			Seq: uint64(i + 1), Time: at.Add(time.Duration(i) * time.Millisecond),
			Dir: capture.DirIn, PDU: s30MSPNA1(1001, true),
		})
	}
	frame(a, tt)

	if _, ok := s30ByDescription(t, tt, ObsPointsRowChangeCount); !ok {
		t.Fatalf("no points row carries %s:\n%s", ObsPointsRowChangeCount, strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("10") {
		t.Fatalf("the updates cell does not read 10:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// One change in ten repeats: the rest only moved the count. The marker is
	// the row's Changed flag, which the type badge draws as a dot.
	changed := 0
	for _, r := range a.Rows.Snapshot() {
		if r.Changed {
			changed++
		}
	}
	if changed != 1 {
		t.Fatalf("%d frames are marked changed, want 1 (the first)", changed)
	}
	e, ok := a.Sess.Objects().Get(1001)
	if !ok || e.Updates != 10 {
		t.Fatalf("the point holds %+v, want 10 updates", e)
	}
	if e.Changed {
		t.Fatal("the last identical repeat still marks the point changed")
	}
}

// TestCsvExportFourLines is S30.3: three points export as the header plus three
// rows, in the columns the table reads, with RFC 3339 time tags.
func TestCsvExportFourLines(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	a, tt := ledgerApp(t, 64)
	a.panel.Set(panelObjects)
	a.setLanguage(i18n.EN)
	for i, ioa := range []uint32{1001, 1002, 1003} {
		a.Sess.Ingest(capture.Entry{
			Seq: uint64(i + 1), Time: time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC),
			Dir: capture.DirIn, PDU: s30MSPTB1(ioa, i%2 == 0),
		})
	}
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.EN, i18n.ActionExport)); err != nil {
		t.Fatalf("press Export CSV: %v", err)
	}
	frame(a, tt)

	// The observable: what the export line says it wrote.
	info, ok := s30ByDescription(t, tt, ObsPointsExport)
	if !ok {
		t.Fatalf("no export line carries %s:\n%s", ObsPointsExport, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.Tf(i18n.EN, i18n.PointsExportLines, 4); info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPointsExport, info.Name, want)
	}

	files, err := filepath.Glob(filepath.Join(home, "iecscope-objects-*.csv"))
	if err != nil || len(files) != 1 {
		t.Fatalf("export wrote %d file(s) (err %v), want exactly 1", len(files), err)
	}
	blob, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatalf("read the export: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(blob), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("the export has %d line(s), want the header and three rows:\n%s", len(lines), blob)
	}
	if want := strings.Join(objects.CSVHeader, ","); lines[0] != want {
		t.Fatalf("header = %q, want the table's columns %q", lines[0], want)
	}

	// Each row is the table's reading of one point, in the same order, and its
	// stamp is RFC 3339.
	snap := a.Sess.Objects().Snapshot()
	if len(snap) != 3 {
		t.Fatalf("the table holds %d point(s), want 3", len(snap))
	}
	for i, e := range snap {
		cells := strings.Split(lines[i+1], ",")
		if len(cells) != len(objects.CSVHeader) {
			t.Fatalf("row %d has %d cell(s), want %d: %q", i+1, len(cells), len(objects.CSVHeader), lines[i+1])
		}
		if cells[0] != strconv.Itoa(int(e.IOA)) || cells[1] != e.Type.String() ||
			cells[2] != e.Value || cells[4] != e.Time.UTC().Format(time.RFC3339) {
			t.Fatalf("row %d = %v, want the table's %+v", i+1, cells, e)
		}
		if _, err := time.Parse(time.RFC3339, cells[4]); err != nil {
			t.Fatalf("row %d stamp %q is not RFC 3339: %v", i+1, cells[4], err)
		}
	}
}

// TestCsvExportUnwritableExplicit is S30.4: a target that cannot be written is
// named in the error, and neither a half file nor a truncated old one is left.
func TestCsvExportUnwritableExplicit(t *testing.T) {
	a, tt := ledgerApp(t, 64)
	a.panel.Set(panelObjects)
	a.setLanguage(i18n.EN)
	a.Sess.Ingest(capture.Entry{
		Seq: 1, Time: time.Date(2026, 12, 1, 10, 24, 31, 0, time.UTC),
		Dir: capture.DirIn, PDU: s30MSPTB1(1001, true),
	})

	dir := t.TempDir()
	target := filepath.Join(dir, "points.csv")
	const before = "the previous export\n"
	if err := os.WriteFile(target, []byte(before), 0o644); err != nil {
		t.Fatalf("seed the target: %v", err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatalf("make the directory unwritable: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	a.exportTarget = target
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.EN, i18n.ActionExport)); err != nil {
		t.Fatalf("press Export CSV: %v", err)
	}
	frame(a, tt)

	info, ok := s30ByDescription(t, tt, ObsPointsExport)
	if !ok {
		t.Fatalf("no export line carries %s:\n%s", ObsPointsExport, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.EN, i18n.PointsExportError, target)
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsPointsExport, info.Name, want)
	}
	if !strings.Contains(info.Name, target) {
		t.Fatalf("the error does not name the path: %q", info.Name)
	}

	blob, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read the target: %v", err)
	}
	if string(blob) != before {
		t.Fatalf("the failed export changed the file: %q, want %q", blob, before)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read the directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("the failed export left %d file(s), want only the target", len(entries))
	}
}
