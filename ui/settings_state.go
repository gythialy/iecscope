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

// globalDraft is the window's working copy.
type globalDraft struct {
	open bool
	page settingsPage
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

// openSettingsWindow takes a copy and shows the first page.
func (a *App) openSettingsWindow() {
	a.settings.open = true
	a.bump()
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	a.settings.err = ""
	a.settings.page = pageNetwork
	a.bump()
}

// closeSettingsWindow throws the draft away, which is what 取消 does.
func (a *App) closeSettingsWindow() {
	a.settings.open = false
	a.bump()
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	a.settings.err = ""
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

	a.global = d
	// Appearance persists beside the agent settings; a write failure keeps
	// the in-memory choice working for this run.
	if root := instancesRootOf(a); root != "" {
		if cur, err := config.LoadSettings(root); err == nil {
			cur.Language = string(d.Language)
			cur.Theme = d.Theme
			_ = config.SaveSettings(root, cur)
		}
	}
	a.applyReconnectPolicy()
	a.settings.committed = d
	a.settings.err = ""
	a.settings.open = false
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

// instancesRootOf is the config root the window writes appearance to.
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
