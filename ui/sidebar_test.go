package ui

// The sidebar as one component: the tree row's parts, the selected state, the
// actions the pointer AND the keyboard bring out, the connection rows and their
// menu, the folded line, the ceiling, and the width that survives a restart.
//
// Every assertion reads the accessibility tree or the window's own state: a
// screenshot would show the same things less precisely.

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// inSidebar reports whether a control carrying the name starts inside the rail.
// The same words are drawn elsewhere (the status bar names the instance too), so
// the region is what tells them apart.
func inSidebar(tt *u.Tester, name string) bool {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Bounds.X < sidebarWidth {
			return true
		}
	}
	return false
}

// accessNamed is the first access node carrying the name, whole.
func accessNamed(tt *u.Tester, name string) (u.AccessInfo, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name {
			return ai, true
		}
	}
	return u.AccessInfo{}, false
}

// textNamed is the drawn text carrying the name: a row's own label is the same
// words on a group, and a test measuring where the name sits wants the text.
func textNamed(tt *u.Tester, name string) (u.Rect, bool) {
	for _, ai := range tt.AccessAll() {
		if ai.Name == name && ai.Role == u.RoleText {
			return ai.Bounds, true
		}
	}
	return u.Rect{}, false
}

// connApp is a station with a link list and no window state behind it: the
// peers are the mock, because the runtime exposes none (connections.go).
func connApp(t *testing.T, rows ...connRow) (*App, *u.Tester) {
	t.Helper()
	a, _ := s14App(t)
	a.connMock = rows
	a.panel.Set(panelOverview)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return a, tt
}

// TestSidebarIsOnEveryScreen: the rail is one component of the window, so every
// main-window screen draws it (every board has the same .sidebar).
func TestSidebarIsOnEveryScreen(t *testing.T) {
	for _, sc := range []struct {
		name   string
		screen screen
	}{
		{"instances", screenInstances},
		{"workspace", screenWorkspace},
		{"dataset", screenDataset},
		{"assets", screenAssets},
	} {
		t.Run(sc.name, func(t *testing.T) {
			a, _ := instancesApp(t)
			a.mu.Lock()
			a.screen.Set(sc.screen)
			a.mu.Unlock()
			tt := u.NewTester(a.View, 1440, 900)
			tt.Frame()
			if !inSidebar(tt, i18n.T(i18n.Default, i18n.InstancesTitle)) {
				t.Fatalf("the %s screen has no sidebar:\n%s", sc.name, strings.Join(tt.Texts(), "\n"))
			}
		})
	}
}

// TestSidebarRowIsATreeRow: the row is the board's .side-item — a twist, the
// role's glyph, the state dot, then the name with the meta line at the far end
// (.lines: name left, meta right).
func TestSidebarRowIsATreeRow(t *testing.T) {
	a, tt := s14RowApp(t)
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	twist, ok := tt.Find("▾")
	if !ok {
		t.Fatalf("no twist on the row:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	name, ok := textNamed(tt, inst.Spec.Name)
	if !ok {
		t.Fatal("no name on the row")
	}
	meta, ok := textNamed(tt, a.treeDetail(i18n.Default, inst))
	if !ok {
		t.Fatalf("no meta line %q:\n%s", a.treeDetail(i18n.Default, inst), strings.Join(tt.Texts(), "\n"))
	}
	if !(twist.X < name.X && name.X < meta.X) {
		t.Fatalf("row order is twist %.0f, name %.0f, meta %.0f", twist.X, name.X, meta.X)
	}
	if meta.X+meta.W > sidebarWidth {
		t.Fatalf("the meta line ends at %.0f, past the rail's %d", meta.X+meta.W, sidebarWidth)
	}
}

// TestSidebarMarksTheOpenInstance: the row of the instance on screen is the
// selected one, and a row that is not open is not.
func TestSidebarMarksTheOpenInstance(t *testing.T) {
	a, tt := s14RowApp(t)
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	row, ok := accessNamed(tt, inst.Spec.Name)
	if !ok || row.Role != u.RoleGroup {
		t.Fatalf("no group row named %q: %+v", inst.Spec.Name, row)
	}
	if !row.Selected {
		t.Error("the open instance's row is not selected")
	}
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.PaneOverview)); !ok {
		t.Fatal("the frame is not on a workspace view")
	}
}

// TestSidebarRowActionsFollowFocus is S14.1's keyboard half: the board reveals
// the row's actions on :hover AND :focus-within, so tabbing to a row has to show
// them as the pointer does.
func TestSidebarRowActionsFollowFocus(t *testing.T) {
	_, tt := s14RowApp(t)

	has := func(name string) bool {
		_, ok := accessNamed(tt, name)
		return ok
	}
	stop, start := i18n.T(i18n.Default, i18n.ActionStop), i18n.T(i18n.Default, i18n.ActionStartInstance)
	if has(stop) || has(start) {
		t.Fatal("the row shows its actions before anything reached it")
	}
	if err := tt.Focus("RTU-2"); err != nil {
		t.Fatalf("focus the row: %v", err)
	}
	if !has(stop) && !has(start) {
		t.Fatalf("the focused row has no actions:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !has(i18n.T(i18n.Default, i18n.ActionDelete)) {
		t.Error("the focused row has no delete")
	}
}

// TestSidebarRowOpensOnEnterAndSpace: a focusable row that answered no key
// would be a tab stop that does nothing.
func TestSidebarRowOpensOnEnterAndSpace(t *testing.T) {
	for _, key := range []u.Key{u.KeyEnter, u.KeySpace} {
		a, tt := s14RowApp(t)
		id := a.openID.Peek()
		a.openID.Set("")
		tt.Frame()

		if err := tt.Focus("RTU-2"); err != nil {
			t.Fatalf("focus: %v", err)
		}
		tt.Key(0, key)
		tt.Frame()
		if got := a.openID.Peek(); got != id {
			t.Fatalf("key %v opened %q, want %q", key, got, id)
		}
	}
}

// TestRowActionDoesNotOpenTheInstance: the actions sit inside the row, and the
// row opens on a press. Pressing 停止 must stop, not also open the workspace of
// the instance it is about to stop.
func TestRowActionDoesNotOpenTheInstance(t *testing.T) {
	a, tt := s14RowApp(t)
	a.openID.Set("")
	tt.Frame()

	hoverable(t, tt, "RTU-2")
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionStop)); err != nil {
		t.Fatalf("click 停止: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	if got := a.openID.Peek(); got != "" {
		t.Fatalf("the row's action opened %q", got)
	}
}

// TestConnRowSwitchesTheConnection: pressing a master row makes it the current
// one, and the breadcrumb names it.
func TestConnRowSwitchesTheConnection(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"}, connRow{Name: "主站 2"})

	if err := tt.Click("主站 2"); err != nil {
		t.Fatalf("click 主站 2: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	if got := a.connSelected(a.openID.Peek()); got != 1 {
		t.Fatalf("the chosen connection is %d, want 1", got)
	}
	// The breadcrumb's tail, not the row: it is above the content area and
	// right of the rail.
	found := false
	for _, ai := range tt.AccessAll() {
		if ai.Name == "主站 2" && ai.Bounds.X > sidebarWidth && ai.Bounds.Y < topbarHeight {
			found = true
		}
	}
	if !found {
		t.Fatalf("the breadcrumb does not name the chosen connection:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestConnRowActionsFollowFocus: the connection row reveals 断开 on focus as on
// hover (S14.3), and pressing it says the link is the station's.
func TestConnRowActionsFollowFocus(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"})

	drop := i18n.T(i18n.Default, i18n.ActionDisconnect)
	if _, ok := accessNamed(tt, drop); ok {
		t.Fatal("the connection row shows its actions before anything reached it")
	}
	if err := tt.Focus("主站 1"); err != nil {
		t.Fatalf("focus: %v", err)
	}
	if _, ok := accessNamed(tt, drop); !ok {
		t.Fatalf("the focused connection row has no actions:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if err := tt.Click(drop); err != nil {
		t.Fatalf("click 断开: %v", err)
	}
	if want := i18n.T(i18n.Default, i18n.NoticeStationNoLink); a.notice != want {
		t.Fatalf("notice = %q, want %q", a.notice, want)
	}
}

// TestConnMenuHasTheFourActions: the board's connection menu is the full set,
// and 复制端点 really copies the address it shows.
func TestConnMenuHasTheFourActions(t *testing.T) {
	_, tt := connApp(t, connRow{Name: "主站 1", Endpoint: "192.168.5.20:51234", Path: "A"})

	if err := tt.RightClick("主站 1"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	for _, k := range []i18n.Key{
		i18n.SidebarConnSwitch, i18n.SidebarConnDisconnect,
		i18n.SidebarConnOnly, i18n.ActionCopyEndpoint,
	} {
		if !tt.HasText(i18n.T(i18n.Default, k)) {
			t.Errorf("the connection menu has no %q", i18n.T(i18n.Default, k))
		}
	}

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCopyEndpoint)); err != nil {
		t.Fatalf("copy endpoint: %v", err)
	}
	if got := tt.Clipboard(); got != "192.168.5.20:51234" {
		t.Fatalf("clipboard = %q", got)
	}
}

// TestConnOnlyFramesFiltersTheLedger: 只看该连接的报文 narrows the ledger to the
// link's rows when the link has an id, and the advanced dialog shows the field
// so the filter can be seen and cleared.
func TestConnOnlyFramesFiltersTheLedger(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1", Path: "A"})
	a.Rows.Append(ledger.Row{Seq: 1, Dir: ledger.Rx, Path: "A", Length: 14})
	a.Rows.Append(ledger.Row{Seq: 2, Dir: ledger.Rx, Path: "B", Length: 14})

	if err := tt.RightClick("主站 1"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.SidebarConnOnly)); err != nil {
		t.Fatalf("only this connection: %v", err)
	}
	tt.Frame()
	if got := a.Rows.Visible(); got != 1 {
		t.Fatalf("visible = %d after filtering by link A, want 1", got)
	}
	if a.filter.Path != "A" {
		t.Fatalf("filter path = %q, want A", a.filter.Path)
	}
	if got := a.panel.Peek(); got != panelLedger {
		t.Fatalf("the menu left the pane on %v, want the ledger it filtered", got)
	}
}

// TestConnOnlyFramesWithoutALinkId: a real connection has no path, and the
// window says so rather than filtering the ledger to nothing.
func TestConnOnlyFramesWithoutALinkId(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"})
	a.Rows.Append(ledger.Row{Seq: 1, Dir: ledger.Rx, Length: 14})

	if err := tt.RightClick("主站 1"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.SidebarConnOnly)); err != nil {
		t.Fatalf("only this connection: %v", err)
	}
	tt.Frame()
	if got := a.Rows.Visible(); got != 1 {
		t.Fatalf("visible = %d, want the ledger untouched at 1", got)
	}
	if want := i18n.T(i18n.Default, i18n.SidebarConnNoPath); a.notice != want {
		t.Fatalf("notice = %q, want %q", a.notice, want)
	}
}

// TestCopyEndpointWithoutOne: nothing known, nothing copied, and a line saying
// why instead of an empty clipboard.
func TestCopyEndpointWithoutOne(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"})

	if err := tt.RightClick("主站 1"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCopyEndpoint)); err != nil {
		t.Fatalf("copy endpoint: %v", err)
	}
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("clipboard = %q, want nothing copied", got)
	}
	if want := i18n.T(i18n.Default, i18n.SidebarConnNoEndpoint); a.notice != want {
		t.Fatalf("notice = %q, want %q", a.notice, want)
	}
}

// TestInstanceMenuDuplicates: 复制为新实例 makes a second row with a name of its
// own, and the list follows it.
func TestInstanceMenuDuplicates(t *testing.T) {
	a, tt := s14RowApp(t)
	before := len(a.instances.List())

	if err := tt.RightClick("RTU-2"); err != nil {
		t.Fatalf("right click: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDuplicateInst)); err != nil {
		t.Fatalf("duplicate: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	list := a.instances.List()
	if len(list) != before+1 {
		t.Fatalf("the list holds %d after a duplicate, want %d", len(list), before+1)
	}
	names := map[string]bool{}
	for _, inst := range list {
		names[inst.Spec.Name] = true
	}
	if len(names) != len(list) {
		t.Fatalf("the copy reused a name: %v", names)
	}
	// The new row is drawn: the rail follows the same list cell.
	if !inSidebar(tt, list[len(list)-1].Spec.Name) {
		t.Fatalf("the copy is not in the sidebar:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestFoldOpensTheRestOfTheConnections: past three links the rest fold into one
// line, and pressing it is the only way to reach them.
func TestFoldOpensTheRestOfTheConnections(t *testing.T) {
	rows := make([]connRow, 5)
	for i := range rows {
		rows[i] = connRow{Name: fmt.Sprintf("主站 %d", i+1)}
	}
	_, tt := connApp(t, rows...)

	fold := i18n.Tf(i18n.Default, i18n.SidebarMasterMore, 5-connRowsShown)
	if !tt.HasText(fold) {
		t.Fatalf("no folded line %q:\n%s", fold, strings.Join(tt.Texts(), "\n"))
	}
	if tt.HasText("主站 5") {
		t.Fatal("the fifth link is drawn before the fold was pressed")
	}
	if err := tt.Click(fold); err != nil {
		t.Fatalf("click the fold: %v", err)
	}
	tt.Frame()
	if !tt.HasText("主站 5") {
		t.Fatalf("the fold did not open the rest:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.SidebarMasterLess)) {
		t.Error("the opened list offers no way back to the folded one")
	}
}

// TestSidebarCeilingIsInline: at the ceiling the plus is disabled and the rail
// says so in words, not only in a tooltip (the state matrix draws it inline).
func TestSidebarCeilingIsInline(t *testing.T) {
	m := instance.NewManager(t.TempDir(), 1)
	t.Cleanup(func() { _ = m.Close() })
	if _, err := m.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Port: freePort(t), CA: 1,
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	a := New(ledger.New(64), session.New(ledger.New(64)), nil, m)
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	note := i18n.Tf(i18n.Default, i18n.SidebarAtCeiling, 1)
	if !inSidebar(tt, note) {
		t.Fatalf("the ceiling note %q is not in the rail:\n%s", note, strings.Join(tt.Texts(), "\n"))
	}
}

// TestSidebarWidthSurvivesARestart is F9.3: the width is written to the layout
// file once it settles, and the next window opens at it.
func TestSidebarWidthSurvivesARestart(t *testing.T) {
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatalf("open the config store: %v", err)
	}
	m := instance.NewManager(root, instance.DefaultCeiling)
	t.Cleanup(func() { _ = m.Close() })

	a := New(ledger.New(64), session.New(ledger.New(64)), sets, m)
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	tt.Drag(sidebarEdge(a), u.Point{X: a.sidebarActualWidth() + 70, Y: 300})
	tt.Frame()
	want := a.sidebarActualWidth()
	if want == sidebarWidth {
		t.Fatal("the drag did not move the edge, so there is nothing to remember")
	}

	// The write is delayed: a drag moves the width every frame.
	tt.Advance(layoutSaveDelay)
	if got := config.LoadLayout(root).SidebarWidth; got != want {
		t.Fatalf("layout file holds %v, want %v", got, want)
	}

	next := New(ledger.New(64), session.New(ledger.New(64)), sets, m)
	// Seed is System now; pin concrete default for host independence.
	next.lang.Set(i18n.Default)
	if got := next.sidebarActualWidth(); got != want {
		t.Fatalf("the next window opens at %v, want %v", got, want)
	}
}

// TestReduceMotionStopsTheDrawnPulse is S14.9 through the real preference, not
// the field: the desktop's setting is what the drawn row reads.
func TestReduceMotionStopsTheDrawnPulse(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"})
	tt.SetReduceMotion(true)
	tt.Frame()
	a.Rows.Append(ledger.Row{Seq: 1, Dir: ledger.Rx, Length: 14})
	tt.Frame()

	if a.liveAt(a.openID.Peek(), time.Now()) {
		t.Fatal("the desktop asked for less motion and the pulse still runs")
	}
}

// TestConnMoreOpensTheMenu: the row's 更多 button is the pointer's way to the
// same menu the right click opens.
func TestConnMoreOpensTheMenu(t *testing.T) {
	a, tt := connApp(t, connRow{Name: "主站 1"})

	rowBox, ok := accessNamed(tt, "主站 1")
	if !ok {
		t.Fatal("no connection row")
	}
	// Hover first: the actions are revealed by the pointer, as the board's
	// .side-item:hover rule says.
	tt.MoveTo(rowBox.Bounds.Center())

	more := i18n.T(i18n.Default, i18n.ActionMore)
	at, found := u.Point{}, false
	for _, ai := range tt.AccessAll() {
		// The toolbar has a 更多 too: the one in this row is inside its box.
		if ai.Name == more && ai.Role == u.RoleButton && contains(rowBox.Bounds, ai.Bounds) {
			at, found = ai.Bounds.Center(), true
		}
	}
	if !found {
		t.Fatalf("the connection row has no 更多 action:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	tt.ClickAt(at)
	tt.Frame()

	if !a.sidebarMenu(connMenuKey(a.openID.Peek(), "主站 1")).Peek() {
		t.Fatal("the 更多 press did not open the menu")
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.SidebarConnSwitch)) {
		t.Fatalf("the menu is not drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
