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
	"time"

	"github.com/gythialy/iecscope/internal/i18n"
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

// defaults is the configuration a fresh install starts from: a station accepts a
// ceiling of masters, the data root is where the app is told to write, and the
// window opens on the system's language.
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
	}

	a.global = d
	a.settings.committed = d
	a.settings.err = ""
	a.settings.open = false
	a.bump()
	a.setLanguage(d.Language)
}
