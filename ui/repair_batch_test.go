package ui

// Repair-batch acceptance (four-party review fixes): help on both screens
// including 1080 (B-5), nine points columns inside the 1440 card (B-3),
// instance cards top-aligned (B-4), instance-screen gear opens the global
// settings window (I5), and the 窗口总量 traffic label (I5-TxRx).

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/objects"
	"github.com/gythialy/iecscope/internal/session"
)

func hasControlNamed(tt *u.Tester, name string) bool {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name {
			return true
		}
	}
	return false
}

// TestHelpExistsOnBothScreensAnd1080 is B-5's structural assertion: app.help
// (the 帮助 control) exists on the instances screen and in the workspace at
// the 1080 minimum, and pressing it states the pending manual.
func TestHelpExistsOnBothScreensAnd1080(t *testing.T) {
	app, m := instancesApp(t)
	help := i18n.T(i18n.Default, i18n.ActionHelp)

	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	if !hasControlNamed(tt, help) {
		t.Fatalf("instances screen has no %q control:\n%s", help, tt.Texts())
	}
	if err := tt.Click(help); err != nil {
		t.Fatalf("click help on instances: %v", err)
	}
	if got := state(app, func() string { return app.notice }); got != i18n.T(i18n.Default, i18n.HelpPending) {
		t.Fatalf("help notice = %q, want pending line", got)
	}
	// The gear on this screen opens the global settings window directly.
	gear := i18n.T(i18n.Default, i18n.ActionSettings)
	if err := tt.Click(gear); err != nil {
		t.Fatalf("click instances gear: %v\n%s", err, tt.Texts())
	}
	frame(app, tt)
	if !app.settingsOpen() {
		t.Fatal("instances gear did not open the settings window")
	}
	edit(app, func() { app.setSettingsOpen(false) })

	// A workspace at the 1080 minimum keeps all three topbar buttons.
	if _, err := m.Create(instance.Spec{Name: "RTU-H", Role: instance.Slave, Proto: instance.Proto104, Port: freePort(t), CA: 1}); err != nil {
		t.Fatal(err)
	}
	edit(app, func() { app.refreshInstances() })
	// Open the first instance's workspace by row press.
	rows := m.List()
	if len(rows) == 0 {
		t.Fatal("no instance to open")
	}
	tt2 := u.NewTester(app.View, 1080, 720)
	tt2.Frame()
	if err := tt2.Click(rows[0].Spec.Name); err != nil {
		t.Fatalf("open workspace: %v\n%s", err, tt2.Texts())
	}
	frame(app, tt2)
	tt2.Resize(1080, 720)
	frame(app, tt2)
	for _, name := range []string{help, gear, themeLabel(false, i18n.Default)} {
		if !hasControlNamed(tt2, name) {
			t.Errorf("1080 workspace is missing topbar control %q", name)
		}
	}
}

// TestPointsColumnsFit1440Card is B-3's regression floor: the nine fixed
// widths sum to at most the 1440 middle-card inner width (564). The budget
// alone cannot prove the rendered frame fits — the inspector's Grow/Basis
// once split the row's slack so the card was ~460 wide and the arithmetic
// still passed — so the proof of fit is the rendered geometry below
// (TestPointsGeometry1440). This sum stays as the lower-bound budget the
// geometry must satisfy.
func TestPointsColumnsFit1440Card(t *testing.T) {
	if pointsFixedSum1440 > 564 {
		t.Fatalf("fixed points columns sum to %d, want <= 564 (1440 card inner)", pointsFixedSum1440)
	}
	app := panelApp()
	cols := app.pointsColumns()
	// panelApp has no window; Current() is nil headless-off-frame, so the
	// wide set is expected here.
	if len(cols) != 9 {
		t.Fatalf("headless columns = %d, want 9", len(cols))
	}
	tt := u.NewTester(func() {
		app.drawFrame(func() { app.objectsPanel(paletteFor(false)) })
	}, 1440, 900)
	tt.Frame()
	for _, hdr := range []string{"名称", "IOA", "类型", "值", "来源", "品质", "时标", "COT", "更新"} {
		found := false
		for _, txt := range tt.Texts() {
			if txt == hdr {
				found = true
			}
		}
		if !found {
			t.Errorf("1440 points header %q not drawn", hdr)
		}
	}
	// Narrow: 时标 folds away, 值 stays. The fold decision is read inside a
	// frame (Current is only valid there), so assert off the drawn texts.
	tt.Resize(1080, 720)
	tt.Frame()
	has := func(want string) bool {
		for _, txt := range tt.Texts() {
			if txt == want {
				return true
			}
		}
		return false
	}
	if has("时标") {
		t.Error("1080 pane still draws 时标 header, want folded by rule")
	}
	if !has("值") {
		t.Error("1080 pane lost 值 header")
	}
}

// geomBox is one node's laid-out (unclipped) box in window DIPs, read off
// Tester.Access(): Bounds there is the node's shownBox before scroll
// clipping, which is what an overflow past a card edge looks like. The
// clipped Accessibility copy (AccessAll) would hide exactly that: a cell
// drawn past the card but clipped by the ScrollView reads as fitting.
type geomBox struct {
	label string
	box   u.Rect
	index int
}

func geomRight(b u.Rect) float32 { return b.X + b.W }

// geomNodes returns every tree node's box in tree order.
func geomNodes(tt *u.Tester) []geomBox {
	nodes := tt.Access().Nodes
	out := make([]geomBox, 0, len(nodes))
	for i, n := range nodes {
		out = append(out, geomBox{
			label: n.Label,
			box:   u.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)},
			index: i,
		})
	}
	return out
}

// geomFirst finds the first node carrying label.
func geomFirst(nodes []geomBox, label string) (geomBox, bool) {
	for _, n := range nodes {
		if n.label == label {
			return n, true
		}
	}
	return geomBox{}, false
}

// geomPointsCard finds the points card from its row buttons, which fill
// the card's content box. Measured on the fixed 1440×900 full-window
// frame: card X=466, row right=1027 is the card's inner right edge (the
// button's own left border is inside that box, so the card's outer right
// is row right + 1 border = 1028). The inspector's outer left measures
// 1040 (outer right 1428 − width 388) = card outer right + the row's
// 12px gap. The header row is
// padded (0,8) inside the card, so the last column may reach row right
// − 8 = 1019 (measured 更新 right=1019.0).
func geomPointsCard(nodes []geomBox, rowLabel string) (cardRight, innerRight float32, ok bool) {
	row, found := geomFirst(nodes, rowLabel)
	if !found {
		return 0, 0, false
	}
	cardRight = geomRight(row.box) + 1
	innerRight = geomRight(row.box) - 8
	return cardRight, innerRight, true
}

// geomInspector measures the inspector column from its full-width
// content (the export heading row): content width = column width −
// horizontal padding (14+14) − border (1+1). Both inspector forms pad
// their content (12,14) — the unselected column itself, the selected
// column's inner sections — so the same witness works for both.
// Measured on the fixed frame: content W=358 → width 388; content right
// 1413 → outer right 1428 (+14 padding +1 border); outer left =
// 1428−388 = 1040.
func geomInspector(nodes []geomBox) (width, outerRight float32, ok bool) {
	exp, found := geomFirst(nodes, i18n.T(i18n.Default, i18n.InspectorExport))
	if !found {
		return 0, 0, false
	}
	// Content box → border box: +14 right padding and +1 right border.
	width = exp.box.W + 28 + 2
	outerRight = geomRight(exp.box) + 14 + 1
	return width, outerRight, true
}

// TestPointsGeometry1440 is B-3's proof: on a rendered 1440×900 full-window
// frame (sidebar included, so the card gets its real width), the nine
// columns stay inside the points card and the inspector holds its 388
// width without overlapping the card — selected and unselected alike. The
// unfixed frame failed this: header 更新 right=984.9 vs inner right 916.5
// (card 466–925.5), COT right=974, inspector content 459.5 wide.
func TestPointsGeometry1440(t *testing.T) {
	app := panelApp()
	for i, ioa := range []uint32{1001, 1002} {
		app.Sess.Ingest(capture.Entry{
			Seq:  uint64(i + 1),
			Time: time.Date(2026, 12, 10, 18, 30, 0, 120000000, time.UTC),
			Dir:  capture.DirIn, PDU: s30MSPTB1(ioa, i%2 == 0),
		})
	}
	edit(app, func() { app.panel.Set(panelObjects) })
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	tt.Frame()

	rowLabel := i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)
	updLabel := i18n.T(i18n.Default, i18n.ColUpdates)
	cotLabel := i18n.T(i18n.Default, i18n.ColCause)

	check := func(state string) {
		t.Helper()
		nodes := geomNodes(tt)
		cardRight, innerRight, ok := geomPointsCard(nodes, rowLabel)
		if !ok {
			t.Fatalf("%s: points row %q not in tree:\n%s", state, rowLabel, tt.Texts())
		}
		upd, okUpd := geomFirst(nodes, updLabel)
		cot, okCot := geomFirst(nodes, cotLabel)
		if !okUpd || !okCot {
			t.Fatalf("%s: header 更新/COT missing (upd=%v cot=%v):\n%s", state, okUpd, okCot, tt.Texts())
		}
		// Cell values, not only headers: the data cells share the header row's
		// widths, but their boxes prove the squeeze reached the rows too.
		if got := geomRight(upd.box); got > innerRight+0.5 {
			t.Errorf("%s: last column %q right=%.1f exceeds card inner right %.1f (card outer %.1f)",
				state, updLabel, got, innerRight, cardRight)
		}
		if got := geomRight(cot.box); got > innerRight+0.5 {
			t.Errorf("%s: COT column right=%.1f exceeds card inner right %.1f (card outer %.1f)",
				state, got, innerRight, cardRight)
		}
		// Every fixed column header must end inside the card, in order.
		x := float32(0)
		for _, key := range []i18n.Key{
			i18n.ColPointName, i18n.ColIOA, i18n.ColType, i18n.ColValue,
			i18n.ColSource, i18n.ColQuality, i18n.ColStamp, i18n.ColCause,
		} {
			hdr, found := geomFirst(nodes, i18n.T(i18n.Default, key))
			if !found {
				t.Fatalf("%s: header %q missing from tree", state, i18n.T(i18n.Default, key))
			}
			if hdr.box.X < x-0.5 {
				t.Errorf("%s: header %q at x=%.1f overlaps previous column ending %.1f",
					state, hdr.label, hdr.box.X, x)
			}
			if r := geomRight(hdr.box); r > innerRight+0.5 {
				t.Errorf("%s: header %q right=%.1f exceeds card inner right %.1f",
					state, hdr.label, r, innerRight)
			}
			x = geomRight(hdr.box)
		}
		inspW, inspRight, okInsp := geomInspector(nodes)
		if !okInsp {
			t.Fatalf("%s: inspector export heading missing:\n%s", state, tt.Texts())
		}
		// Inspector holds inspectorWide (388): content W 358 + padding 28 +
		// border 2. Allow ±2 for layout rounding, nothing more — the bug
		// made it 489.5.
		if d := math.Abs(float64(inspW - inspectorWide)); d > 2 {
			t.Errorf("%s: inspector width=%.1f, want ~%.0f (content+padding+border)", state, inspW, float64(inspectorWide))
		}
		// No overlap: the inspector's outer left (measured 1040) must
		// start at or after the card's outer right (1028) — the row's
		// 12px gap sits between them.
		inspLeft := inspRight - inspW
		if inspLeft < cardRight-0.5 {
			t.Errorf("%s: inspector left=%.1f overlaps points card right=%.1f (width=%.1f)",
				state, inspLeft, cardRight, inspW)
		}
	}

	check("unselected")
	edit(app, func() { app.pointSel = 1001 })
	tt.Frame()
	tt.Frame()
	check("selected")
}

// TestInstanceCardsTopAligned measures B-4 on a drawn frame: the first list
// card's top and the detail card's top agree within 1px, selected or not.
func TestInstanceCardsTopAligned(t *testing.T) {
	app, m := instancesApp(t)
	for _, name := range []string{"RTU-A", "RTU-B"} {
		if _, err := m.Create(instance.Spec{Name: name, Role: instance.Slave, Proto: instance.Proto104, Port: freePort(t), CA: 1}); err != nil {
			t.Fatal(err)
		}
	}
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()
	tt.Frame()
	// Measure card tops, not text tops: the first list card's name button
	// sits at the card top (padding 10,11 → button inset 11 below the
	// ScrollView top is the card's own chrome), and the detail title sits
	// 16px (card padding) below its card top. The acceptance is card-top
	// to card-top within 1px, so normalize both to their card edges:
	// list card top = button Y − 11 (Padding(10,12) row inset measured on
	// the probe frame: ScrollView 96 → button 107); detail card top =
	// title Y − 16. Simpler and stabler: compare the two columns' first
	// content edges directly — button Y vs title Y − 5 — no: measure the
	// ScrollView (role 12) top against title−16. The ScrollView is the
	// unnamed role-12 entry at the list's top.
	listCardButtonY := func(name string) (float32, bool) {
		for _, ai := range tt.AccessAll() {
			if ai.Name == name && ai.Role == u.RoleButton {
				return ai.Bounds.Y, true
			}
		}
		return 0, false
	}
	check := func(wantDetailPrefix string) {
		t.Helper()
		by, ok1 := listCardButtonY("RTU-A")
		detail, ok2 := tt.Find(wantDetailPrefix)
		if !ok1 || !ok2 {
			t.Fatalf("alignment fixtures missing: card=%v detail=%v texts=%v", ok1, ok2, tt.Texts())
		}
		// Card tops: list button is 11px below its card top (row padding
		// 10 + border 1); detail title is 17px below its card top
		// (padding 16 + border 1). Normalize both to card-top Y.
		listTop, detailTop := by-11, detail.Y-17
		if d := math.Abs(float64(listTop - detailTop)); d > 1 {
			t.Fatalf("first card top %.1f vs detail card top %.1f, differ %.1fpx, want <=1", listTop, detailTop, d)
		}
	}
	check("选中 RTU-A")
	// Unselected-open variant: open state follows the second row.
	edit(app, func() { app.openID.Set(m.List()[1].ID) })
	frame(app, tt)
	frame(app, tt)
	check("选中 RTU-B")
}

// TestTrafficLabelledWindowTotal is I5-TxRx: overview and instance detail
// label the shared ledger totals as window totals, never per-instance.
func TestTrafficLabelledWindowTotal(t *testing.T) {
	app, m := instancesApp(t)
	master, err := m.Create(instance.Spec{Name: "RTU-T", Role: instance.Master, Proto: instance.Proto104, Host: "127.0.0.1", Port: freePort(t), CA: 1})
	if err != nil {
		t.Fatal(err)
	}
	edit(app, func() {
		app.openID.Set(master.ID)
		app.sessionFor(master)
	})
	for i := 0; i < 3; i++ {
		app.Rows.Append(ledger.Row{Seq: uint64(i + 1), Dir: ledger.Tx, Length: 6})
	}
	app.Rows.Append(ledger.Row{Seq: 4, Dir: ledger.Rx, Length: 6})
	inst, err := m.Get(master.ID)
	if err != nil {
		t.Fatal(err)
	}
	// The number still comes from the window ledger; the label carries the
	// 口径 so it cannot be read as this instance's own traffic.
	if got := app.trafficLine(i18n.Default, inst); got != i18n.Tf(i18n.Default, i18n.OverviewTraffic, 3, 1) {
		t.Fatalf("traffic=%q, want window 3/1", got)
	}
	if lbl := i18n.T(i18n.Default, i18n.FieldTrafficWindow); lbl != "收发（窗口总量）" {
		t.Fatalf("window-total label = %q", lbl)
	}
	// Row.Path proof: single-link rows carry empty Path, redundant rows an
	// A/B plane — neither is an instance id, so no per-instance filter exists.
	rows := app.Rows.Snapshot()
	for _, r := range rows {
		if r.Path == master.ID {
			t.Fatal("a ledger row carries an instance id as Path")
		}
	}
	_ = objects.Entry{}
	_ = session.New
}

// ── B-3 方案A多宽几何（Evaluator 第13轮升格项）────────────────────────────

// geomSeq returns every node carrying label, in tree order.
func geomSeq(nodes []geomBox, label string) []geomBox {
	var out []geomBox
	for _, n := range nodes {
		if n.label == label {
			out = append(out, n)
		}
	}
	return out
}

// geomHeaderChain asserts the header boxes in cols order never overlap
// (x >= previous right − tolerance) and every right edge stays at or inside
// innerRight + tolerance. It returns the last column's measured right.
func geomHeaderChain(t *testing.T, ctx string, nodes []geomBox, innerRight float32, cols []i18n.Key) float32 {
	t.Helper()
	x := float32(0)
	last := float32(0)
	for _, key := range cols {
		hdr, found := geomFirst(nodes, i18n.T(i18n.Default, key))
		if !found {
			t.Errorf("%s: header %q missing", ctx, i18n.T(i18n.Default, key))
			continue
		}
		if hdr.box.X < x-0.5 {
			t.Errorf("%s: header %q x=%.1f overlaps previous right %.1f", ctx, hdr.label, hdr.box.X, x)
		}
		if r := geomRight(hdr.box); r > innerRight+0.5 {
			t.Errorf("%s: header %q right=%.1f exceeds card inner right %.1f", ctx, hdr.label, r, innerRight)
		}
		x = geomRight(hdr.box)
		last = x
	}
	return last
}

// geomRowChain asserts one data row's cells (labels in column order) neither
// overlap nor pass the card inner right. Boxes come from Find (shown boxes):
// the row button's children are presentational in the accessibility tree, so
// Access().Nodes carries no cell boxes for them. The x-order gate rejects
// toolbar twins (总召 sits left of every data cell): each cell must start at
// or after the previous cell's right, starting from the card's left edge.
func geomRowChain(t *testing.T, ctx string, tt *u.Tester, cardLeft, innerRight float32, labels []string) {
	t.Helper()
	x := cardLeft
	for _, label := range labels {
		cell, found := tt.Find(label)
		if !found {
			t.Errorf("%s: data cell %q not found", ctx, label)
			continue
		}
		if cell.X < x-0.5 {
			t.Errorf("%s: cell %q x=%.1f overlaps previous right %.1f", ctx, label, cell.X, x)
		}
		if r := cell.X + cell.W; r > innerRight+0.5 {
			t.Errorf("%s: cell %q right=%.1f exceeds card inner right %.1f", ctx, label, r, innerRight)
		}
		x = cell.X + cell.W
	}
}

// geomExactText asserts label appears exactly (no ellipsis-truncated sibling
// carrying a prefix of it). The data cells ellipsis their *display*; the
// accessibility label is the drawn text, so a truncated 时标 would surface
// here as "10:30:00.…"-shaped text instead of the full HH:MM:SS.mmm.
func geomExactText(t *testing.T, ctx string, tt *u.Tester, want string) {
	t.Helper()
	if !tt.HasExactText(want) {
		var near []string
		for _, tx := range tt.Texts() {
			if strings.Contains(tx, want[:4]) || strings.Contains(tx, "…") || strings.Contains(tx, "...") {
				near = append(near, tx)
			}
		}
		t.Errorf("%s: full text %q not drawn verbatim (near: %q)", ctx, want, near)
	}
}

// b3SessionApp is the multi-width fixture: two session-injected points with a
// fixed capture time, on the objects pane of a full-window frame. The session
// stamps rows at ingest (source word from the stamped entry's Source, 时标
// from its Time in UTC — 18:30 → 10:30 on a UTC-8 host), so expectations are
// computed from the stamped entries, never hardcoded.
func b3SessionApp(t *testing.T) (*App, *u.Tester, string, string, string) {
	t.Helper()
	app := panelApp()
	app.Sess.Ingest(capture.Entry{
		Seq:  1,
		Time: time.Date(2026, 12, 10, 18, 30, 0, 120000000, time.UTC),
		Dir:  capture.DirIn, PDU: s30MSPTB1(1001, true),
	})
	app.Sess.Ingest(capture.Entry{
		Seq:  2,
		Time: time.Date(2026, 12, 10, 18, 30, 1, 0, time.UTC),
		Dir:  capture.DirIn, PDU: s30MSPTB1(1002, false),
	})
	edit(app, func() { app.panel.Set(panelObjects) })
	tt := u.NewTester(app.View, 1440, 900)
	rows := app.Sess.Objects().Snapshot()
	var stamp, srcWord string
	for _, e := range rows {
		if e.IOA == 1001 {
			stamp = e.Time.UTC().Format("15:04:05.000")
			srcWord = app.sourceLabel(i18n.Default, app.Sess.Source(e.IOA))
		}
	}
	if stamp == "" || srcWord == "" {
		t.Fatal("fixture: stamped row 1001 missing")
	}
	return app, tt, stamp, "COT(3)", srcWord
}

// TestPointsGeometryMultiWidth is B-3 方案A's proof across the window range:
// full-window frames (app.View, sidebar included) at every width in the set,
// unselected and really-clicked-selected, asserting header+data geometry
// against a card inner right derived from the row button itself.
func TestPointsGeometryMultiWidth(t *testing.T) {
	widths := []float32{1080, 1180, 1279, 1280, 1290, 1300, 1320, 1360, 1400, 1439, 1440, 1441}
	app, tt, stamp, cot, val1001 := b3SessionApp(t)
	rowLabel := i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)

	resident := func(w float32) bool { return w >= 1440 }
	wideCols := []i18n.Key{
		i18n.ColPointName, i18n.ColIOA, i18n.ColType, i18n.ColValue,
		i18n.ColSource, i18n.ColQuality, i18n.ColStamp, i18n.ColCause, i18n.ColUpdates,
	}
	narrowCols := []i18n.Key{
		i18n.ColPointName, i18n.ColIOA, i18n.ColType, i18n.ColValue,
		i18n.ColSource, i18n.ColQuality, i18n.ColCause, i18n.ColUpdates,
	}

	frameAt := func(w float32) {
		tt.Resize(w, 900)
		tt.Frame()
		tt.Frame()
	}

	check := func(w float32, state string) {
		t.Helper()
		ctx := fmt.Sprintf("w=%.0f/%s", w, state)
		nodes := geomNodes(tt)
		cardRight, innerRight, ok := geomPointsCard(nodes, rowLabel)
		if !ok {
			t.Fatalf("%s: row %q missing:\n%s", ctx, rowLabel, tt.Texts())
		}
		rowHit, _ := geomFirst(nodes, rowLabel)
		cols := wideCols
		if w < 1280 {
			cols = narrowCols
		}
		geomHeaderChain(t, ctx, nodes, innerRight, cols)

		// Data row: full strings, in order, inside the card, scoped to the
		// row box. 时标 folds below 1280 (its value lives in the inline
		// inspector then, as "HH:MM:SS.mmm UTC").
		rowLabels := []string{"—", "1001", val1001}
		if w >= 1280 {
			// Two-line stamp: main line only in the horizontal chain (the
			// fraction line stacks under it at the same x; its glyph fit is
			// TestPointsStampGlyphFits's proof).
			main, _, _ := strings.Cut(stamp, ".")
			rowLabels = append(rowLabels, main)
		}
		rowLabels = append(rowLabels, cot, "1")
		geomRowChain(t, ctx, tt, rowHit.box.X, innerRight, rowLabels)
		geomExactText(t, ctx, tt, cot)
		if w >= 1280 {
			main, frac, _ := strings.Cut(stamp, ".")
			geomExactText(t, ctx, tt, main)
			geomExactText(t, ctx, tt, "."+frac)
		}
		if w < 1280 && state == "unselected" {
			// Folded 时标: the header label is absent from the tree and no
			// data cell carries the stamp (the selected inline readout
			// legitimately carries "stamp UTC" below the row instead).
			if len(geomSeq(nodes, i18n.T(i18n.Default, i18n.ColStamp))) != 0 {
				t.Errorf("%s: 时标 header drawn below 1280, want folded", ctx)
			}
			if tt.HasExactText(stamp) {
				t.Errorf("%s: 时标 data cell %q drawn below 1280, want folded", ctx, stamp)
			}
		}

		if resident(w) {
			inspW, inspRight, okInsp := geomInspector(nodes)
			if !okInsp {
				t.Fatalf("%s: resident inspector export heading missing:\n%s", ctx, tt.Texts())
			}
			if d := math.Abs(float64(inspW - inspectorWide)); d > 2 {
				t.Errorf("%s: inspector width=%.1f, want ~%.0f", ctx, inspW, float64(inspectorWide))
			}
			if left := inspRight - inspW; left < cardRight-0.5 {
				t.Errorf("%s: inspector left=%.1f overlaps card right=%.1f", ctx, left, cardRight)
			}
			if state == "selected" {
				// Selected resident inspector carries the point readout.
				geomExactText(t, ctx, tt, i18n.Tf(i18n.Default, i18n.InspectorSelectedPoint, 1001, "合"))
			}
		} else {
			// Inline band: no 388 rail. Unselected, the export heading sits
			// in the card flow; selected, the inline readout block expands
			// under the row (the station force flip is
			// TestPointsInlineForceClick below — this fixture is no station).
			if state == "selected" {
				geomExactText(t, ctx, tt, stamp+" UTC")
			}
		}
	}

	for _, w := range widths {
		frameAt(w)
		edit(app, func() { app.pointSel = 0 })
		tt.Frame()
		tt.Frame()
		check(w, "unselected")

		// Real click selection (not a field write): the row press sets
		// pointSel and opens the drawer; the next frames draw the
		// inspector form for this width.
		if err := tt.Click(rowLabel); err != nil {
			t.Fatalf("w=%.0f click row: %v\n%s", w, err, tt.Texts())
		}
		tt.Frame()
		tt.Frame()
		if got := state(app, func() uint32 { return app.pointSel }); got != 1001 {
			t.Fatalf("w=%.0f click did not select 1001 (pointSel=%d)", w, got)
		}
		check(w, "selected")
		edit(app, func() { app.pointSel = 0 })
		tt.Frame()
	}
}

// TestPointsStampGlyphFits is B-3 step-3's glyph verdict. Measured first:
// the single-line "HH:MM:SS.mmm" (12 glyphs) ellipsised inside the 88px
// column at typeData — the crop showed "10:30:00.1…" — so the cell now
// splits HH:MM:SS / .mmm across two lines (总账不变: 540 ≤ 564). The proof:
// both fragments draw verbatim (Find), their boxes tile the 88px column,
// the combined reading HH:MM:SS.mmm is exact, and no ink spills past the
// column's right edge. Crops are kept under /tmp/b3shots for the eyeball.
func TestPointsStampGlyphFits(t *testing.T) {
	_, tt, stamp, _, _ := b3SessionApp(t)
	tt.Resize(1440, 900)
	tt.Frame()
	tt.Frame()
	main, frac, _ := strings.Cut(stamp, ".")
	if frac == "" {
		t.Fatalf("fixture stamp %q has no fraction to split", stamp)
	}
	mainBox, okMain := tt.Find(main)
	fracBox, okFrac := tt.Find("." + frac)
	if !okMain || !okFrac {
		t.Fatalf("split stamp fragments missing (main=%v frac=%v):\n%s", okMain, okFrac, tt.Texts())
	}
	for _, c := range []struct {
		name string
		box  u.Rect
	}{{"main", mainBox}, {"frac", fracBox}} {
		if c.box.W < 87 || c.box.W > 89 {
			t.Errorf("%s fragment width=%.1f, want ~88 (colPointStamp)", c.name, c.box.W)
		}
		if c.box.X < mainBox.X-0.5 {
			t.Errorf("%s fragment x=%.1f left of main %.1f", c.name, c.box.X, mainBox.X)
		}
	}
	// The full HH:MM:SS.mmm reading is exact: fragments present verbatim,
	// and no ellipsis-truncated sibling of either fragment on screen.
	geomExactText(t, "glyph/1440", tt, main)
	geomExactText(t, "glyph/1440", tt, "."+frac)
	for _, tx := range tt.Texts() {
		if tx == main+"…" || tx == "."+frac+"…" || tx == stamp+"…" {
			t.Errorf("truncated stamp sibling %q on screen", tx)
		}
	}
	// Ink stays inside the column: the 2px gutter before the COT column
	// (which starts exactly at this column's right edge) must be empty in
	// the cell's two-line band — an ellipsised stamp would push its "…"
	// flush into that gutter. The COT column's own ink starts at the edge.
	img := tt.Image()
	b := img.Bounds()
	y0 := int(min(mainBox.Y, fracBox.Y))
	y1 := int(max(mainBox.Y+mainBox.H, fracBox.Y+fracBox.H))
	darkGutter := 0
	for y := y0; y < y1 && y < b.Dy(); y++ {
		for x := int(mainBox.X + mainBox.W - 2); x < int(mainBox.X+mainBox.W) && x < b.Dx(); x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r>>8 < 90 && g>>8 < 90 && bl>>8 < 90 {
				darkGutter++
			}
		}
	}
	if darkGutter > 0 {
		t.Errorf("stamp ink reaches column right gutter (%d dark px, right=%.1f) — ellipsised?", darkGutter, mainBox.X+mainBox.W)
	}
	outDir := os.Getenv("B3SHOTDIR")
	if outDir == "" {
		outDir = "/tmp/b3shots"
	}
	_ = os.MkdirAll(outDir, 0o755)
	cx0, cy0 := max(0, int(mainBox.X)-4), max(0, y0-4)
	cx1, cy1 := min(b.Dx(), int(mainBox.X+mainBox.W)+4), min(b.Dy(), y1+4)
	crop := image.NewRGBA(image.Rect(0, 0, cx1-cx0, cy1-cy0))
	for y := cy0; y < cy1; y++ {
		for x := cx0; x < cx1; x++ {
			crop.Set(x-cx0, y-cy0, img.At(x, y))
		}
	}
	if f, err := os.Create(filepath.Join(outDir, "stamp-crop-1440.png")); err == nil {
		defer func() { _ = f.Close() }()
		if err := png.Encode(f, crop); err != nil {
			t.Logf("stamp crop encode: %v", err)
		}
	} else {
		t.Logf("stamp crop: %v (glyph verdict stands on Find+ink)", err)
	}
}

// TestPointsInlineForceClick closes the narrow-state click gap: in the
// 1280–1439 inline band (and below 1280), selecting a station row expands
// the inline inspector under the row, and its 强制… / 取消强制 buttons
// really flip the station's forced set. The wide rail's twin is
// TestForceInspectorClickReachesStation (1440).
func TestPointsInlineForceClick(t *testing.T) {
	for _, w := range []float32{1180, 1280, 1360, 1439} {
		t.Run(fmt.Sprintf("w=%.0f", w), func(t *testing.T) {
			m := instance.NewManager(t.TempDir(), instance.DefaultCeiling)
			t.Cleanup(func() { _ = m.Close() })
			inst, err := m.Create(instance.Spec{
				Name: "RTU-B3", Role: instance.Slave, Proto: instance.Proto104,
				Port: freePort(t), CA: 1,
				Rules: []instance.Rule{
					{IOA: 1001, Every: int64(100 * time.Millisecond), Op: "toggle"},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := m.Start(t.Context(), inst.ID); err != nil {
				t.Fatal(err)
			}
			app := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
			app.lang.Set(i18n.Default)
			tt := u.NewTester(app.View, w, 900)
			tt.Frame()
			app.mu.Lock()
			app.openInstance(inst.ID)
			app.panel.Set(panelObjects)
			app.mu.Unlock()
			tt.Frame()
			tt.Frame()

			force := i18n.T(i18n.Default, i18n.ActionForcePoint)
			release := i18n.T(i18n.Default, i18n.ActionReleaseForce)
			if m.Forced(inst.ID, 1001) {
				t.Fatal("fixture starts forced")
			}
			rowLabel := i18n.Tf(i18n.Default, i18n.PointsRowLabel, 1001)
			if err := tt.Click(rowLabel); err != nil {
				t.Fatalf("click row: %v\n%s", err, tt.Texts())
			}
			tt.Frame()
			tt.Frame()
			if got := state(app, func() uint32 { return app.pointSel }); got != 1001 {
				t.Fatalf("click did not select (pointSel=%d)", got)
			}
			if !tt.HasText(force) {
				t.Fatalf("inline expansion has no force button:\n%s", tt.Texts())
			}
			// Inline means inside the card's width, under the row — the
			// release button's box sits left of the card's right edge.
			nodes := geomNodes(tt)
			_, innerRight, okCard := geomPointsCard(nodes, rowLabel)
			if !okCard {
				t.Fatalf("points card missing:\n%s", tt.Texts())
			}
			if rel, found := geomFirst(nodes, release); !found {
				t.Fatalf("inline release button missing:\n%s", tt.Texts())
			} else if geomRight(rel.box) > innerRight+1 {
				t.Errorf("inline release right=%.1f past card inner %.1f — looks like a rail", geomRight(rel.box), innerRight)
			}
			if err := tt.Click(force); err != nil {
				t.Fatalf("click inline force: %v\n%s", err, tt.Texts())
			}
			tt.Frame()
			tt.Frame()
			if !m.Forced(inst.ID, 1001) {
				t.Fatal("inline force click did not pin the station point")
			}
			if !waitRowSource(t, app, tt, 1001, i18n.SourceForced) {
				t.Fatalf("row does not read forced after inline pin:\n%s", tt.Texts())
			}
			if err := tt.Click(release); err != nil {
				t.Fatalf("click inline release: %v\n%s", err, tt.Texts())
			}
			tt.Frame()
			tt.Frame()
			if m.Forced(inst.ID, 1001) {
				t.Fatal("inline release click did not clear the pin")
			}
			if !waitRowSource(t, app, tt, 1001, i18n.SourceRulePeriodic) {
				t.Fatalf("row does not return to rule source after inline release:\n%s", tt.Texts())
			}
		})
	}
}
