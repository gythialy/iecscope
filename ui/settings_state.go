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
	Backoff       time.Duration
	ReplayInit    bool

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
	// backoffText is the backoff as typed. A duration is not an int, so it has
	// its own cell rather than going through intCell.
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

// settingsPageNow is the current settings page, cell first.
func (a *App) settingsPageNow() settingsPage {
	if a.settings.pageCell != nil {
		// Get, not Peek: Show conditions subscribe, so a page change
		// re-runs them; Peek would freeze the first page forever.
		return a.settings.pageCell.Get()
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

// openSettingsWindow takes a copy and shows the first page.
func (a *App) openSettingsWindow() {
	a.setSettingsOpen(true)
	a.bump()
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	a.settings.err = ""
	a.syncAppearanceSegCells()
	a.setSettingsPage(pageNetwork)
	a.bump()
}

// closeSettingsWindow is 取消: drop the draft and close, through the one
// cancel path every dismissal (button, Esc, backdrop) shares.
func (a *App) closeSettingsWindow() {
	a.cancelSettingsWindow()
	a.setSettingsOpen(false)
	a.bump()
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
	l := a.language()

	switch {
	case d.MasterCeiling < 1 || d.MasterCeiling > 64:
		a.settings.err = i18n.T(l, i18n.ErrMasterCeiling)
		return
	case d.Backoff < time.Second:
		a.settings.err = i18n.T(l, i18n.ErrBackoff)
		return
	case d.LedgerCap < 1000:
		a.settings.err = i18n.T(l, i18n.ErrLedgerCap)
		return
	case d.FileCap < 1:
		a.settings.err = i18n.T(l, i18n.ErrFileCap)
		return
	case strings.TrimSpace(d.DataRoot) == "":
		a.settings.err = i18n.T(l, i18n.ErrDataRoot)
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
