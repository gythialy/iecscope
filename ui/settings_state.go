package ui

// The settings window's state (F9.6, F1.4).
//
// globalSettings is what the app-wide settings are: the values, in the shape the
// panes edit. globalDraft is the window while it is open — a copy taken when it
// opens, written back only on 保存, so 取消 throws away everything that was
// typed. That separation is F1.4's "applied on commit": a setting that took
// effect as it was typed would have no cancel.

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
)

// globalSettings is the committed app-wide configuration.
type globalSettings struct {
	// Network (F9.6).
	MasterCeiling int
	Reconnect     bool
	// Backoff has no upper bound of its own (the floor is 1s): a saved value
	// above the stepped control's 3600s hi is kept until the first step, which
	// fits it down onto 3600 (D4, accepted — the fit is the visible convergence).
	Backoff    time.Duration
	ReplayInit bool

	// Data and time tags (F10).
	TimeZone   string
	Precision  int
	DataRoot   string
	LedgerCap  int
	RecordAuto bool
	FileCap    int
	CSVBOM     bool

	// Appearance (F11).
	Theme    string
	Language i18n.Lang

	// Agent access (F11.13).
	AgentOn    bool
	AgentAddr  string
	AgentToken string
	AgentAllow bool
}

// defaultGlobalSettings is the configuration a fresh install starts from: a
// station accepts a ceiling of masters, the data root is where the app is
// already writing, and the window opens on the system's language. The values
// are the ones the rows describe (1–64 for the ceiling, 1–300 s for the
// backoff), so a window that is opened and saved without an edit is valid.
func defaultGlobalSettings(root string) globalSettings {
	return globalSettings{
		MasterCeiling: 16,
		Reconnect:     true,
		ReplayInit:    true,
		Backoff:       30 * time.Second,
		LedgerCap:     ledger.DefaultCapacity,
		DataRoot:      root,
		FileCap:       10,
		Language:      i18n.System,
	}
}

// appLogDir is where the app log lives: under the configuration root beside the
// instances, so one directory holds everything a run wrote. A window with no
// root gets no directory, and its log stays in memory.
func appLogDir(root string) string {
	if root == "" {
		return ""
	}
	return filepath.Join(root, "logs")
}

// globalDraft is the window's working copy. Open state has exactly one
// source: the "settings" dialog cell (see settingsOpenCell). There is no
// parallel bool field — the field+cell pair drifted whenever a test or a
// dismiss path wrote one and not the other (I1).
type globalDraft struct {
	page settingsPage
	// pageCell is the page as a signal: Show conditions read it, so the
	// rail's choice remakes the content without rebuilding the window.
	pageCell *u.Signal[settingsPage]
	// draft is what the panes edit; committed is what 保存 last wrote, kept so
	// 取消 can restore without re-reading the file.
	draft     globalSettings
	committed globalSettings
	// backoffText is the backoff in whole seconds, as text. A duration is
	// not an int, so it has its own string rather than going through
	// intCell; the stepped control (E2) writes it through the float
	// bridge in cells.go, which keeps it a whole-seconds string so the
	// save path reads a time.Duration exactly as before.
	backoffText string
	// err is the first refusal the form's validation reported, in the window's
	// language.
	err string
}

// settingsRoot is the one directory every settings write goes to: the
// instance manager's root, which is config.AppDir() in production (main
// passes filepath.Dir(DefaultDir()) == AppDir()). It was historically read
// from Sets.Root() in agent.go and instances.Root() here — two spellings of
// the same tree that diverged in tests where the store and the manager were
// given different temp dirs, so appearance writes landed in a tree the
// agent never read. All three writers (toggleTheme, saveSettingsWindow,
// saveAgent) now go through settingsRoot + config.UpdateSettings.
//
// DataRoot semantics: changing DataRoot via SetRoot moves the instance list
// (instances.json) to the new root; settings.json, the token and sets stay
// in the app root. Appearance writes therefore keep landing in the app root
// file — never in a fresh empty new root. settingsRoot deliberately reads
// the app root, not a.freeRoot(): if a future build moves settings.json
// under DataRoot, this is the one place to change.
func (a *App) settingsRoot() string {
	if a.Sets != nil && a.Sets.Root() != "" {
		return a.Sets.Root()
	}
	return instancesRootOf(a)
}

// settingsOpenCell is the single setter/source for the settings window's
// open state. Writers go through setSettingsOpen; readers that need the
// current value without subscribing use Peek here, and reactive readers
// (Show/Dynamic) read the cell directly.
func (a *App) settingsOpenCell() *u.Signal[bool] { return a.dialogCell("settings") }

func (a *App) setSettingsOpen(open bool) { a.settingsOpenCell().Set(open) }

func (a *App) settingsOpen() bool { return a.settingsOpenCell().Peek() }

// settingsPageNow is the current settings page, always read through the
// cell. Get, not Peek: Show conditions subscribe, so a page change re-runs
// them; a Peek here froze the first page forever (B2's first hypothesis),
// and a nil cell read as the plain field subscribed to nothing at all —
// the cell was created lazily by the first setSettingsPage, AFTER the
// first build had already read the page as a constant, so the Show
// conditions and the body key never depended on it and the content only
// followed a Hide→Show remount. The cell is therefore made eagerly in
// New, before any frame can read it.
func (a *App) settingsPageNow() settingsPage {
	if a.settings.pageCell != nil {
		return a.settings.pageCell.Get()
	}
	return a.settings.page
}

// settingsPagePeek reads the page without subscribing: a title helper runs
// inside handlers and must not become a dependency of whatever drew it.
func (a *App) settingsPagePeek() settingsPage {
	if a.settings.pageCell != nil {
		return a.settings.pageCell.Peek()
	}
	return a.settings.page
}

func (a *App) setSettingsPage(pg settingsPage) {
	a.settings.page = pg
	if a.settings.pageCell == nil {
		a.settings.pageCell = u.NewSignal(pg)
	} else {
		a.settings.pageCell.Set(pg)
	}
}

// openSettingsWindow takes a copy and shows the default page. Callers that
// land on a specific page (the screenshots tool) set it before opening, so
// the OS title names the page this open actually lands on.
func (a *App) openSettingsWindow() {
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	a.settings.err = ""
	a.syncAppearanceSegCells()
	a.syncSettingsTextCells()
	a.syncSettingsIntCells()
	a.syncSettingsNumCells()
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.setSettingsOpen(true)
		a.showSettingsWin()
		return
	}
	a.setSettingsOpen(true)
	a.bump()
}

// syncSettingsTextCells writes the fresh draft's text fields into their
// surviving cells. The cells outlive the draft (they are keyed by name on
// the App), so a field replaced by open/cancel keeps showing the typed
// value until the cell is resynced — the text twin of syncAppearanceSegCells.
func (a *App) syncSettingsTextCells() {
	a.setTextCell("set.backoff", a.settings.backoffText)
	a.setTextCell("set.dataRoot", a.settings.draft.DataRoot)
}

// setTextCell aligns a registered text cell with a value: a direct Set fires
// no hook and never previews or persists, so aligning is safe in handlers.
func (a *App) setTextCell(name, v string) {
	if c, ok := a.textCells[name]; ok {
		c.Set(v)
	}
}

// setIntCell aligns a registered int-as-text cell with a value.
func (a *App) setIntCell(name string, v int) {
	if c, ok := a.intCells[name]; ok {
		c.Set(fmtInt(v))
	}
}

// syncSettingsIntCells aligns the settings int fields' cells with the draft.
func (a *App) syncSettingsIntCells() {
	a.setIntCell("set.ceiling", a.settings.draft.MasterCeiling)
	a.setIntCell("set.ledgerCap", a.settings.draft.LedgerCap)
	a.setIntCell("set.fileCap", a.settings.draft.FileCap)
}

// syncSettingsNumCells aligns the stepped fields' float cells with the
// draft (E): the ceiling from MasterCeiling, the backoff from its seconds
// string — the same sync points as the text/int twins (open and cancel).
// The backoff's seconds text is kept in step by flushCells from the cell,
// so a save reads a whole-seconds string exactly as before.
func (a *App) syncSettingsNumCells() {
	a.setNumCell("set.ceiling", float64(a.settings.draft.MasterCeiling))
	a.setNumCell("set.backoff", backoffSeconds(a.settings.backoffText))
}

// backoffSeconds parses the backoff's seconds string; an unparseable
// string reads as the 1s floor so the control never shows nonsense.
func backoffSeconds(s string) float64 {
	if n, err := parseTrunc(s); err == nil {
		return float64(n)
	}
	return 1
}

// closeSettingsWindow is 取消: drop the draft and close, through the one
// cancel path every dismissal (button, Esc, backdrop) shares.
func (a *App) closeSettingsWindow() {
	a.cancelSettingsWindow()
	a.closeSettingsWin()
	a.bump()
}

// closeSettingsWin hides the child window; the cell already says closed.
func (a *App) closeSettingsWin() {
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.Hide()
	}
}

// settingsTitle is the child window's OS title: 设置 · <page>, the board's
// wintitle. It names the page at open; a later page switch retitles a live
// window through syncSettingsWinTitle.
func (a *App) settingsTitle() string {
	l := a.language()
	for _, e := range settingsPages {
		if e.page == a.settingsPagePeek() {
			return i18n.T(l, i18n.PageSettings) + " · " + i18n.T(l, e.key)
		}
	}
	return i18n.T(l, i18n.PageSettings)
}

// SettingsTitle is the child window's OS title, exported for the shell.
func (a *App) SettingsTitle() string { return a.settingsTitle() }

// syncSettingsWinTitle retitles a live child window after a page switch.
// Two writes, on purpose: the immediate one covers the visible window, and
// the deferred one covers the case the immediate write cannot reach — a
// sheet-era suspicion that a title set while the window is hidden (or in
// the same pass that hides it) is dropped, leaving the first page's title
// frozen on screen. In beta.9 SetTitle is a plain native call marshalled
// to the main thread (w.do → applyTitle), which lands while hidden too;
// both writes are therefore kept — immediate for the live case, deferred
// (next frame, via OnFrame) as the belt for any platform timing quirk.
// The deferred write re-reads the CURRENT page when it runs, so a rapid
// network→appearance→data sequence still lands on the last page's title.
// It runs at most once per request (loop returns false after firing).
func (a *App) syncSettingsWinTitle() {
	if a.settingsWin == nil || a.settingsWin.IsDestroyed() {
		return
	}
	a.settingsWin.SetTitle(a.settingsTitle())
	w := a.settingsWin
	u.OnFrame(func(u.Frame) bool {
		if w != nil && !w.IsDestroyed() {
			w.SetTitle(a.settingsTitle())
		}
		return false
	})
}

// AttachSettingsWindow adopts the real child window the shell opened. Its
// system close (red button / Cmd+W) must not destroy it: beta.9 lets an
// unprevented close reach Closed, which nils the native window, and Show
// on a destroyed window returns without showing — so the close is
// prevented and the window hides instead, keeping the entity reusable.
//
// The reuse guard is one form everywhere (default-page probe + Tester:
// `!= nil && !IsDestroyed()`, settings_state.go ×4, settings_window.go ×1):
// a live entity is reused as-is; a destroyed one falls through to the
// Tester/Dialog mount, whose open path only sets the cell — a destroyed
// window is never Shown. There is no OnClosed handler: the close is
// always prevented here, so Closed never fires for this window in
// practice; if the OS ends the session the window dies with the app and
// the guard reads destroyed, which the same fallback covers.
func (a *App) AttachSettingsWindow(w *mygo.Window) {
	a.settingsWin = w
	if w == nil {
		return
	}
	// The child takes the main window's theme source on its first frame
	// (SettingsView): beta.9 has no WindowOptions theme field, the view
	// runs once NewWindow returned (window.go #1053), and Current() here
	// would name no window at all — the shell's attach pass is not a frame.
	// A theme commit reaches the child through its own context queue
	// (settingsCtx.Post in applySettingsThemeOnCommit): the watch's
	// compute subscribes to the Dark signal, so a toggle or a settings
	// save re-derives the child's theme from the committed mode — the
	// same source applyWindowTheme reads.
	w.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		a.cancelSettingsWindow()
		a.closeSettingsWin()
		a.bump()
	})
	// Watching the cell from shell setup (outside a view) would need a
	// window context; the gear handler shows the window instead (see
	// openSettingsWindow's Show), and this Watch only mirrors Esc in the
	// Tester branch, where no window exists.
}

// showSettingsWin shows the child window if the shell attached one.
func (a *App) showSettingsWin() {
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.SetTitle(a.settingsTitle())
		a.settingsWin.Show()
	}
}

// cancelSettingsWindow discards the draft without touching the drawn window:
// the draft never previewed, so committed appearance needs no restore.
// Idempotent: restoring an already-restored draft is a no-op in effect, and
// the cell is already false on the Esc/backdrop path (DialogBase wrote it
// first), so this must NOT gate on settingsOpen() — the Watch that calls it
// runs precisely when the cell just went false.
func (a *App) cancelSettingsWindow() {
	a.setSettingsOpen(false)
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	a.settings.err = ""
	a.syncAppearanceSegCells()
	a.syncSettingsTextCells()
	a.syncSettingsIntCells()
	a.syncSettingsNumCells()
}

// applySettingsTheme states the committed theme source on the settings
// child's own framework context — the child-window twin of applyWindowTheme:
// an explicit choice is one SetTheme, System registers both themes so the
// child follows the OS exactly as the main window does (F9.6, one theme
// source). It needs the child's context current (Current() is the window
// being drawn or handled), so callers are the child's own frame and the
// queue applySettingsThemeOnCommit posts into — never a bare call from the
// main window's frame, where Current() would name the main window instead.
func (a *App) applySettingsTheme() {
	if a.settingsWin == nil || a.Dark == nil {
		return
	}
	c := u.Current()
	if c == nil {
		return
	}
	if a.themeMode() == "system" {
		c.SetThemes(theme(false), theme(true))
	} else {
		c.SetTheme(theme(a.Dark.Peek()))
	}
}

// applySettingsThemeOnCommit is the one sync both commit paths reach: a
// topbar toggle and a settings save both land here, and the child's theme
// is re-derived on the child's own queue, under its own context — the
// same function SettingsView runs per frame, so the two windows can never
// hold two different rules for what the committed mode means.
// settingsCtx is the child's context, captured on its first frame; before
// that the child has no frame to theme, and SettingsView states it then.
func (a *App) applySettingsThemeOnCommit() {
	if a.settingsCtx != nil {
		a.settingsCtx.Post(a.applySettingsTheme)
	}
}

// syncSettingsThemeDraft aligns an open settings draft with a theme just
// committed elsewhere (the topbar toggle): the draft's Theme and the seg
// cell take the committed value, so the window's own Save cannot write the
// value it opened with back over the toggle. A closed window needs nothing
// — open and cancel both re-copy the committed settings and resync.
func (a *App) syncSettingsThemeDraft() {
	if !a.settingsOpen() {
		return
	}
	// The seg cell is aligned inside the deferred copy, not by a direct Set
	// here: a toggle runs inside a main-window effect, where writing a
	// signal the settings body reads would warn (and the child's own
	// rebuild would lose it). The draft field moves now — it is what Save
	// commits — and the queue carries the cell on the settings frame.
	a.settings.draft.Theme = a.global.Theme
	a.deferred(func() {
		a.syncAppearanceSegCells()
	})
}

// toggleTheme is the topbar theme button (N3): flip light/dark, commit, and
// persist through the same settings file the settings window writes. Under
// System the first press pins the opposite of the effective appearance.
func (a *App) toggleTheme() {
	next := "dark"
	if a.Dark != nil && a.Dark.Peek() {
		next = "light"
	}
	a.global.Theme = next
	if a.Dark != nil {
		a.Dark.Set(next == "dark")
	}
	// An open settings window must not keep the theme it opened with: its
	// Save would otherwise commit the stale draft over this toggle (D),
	// and its framework theme follows the commit on its own queue.
	a.syncSettingsThemeDraft()
	a.applySettingsThemeOnCommit()
	// Single locked write path (M2): only Theme changes; Language and the MCP
	// group already on disk survive untouched. A failure surfaces in the
	// status notice instead of being swallowed — the in-memory flip stands
	// for this run, but the operator is told it will not restart.
	if root := a.settingsRoot(); root != "" {
		if _, err := config.UpdateSettings(root, func(s *config.Settings) { s.Theme = next }); err != nil {
			a.notice = err.Error()
		}
	}
	// The framework theme follows on the next frame (applyWindowTheme keys on
	// themeMode); calling it here would need a window context a headless
	// toggle does not have.
	a.bump()
}

// syncAppearanceSegCells writes the fresh draft's appearance indices into
// the surviving seg cells (open/cancel reset the draft; the cells do not
// reset themselves, and a stale cell value fires no Watch — the press
// that should change it then looks like no change at all).
func (a *App) syncAppearanceSegCells() {
	a.setSegCell("settings.language", langIndex(a.settings.draft.Language))
	a.setSegCell("settings.theme", themeIndex(a.settings.draft.Theme))
}

func langIndex(l i18n.Lang) int {
	switch l {
	case i18n.ZH:
		return 0
	case i18n.EN:
		return 1
	default:
		return 2
	}
}

func themeIndex(t string) int {
	switch t {
	case "light":
		return 0
	case "dark":
		return 1
	default:
		return 2
	}
}

// setSegCell aligns a registered seg cell with the draft: a direct Set fires
// no hook (presses arrive only through the control's OnChange), so aligning
// can never preview or persist.
func (a *App) setSegCell(name string, v int) {
	if c, ok := a.segCells[name]; ok {
		c.Set(v)
		return
	}
}

// saveSettingsWindow commits the draft after validating it.
//
// The validation is here rather than per field because the ceilings are one
// rule: a station's master ceiling, its backoff and its ledger capacity are read
// together when the instance starts, and a set that is only valid one field at a
// time can still be invalid as a whole.
func (a *App) saveSettingsWindow() {
	d := a.settings.draft
	// The backoff's seconds text is the field the control edits; the
	// draft's Duration follows it here, at the one commit point, so a
	// stepped value (E2) — or any other writer of the text — is what
	// gets validated and committed. (Before E2 this conversion lived
	// nowhere: the draft kept the value openSettingsWindow copied in,
	// and saving after typing a new backoff committed the old one.)
	if secs, err := parseTrunc(a.settings.backoffText); err == nil {
		d.Backoff = time.Duration(secs) * time.Second
	}
	l := a.language()

	// A refusal says why in the footer beside the buttons, so it redraws the
	// window that drew those buttons: the same bump the failed write below
	// takes. A refusal that only set the field would leave a window that
	// answered the press with nothing.
	refuse := func(err i18n.Key) {
		a.settings.err = i18n.T(l, err)
		a.bump()
	}
	switch {
	case d.MasterCeiling < 1 || d.MasterCeiling > 64:
		refuse(i18n.ErrMasterCeiling)
		return
	case d.Backoff < time.Second:
		refuse(i18n.ErrBackoff)
		return
	case d.LedgerCap < 1000:
		refuse(i18n.ErrLedgerCap)
		return
	case d.FileCap < 1:
		refuse(i18n.ErrFileCap)
		return
	case strings.TrimSpace(d.DataRoot) == "":
		refuse(i18n.ErrDataRoot)
		return
	}

	// The data root is the one setting that reaches the disk: a new root is
	// taken only when it is usable, and an unwritable one keeps the old value and
	// says why (F9.6).
	if a.instances != nil && d.DataRoot != a.instances.Root() {
		if err := a.instances.SetRoot(d.DataRoot); err != nil {
			a.settings.err = err.Error()
			return
		}
	}

	// Appearance persists through the single locked entry (M2): only
	// Language/Theme change, so an agent save racing the window cannot lose
	// either group. A failure refuses the commit — the window stays open
	// with the reason in settings.err instead of closing over a lost write.
	if root := a.settingsRoot(); root != "" {
		if _, err := config.UpdateSettings(root, func(s *config.Settings) {
			s.Language = string(d.Language)
			s.Theme = d.Theme
		}); err != nil {
			a.settings.err = err.Error()
			a.bump()
			return
		}
	}
	a.global = d
	a.applyReconnectPolicy()
	a.settings.committed = d
	a.settings.err = ""
	a.setSettingsOpen(false)
	a.closeSettingsWin()
	a.bump()
	// System (empty) resolves through the framework Locale at read time
	// (language() in view.go); saving the default keeps the language already
	// showing rather than flipping the window under the operator.
	if d.Language == i18n.System {
		a.setLanguage(a.language())
	} else {
		a.setLanguage(d.Language)
	}
	a.applyThemeMode()
	// The save is a theme commit too (same path as the topbar toggle):
	// the child's framework theme re-derives from the committed mode.
	a.applySettingsThemeOnCommit()
}

// instancesRootOf is the instance manager's root. Production: AppDir().
// Kept only as the fallback inside settingsRoot and for callers that
// genuinely need the instance tree (logs live beside it via appLogDir).
func instancesRootOf(a *App) string {
	if a.instances == nil {
		return ""
	}
	return a.instances.Root()
}

// applyReconnectPolicy pushes the committed switch and backoff onto every
// live session, so a save takes effect without a reconnect.
func (a *App) applyReconnectPolicy() {
	if a.Sess != nil {
		a.Sess.SetReconnect(a.global.Reconnect, a.global.Backoff, a.global.ReplayInit)
	}
	for _, s := range a.lives {
		s.SetReconnect(a.global.Reconnect, a.global.Backoff, a.global.ReplayInit)
	}
}
