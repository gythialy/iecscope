package ui

// The canvas's L0 snapshot: what each screen actually renders, as text, so a
// script can hold it against the artboard it was designed on. It is not a test
// of behaviour — it is the evidence a behaviour test cannot give, because a
// step assertion only knows the words it names and is blind to the rows beside
// them.
//
// The gap this closes: the contract recorded that Overview-A serves F1.6, F5.2,
// F9.2, F10.1 and F10.2, and the implementation passed every gate while drawing
// five of the board's twelve rows. Nothing compared the screen with the board.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// structureDumpPath is where the snapshot lands, relative to the repository: the
// gate reads it from the root, and `go test` runs with the package's folder as
// the working directory, so the path is resolved up from there.
const structureDumpPath = "build/canvas/structure.json"

// structureDump is the whole file. `controls` is what 06's structure gate reads:
// how many reachable controls carry each id the contract declares owns. The
// screens are the per-region text, which the two canvas comparators read.
//
// It used to be a bare array of {panel, screen, texts}. The array shape is why
// the structure gate reported all 21 declared ids as "declared, never rendered":
// it read `dump.controls`, got undefined, and counted every entry zero. A gate
// that was red for a format mismatch teaches people to ignore it.
type structureDump struct {
	Controls map[string]int `json:"controls"`
	Screens  []screenDump   `json:"screens"`
	// Slots is the same window read as a structure: one entry per node the board
	// annotated, with what it looks like once drawn. 06's slot parity compares
	// this with the board's data-slot attributes — the layer every other gate is
	// blind to (a row with three actions and a row with one are "the row exists"
	// to all of them).
	Slots []slotDump `json:"slots"`
}

// slotDump is one annotated node as the window draws it. The fields are exactly
// what a board's data-* attributes claim, in the window's words.
type slotDump struct {
	// ID is the contract's name for this node, as the board wrote it in
	// data-slot. Filled by the board→window map below, not taken from the view.
	ID   string `json:"id"`
	Role string `json:"role"`
	// Shown is whether it is on the settled frame at all.
	Shown bool `json:"shown"`
	// Children are the ids nested inside it.
	Children []string `json:"children"`
	// Actions is how many pressable controls it holds — what data-when="hover"
	// has to produce.
	Actions int `json:"actions"`
	// Label is the accessible name, for the actions the board names by word.
	Label string `json:"label,omitempty"`
}

// screenDump is one screen: its texts both flat and split by the region whose
// box they fall in. The flat list is what a screenshot would show; the regions
// are what makes a frame comparison mean "the topbar has these" instead of "this
// word is somewhere in the window".
type screenDump struct {
	Panel   string              `json:"panel"`
	Screen  string              `json:"screen"`
	Regions map[string][]string `json:"regions"`
	Texts   []string            `json:"texts"`
}

// regionOf says which of the four shared regions a box belongs to, from where it
// actually renders. This is the only honest source: the alternative is asking the
// view which region it thinks it drew, which is the same code the comparison is
// supposed to check.
//
// The sidebar spans the full height — its own top strip holds the traffic lights
// and the brand — so the test is on x, not on y. Reading it off the height
// instead put the brand and the add button in the workspace, because both sit
// above the topbar's 44px line while being inside the sidebar's 240px column.
//
// The status bar is checked first for the mirror reason: it is the one region
// that runs the full width, so its counters sit to the left of the sidebar's
// edge and would otherwise be counted as sidebar rows.
func regionOf(x, y, w, h, width, height float32) string {
	// The sidebar is the split's first pane and the divider between the panes
	// is one DIP, so the content column starts at sidebarWidth+1. (It used to
	// be a hand-made 4px handle, and this read +4; the framework's Split is the
	// edge now.)
	switch {
	case y >= height-statusHeight-1:
		return "statusbar"
	case x < sidebarWidth+1:
		return "sidebar"
	case y+h <= topbarHeight+1:
		return "topbar"
	case y >= topbarHeight-1 && y+h <= topbarHeight+stripHeight+1:
		return "toolbar"
	}
	return "workspace"
}

// splitRegions groups the accessible names by region, dropping the empties and
// the duplicates a repeated row would otherwise add. Sorted, because a set is
// what the comparison is: the board's order is its own business.
func splitRegions(all []u.AccessInfo, width, height float32) map[string][]string {
	out := map[string][]string{}
	for _, ai := range all {
		name := strings.TrimSpace(ai.Name)
		if name == "" || ai.Offscreen {
			continue
		}
		r := regionOf(ai.Bounds.X, ai.Bounds.Y, ai.Bounds.W, ai.Bounds.H, width, height)
		out[r] = append(out[r], name)
	}
	for r, names := range out {
		sort.Strings(names)
		out[r] = dedupe(names)
	}
	return out
}

// TestDumpStructure writes the snapshot. It is a test so `go test` runs it with
// the rest; it asserts nothing, because what it produces is the input to a check
// that lives outside Go.
func TestDumpStructure(t *testing.T) {
	if testing.Short() {
		t.Skip("structure dump is for the parity gate")
	}

	// Panel name is the board id: Objects-A.dc.html → objectsa. The parity gate
	// keys on that and reads its partition from the slice scope, so a near miss
	// cannot pass as coverage.
	screens := []struct {
		name  string
		panel panel
	}{
		{"overviewa", panelOverview},
		{"telegramsa", panelLedger},
		{"objectsa", panelObjects},
		{"workspacea", panelCommands},
		{"filesa", panelFiles},
	}

	out := make([]screenDump, 0, len(screens))
	for _, sc := range screens {
		// The frame the boards draw: a station with three connections and a few
		// frames in its ledger, so the detail card, the point table and the
		// telegram list all have something to show. A screen dumped empty reports
		// every field of its content as missing, which is a fixture artefact and
		// not a design gap.
		a := dumpWindow(t)
		a.panel.Set(sc.panel)
		tt := u.NewTester(a.View, 1440, 900)
		tt.Frame()

		texts := tt.Texts()
		// Sorted and deduplicated: two rows that say the same word are one word
		// to a comparison of sets, and the artboard's own count is a separate
		// check.
		sort.Strings(texts)
		out = append(out, screenDump{
			Panel:   sc.name,
			Screen:  i18n.T(i18n.Default, panelKey(sc.panel)),
			Regions: splitRegions(tt.AccessAll(), dumpWidth, dumpHeight),
			Texts:   dedupe(texts),
		})
	}

	out = append(out, dumpInstanceList(t))
	out = append(out, dumpWizardSheets(t)...)

	// The declared ids, counted from what the command view actually renders: the
	// switch, the connection actions and the breadcrumb only exist on one screen,
	// so counting them on the overview would read zero and say the window has no
	// view switch at all.
	// The window the boards draw, not an empty one: the detail pane and the
	// inspector have nothing to show without ledger rows and a selected point.
	controls := countDeclared(t, dumpWindow(t))

	dump := structureDump{Controls: controls, Screens: out, Slots: dumpSlots(t)}

	dir := filepath.Join(repoRoot(t), structureDumpPath)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	blob, err := json.MarshalIndent(dump, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(dir, append(blob, '\n'), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	t.Logf("wrote %s: %d screen(s), %d control id(s)", dir, len(out), len(controls))
}

// dumpInstanceList covers Instances-A: that board is the sidebar's instance list,
// not a view, so the region the gate compares is the sidebar's own text.
func dumpInstanceList(t *testing.T) screenDump {
	t.Helper()
	a := dumpWindow(t)
	tt := u.NewTester(a.View, dumpWidth, dumpHeight)
	tt.Frame()
	regions := splitRegions(tt.AccessAll(), dumpWidth, dumpHeight)
	side := append([]string(nil), regions["sidebar"]...)
	sort.Strings(side)
	return screenDump{
		Panel:   "instancesa",
		Screen:  "实例",
		Regions: map[string][]string{"workspace": dedupe(side)},
		Texts:   dedupe(side),
	}
}

// dumpWizardSheets covers Wizard1-A / Wizard2-A / Wizard3-A: one sheet over the
// window, three steps. The sheet is an overlay, so the dump keeps only the words
// it adds — the window under it is the frame the boards do not draw.
func dumpWizardSheets(t *testing.T) []screenDump {
	t.Helper()
	a := dumpWindow(t)
	tt := u.NewTester(a.View, dumpWidth, dumpHeight)
	tt.Frame()
	base := map[string]int{}
	for _, s := range tt.Texts() {
		base[strings.TrimSpace(s)]++
	}
	openDraft(t, tt)
	names := []string{"wizard1a", "wizard2a", "wizard3a"}
	out := make([]screenDump, 0, len(names))
	for i, name := range names {
		if i > 0 {
			nextStep(t, tt)
		}
		// Multiset, not set: the window under the sheet already draws 监听端口 /
		// 公共地址 CA / 数据目录 in the instance panel, so word-wise subtraction
		// threw away the sheet's own copies of those labels.
		left := make(map[string]int, len(base))
		for w, n := range base {
			left[w] = n
		}
		extra := map[string]int{}
		var texts []string
		for _, s := range tt.Texts() {
			k := strings.TrimSpace(s)
			if left[k] > 0 {
				left[k]--
				continue
			}
			extra[k]++
			texts = append(texts, s)
		}
		sort.Strings(texts)
		regions := splitRegions(tt.AccessAll(), dumpWidth, dumpHeight)
		for k, v := range regions {
			kept := make([]string, 0, len(v))
			seen := make(map[string]int, len(extra))
			for w, n := range extra {
				seen[w] = n
			}
			for _, s := range v {
				w := strings.TrimSpace(s)
				if seen[w] > 0 {
					seen[w]--
					kept = append(kept, s)
				}
			}
			regions[k] = kept
		}
		out = append(out, screenDump{
			Panel:   name,
			Screen:  "新建实例",
			Regions: regions,
			Texts:   dedupe(texts),
		})
	}
	return out
}

// dumpWidth and dumpHeight are the frame the dump is taken at: the canvas's own
// content size, so a region's bounds are the ones the board draws.
const (
	dumpWidth  float32 = 1440
	dumpHeight float32 = 900
)

// declaredNames maps each id the contract declares a region owns to the words the
// window draws it with. The ids themselves are not on the elements — nothing in
// the app writes `view.switch` onto anything — so the count reads the accessible
// names the controls actually carry.
//
// This table is the join between the contract's vocabulary and the window's. It
// is deliberately explicit and not derived from `observableKeys`: that registry
// covers the ids a *flow step* watches, and none of these 21 are among them, so
// deriving from it counted every declared entry zero and made the gate red for a
// reason that had nothing to do with the window.
var declaredNames = map[string][]string{
	"app.brand":      {"iecscope"},
	"app.breadcrumb": {"RTU-2", "RTU-1"}, // the open instance's own name at the head
	"app.theme":      {"深色", "浅色", "主题"},
	"app.help":       {"帮助"},
	"app.settings":   {"设置"},

	"view.switch":    {"概览"}, // the group: its first segment stands for it
	"view.overviews": {"概览"},
	"view.telegrams": {"报文"},
	"view.objects":   {"对象"},
	"view.commands":  {"命令"},
	"view.files":     {"文件"},

	"action.interrogate": {"总召"},
	"action.clockSync":   {"时钟同步"},
	"action.record":      {"录制"},
	"action.disconnect":  {"断开"},
	// The container the four above move into below 1180 (骨架 §4). It is
	// 更多操作, not 更多: the view menu beside the switch is 更多, and a join
	// that cannot tell the two apart would count the wrong button.
	"toolbar.overflow": {"更多操作"},

	"list.root":       {"实例"},
	"list.new":        {"新建实例"},
	"list.instance":   {"RTU-2", "RTU-1"},
	"list.connection": {"主站 1", "主站 2", "主站 3"},
	// The library's door at the rail's foot (骨架 §2, §5.4). No board annotates
	// it: the boards were drawn before the skeleton's 2026-12-10 note added it.
	"list.assets": {"资产库"},

	"pane.view":     {"概览", "命令", "报文", "对象", "文件"},
	"pane.resident": {"命令结果", "报文"},
	// The detail pane's head. 帧内容 is also the ledger inspector's first
	// section title, so this one is read off the detail frame only, where the
	// inspector is not drawn.
	"pane.detail": {"帧内容"},
	// The objects inspector's selected-point line: 选中 <IOA> · <value>.
	"pane.inspector": {"选中"},
	// The overview card's 修改, the drawer's door (骨架 §2).
	"action.instanceSettings": {"修改"},
}

// countDeclared is the number of reachable controls carrying each id the
// contract declares a region owns, read off the frames that draw each half.
func countDeclared(t *testing.T, a *App) map[string]int {
	t.Helper()
	counts := map[string]int{}

	// The station this fixture owns has no master, and a station offers no
	// disconnect — its strip says 从站实例不发起连接 instead. Counting on that frame
	// would report the toolbar's disconnect missing from a window that draws it
	// the moment a link is up. So the registry is counted on the frames that carry
	// each half: the station for the list and the view switch, a master for the
	// bar's whole action set.
	masters := 3
	a.mastersOverride = &masters
	a.panel.Set(panelCommands)
	cmd := u.NewTester(a.View, dumpWidth, dumpHeight)
	cmd.Frame()
	command := names(cmd.AccessAll())

	a.panel.Set(panelOverview)
	ov := u.NewTester(a.View, dumpWidth, dumpHeight)
	ov.Frame()
	overview := names(ov.AccessAll())

	// Below the 1180 breakpoint the toolbar's four actions are one container
	// (骨架 §4). Counting 更多操作 at 1440 would report a control that is
	// correctly absent there, so the overflow is read off a narrow frame.
	a.panel.Set(panelCommands)
	narrow := u.NewTester(a.View, overflowAt-80, dumpHeight)
	narrow.Frame()
	narrowed := names(narrow.AccessAll())

	// The objects view keeps its inspector beside the table at 1440 (it folds
	// only below asideMinWidth), and the inspector reads the row the fixture
	// selected in dumpWindow.
	a.panel.Set(panelObjects)
	obj := u.NewTester(a.View, dumpWidth, dumpHeight)
	obj.Frame()
	objects := names(obj.AccessAll())

	// The detail pane replaces the workspace, so its own head is drawn only on
	// this frame.
	a.panel.Set(panelDetail)
	det := u.NewTester(a.View, dumpWidth, dumpHeight)
	det.Frame()
	detail := names(det.AccessAll())

	// A master with a live link: this is the frame 断开 appears on (stripConnect
	// offers it only when the session is ready or degraded). Without it the
	// toolbar reads one entry short of what the board draws — and reading it off a
	// session that never dialled would make that red a fixture's fault, not the
	// window's.
	linked := liveLinkNames(t)

	// on says whether any of an id's words is on the frame. A prefix counts: the
	// toolbar's 断开 is the whole label, while a breadcrumb's row says 主站 1 with
	// the number the connection was given.
	on := func(hay map[string]bool, id string) bool {
		for _, w := range declaredNames[id] {
			for name := range hay {
				if name == w || strings.HasPrefix(name, w) {
					return true
				}
			}
		}
		return false
	}
	bump := func(id string, ok bool) {
		if ok {
			counts[id]++
		}
	}

	// count is bump for a group of ids read off one frame: the frame is named
	// beside the group because an id counted where it is not drawn is a red
	// that is the fixture's fault, not the window's.
	count := func(frame map[string]bool, ids ...string) {
		for _, id := range ids {
			bump(id, on(frame, id))
		}
	}

	// topbar and toolbar: the station's frame carries these.
	count(command,
		"app.brand", "app.breadcrumb", "app.theme", "app.help", "app.settings",
		"view.switch", "view.overviews", "view.telegrams", "view.objects",
		"view.commands", "view.files", "action.interrogate", "action.clockSync",
		"action.record", "pane.view", "pane.resident")
	// The overflow is the narrow frame's, and only its.
	count(narrowed, "toolbar.overflow")
	// The overview card's 修改.
	count(overview, "action.instanceSettings")
	// The objects inspector's selected-point line.
	count(objects, "pane.inspector")
	// The detail pane's head.
	count(detail, "pane.detail")

	// 断开 belongs to the frame with a link, not to the station's: stripConnect
	// offers it only when the session is ready or degraded. Counting it on the
	// station read the toolbar one entry short of what the board draws, and a red
	// that is really a fixture choice is how a gate gets ignored.
	bump("action.disconnect", on(linked, "action.disconnect") || on(command, "action.disconnect"))

	// sidebar: the list is the same on both frames, and the station is the one
	// with connection rows. The library's door is a row of the rail on every
	// screen, so it is read where the rest of the rail is.
	for _, id := range []string{"list.root", "list.new", "list.instance", "list.connection", "list.assets"} {
		bump(id, on(overview, id) || on(command, id))
	}

	return counts
}

// liveLinkNames is the accessible names of a window whose master has actually
// connected to an outstation, drawn once the session is ready. The toolbar's 断开
// only exists on this frame; every other action is there regardless of the link.
func liveLinkNames(t *testing.T) map[string]bool {
	t.Helper()
	addr := s2Station(t)
	app := s2App(t, addr)
	app.panel.Set(panelCommands)
	tt := u.NewTester(app.View, dumpWidth, dumpHeight)
	tt.Frame()

	// The dial is the operator's press, not the fixture's: a window that connected
	// itself would be a different window.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionConnect)); err != nil {
		t.Fatalf("click connect: %v", err)
	}
	waitFrame(t, tt, "the master to come up", func() bool {
		st, _ := app.link().State()
		return st == session.Ready
	})
	return names(tt.AccessAll())
}

// names is the accessible names of a whole frame, as a set.
func names(all []u.AccessInfo) map[string]bool {
	out := make(map[string]bool, len(all))
	for _, ai := range all {
		out[strings.TrimSpace(ai.Name)] = true
	}
	return out
}

// panelKey is the view's own name, as the switch labels it.
func panelKey(p panel) i18n.Key {
	for _, tab := range viewTabs {
		if tab.id == p {
			return tab.name
		}
	}
	return i18n.PaneOverview
}

// repoRoot finds the module root from the test's working directory: the dump is
// read by a gate that runs at the top.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("no go.mod above %s", dir)
		}
		dir = parent
	}
}

// dedupe keeps the first of each run of equal strings, in a sorted slice.
func dedupe(in []string) []string {
	out := in[:0]
	for i, s := range in {
		if i == 0 || s != in[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// dumpWindow is the window the boards draw: a station with three connections and
// a ledger with frames in it.
//
// The ledger needs rows because three of the five screens read one: the telegram
// list draws its table, the detail card parses a frame, and the command view's
// resident log shows them. A dump of an empty ledger reported the boards' rows as
// missing from a window that draws them the moment a frame arrives.
func dumpWindow(t *testing.T) *App {
	t.Helper()
	a, _ := s14App(t)
	masters := 3
	a.mastersOverride = &masters
	// Files-A draws a failed transfer and its retry advice, so the dump carries
	// one: without a result the 当前失败 card is absent and the board reads as a
	// field the window lost. No master means the listing records the refusal.
	a.files.SetMaster(nil)
	a.file.ioa = "1"
	a.listFiles()
	// Objects-A draws the inspector for a selected row, so the dump selects one:
	// the production path is a press, and a dump with nothing selected would
	// report the column as a field the board lost.
	if rows := a.pointRows(a.link()); len(rows) > 0 {
		a.pointSel = rows[0].IOA
	}
	for i := range 8 {
		dir := ledger.Rx
		if i%2 == 0 {
			dir = ledger.Tx
		}
		a.Rows.Append(ledger.Row{
			Seq: uint64(i + 1), At: time.Date(2026, 12, 8, 10, 24, 31+i, 0, time.UTC),
			Dir: dir, Path: "1", Type: "M_ME_TF_1", Cause: "总召 · 20",
			CA: "1", IOA: "2001", Length: 27, Summary: "12.48",
			Raw: cscna1(2001),
		})
	}
	return a
}

// roleName is what the board's tag comparisons read. A short switch, because
// AccessRole is a uint8 alias with no String method.
func roleName(r u.AccessRole) string {
	switch r {
	case u.RoleButton:
		return "button"
	case u.RoleLink:
		return "link"
	case u.RoleGroup:
		return "group"
	case u.RoleText:
		return "text"
	case u.RoleList:
		return "list"
	case u.RoleListItem:
		return "listitem"
	case u.RoleTree:
		return "tree"
	case u.RoleTreeItem:
		return "treeitem"
	case u.RoleSeparator:
		return "separator"
	case u.RoleMenu:
		return "menu"
	case u.RoleMenuItem:
		return "menuitem"
	case u.RoleTab:
		return "tab"
	case u.RoleTabList:
		return "tablist"
	case u.RoleImage:
		return "image"
	case u.RoleScroll:
		return "scroll"
	case u.RoleComboBox:
		return "combobox"
	case u.RoleMenuButton:
		return "menubutton"
	}
	return "other"
}

// slotPlan is the board→window join for structure: which contract id each drawn
// region of the sidebar is, and what kind of node it has to be.
//
// The board's data-slot attributes say these; this table is the window's answer.
// It is explicit rather than derived for the same reason declaredNames is: the
// ids on the board are the designer's vocabulary, and nothing in the window
// writes `list.connection` onto anything.
//
// A row that is not in this table is not compared — an unannotated row is not a
// missing one, it is a row the board did not promise anything about.
type slotPlan struct {
	ID string
	// Role is what data-when / the board's tag makes it: "group" for a row,
	// "button" for something pressable.
	Role string
	// Match decides whether an access node is this slot: the row's own label.
	Match func(ai u.AccessInfo) bool
	// Children are the sub-slots nested in this row, matched the same way.
	Children []slotPlan
}

// dumpSlots reads the sidebar's structure off the window. The sidebar is the
// region where it went wrong (2026-12-09: four structural promises, none drawn),
// and it is the region a board annotates first.
func dumpSlots(t *testing.T) []slotDump {
	t.Helper()
	a := dumpWindow(t)
	// More masters than connRowsShown, so the folded line is actually drawn: at
	// exactly three the row does not exist and every slot below it would pass by
	// being absent.
	many := connRowsShown + 3
	a.mastersOverride = &many
	a.panel.Set(panelCommands)
	tt := u.NewTester(a.View, dumpWidth, dumpHeight)
	tt.Frame()

	// AccessAll is the tree (v1.0.0-beta.16 removed the Tester.Access that
	// returned the framework's own platform tree). Its AccessInfo carries
	// ParentID as well as the boxes, so "the actions are inside the row" is
	// still askable — counted below off UnclippedBounds, the laid-out box the
	// platform node read before beta.16.
	listed := tt.AccessAll()

	master := func(n int) string { return i18n.Tf(i18n.Default, i18n.SidebarMasterRow, n) }

	plan := []slotPlan{
		{
			// The canvas draws this line as a <button> (data-slot
			// list.connection.more, data-when masters>3): past the third master the
			// rest of a station's links are only reachable through it.
			ID: "list.connection.more", Role: "button",
			Match: func(ai u.AccessInfo) bool { return strings.HasPrefix(ai.Name, "展开其余") },
		},
		{
			ID: "list.connection", Role: "group",
			Match: func(ai u.AccessInfo) bool { return ai.Name == master(1) },
			Children: []slotPlan{
				{
					ID: "conn.name", Role: "text",
					Match: func(ai u.AccessInfo) bool { return ai.Name == master(1) && ai.Role == u.RoleText },
				},
			},
		},
	}

	out := make([]slotDump, 0, len(plan))
	for _, p := range plan {
		var found *u.AccessInfo
		for i := range listed {
			if p.Match(listed[i]) {
				found = &listed[i]
				break
			}
		}
		d := slotDump{ID: p.ID}
		if found != nil {
			// The role comes off the tree, never from the plan: a plan that filled
			// it in would compare a claim with itself, and a <button> drawn as text
			// would still read "button".
			d.Role = roleName(found.Role)
			d.Shown = found.UnclippedBounds.W > 0
			d.Label = found.Name
			// Actions: pressable descendants of this row, counted from the tree so
			// a hidden action (hover-only) is counted as present, not as missing.
			// Counted here, not in a helper: the node type lives in mygo's
			// internal/platform, which a caller may range over but never name.
			for _, nd := range listed {
				if nd.Role != u.RoleButton && nd.Role != u.RoleLink {
					continue
				}
				b := nd.UnclippedBounds
				fx, fy, fw, fh := found.UnclippedBounds.X, found.UnclippedBounds.Y,
					found.UnclippedBounds.W, found.UnclippedBounds.H
				if b.X >= fx && b.Y >= fy && b.X+b.W <= fx+fw+1 && b.Y+b.H <= fy+fh+40 {
					d.Actions++
				}
			}
		}
		out = append(out, d)
	}
	return out
}
