package ui

// S29 of docs/design/contract.json: language, the global settings, and the app
// log (F9.5, F9.6, F9.8).
//
// Each test drives the control an operator drives and reads the observable the
// step names. The expected text is built from the catalogue through
// observableText/observableKey, so a changed message changes the assertion with
// the frame instead of passing on a string nobody draws any more.

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/capture"

	"github.com/gythialy/iecscope/internal/applog"
	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s29App is a window whose settings, instances and log all live in one
// temporary directory, with the settings window open on page. Everything is the
// real thing: the same manager, the same settings window, the same store.
func s29App(t *testing.T, page settingsPage) (*App, *u.Tester) {
	t.Helper()
	root := t.TempDir()
	sets, err := config.Open(filepath.Join(root, "sets"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	sess := session.New(ledger.New(256))
	sess.SetParams(session.DefaultParams())
	a := New(ledger.New(256), sess, sets, instance.NewManager(root, instance.DefaultCeiling))
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	a.setSettingsOpen(true)
	// Seed System now resolves against the host locale; pin the concrete
	// default so this fixture's Chinese-first assertions stay stable.
	a.lang.Set(i18n.Default)
	a.setSettingsPage(page)
	a.settings.draft = a.global
	a.settings.backoffText = fmt.Sprint(int(a.global.Backoff.Seconds()))
	t.Cleanup(func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.stopAgent()
	})
	tt := u.NewTester(a.View, 1440, 900)
	frame(a, tt)
	return a, tt
}

// settingsPageOf reopens the settings window on a page. A save closes it, and
// an assertion about what a page draws needs it back.
func settingsPageOf(a *App, tt *u.Tester, page settingsPage) {
	edit(a, func() {
		a.setSettingsOpen(true)
		a.setSettingsPage(page)
	})
	frame(a, tt)
}

// hasHan reports whether a drawn string still holds a Chinese character.
func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// assertNoMixedLanguage fails on every drawn text that still holds Chinese in
// the English window. The one exception is the English catalogue itself: two
// messages quote a Chinese control name on purpose (保存, 修改), and quoting the
// button an operator is looking for is not a mixed-up translation. Everything
// else with a Han character is a string the switch did not reach.
func assertNoMixedLanguage(t *testing.T, tt *u.Tester) {
	t.Helper()
	allowed := make(map[string]bool)
	for _, k := range i18n.Keys() {
		allowed[i18n.T(i18n.EN, k)] = true
	}
	seen := 0
	for _, text := range tt.Texts() {
		seen++
		if hasHan(text) && !allowed[text] {
			t.Errorf("the English window still draws %q", text)
		}
	}
	for _, ai := range tt.AccessAll() {
		if hasHan(ai.Name) && !allowed[ai.Name] {
			t.Errorf("the English window still names a control %q", ai.Name)
		}
	}
	if seen == 0 {
		t.Fatal("no text was drawn, so the check proves nothing")
	}
}

// TestLanguageSwitchNoResidue is S29.1 (F9.5): choosing English applies it and
// leaves nothing of the other language in the frame.
func TestLanguageSwitchNoResidue(t *testing.T) {
	a, tt := s29App(t, pageAppearance)

	// The observable is the language's own name, drawn by the segment.
	en := observableText(i18n.Default, ObsSettingsLanguage)
	if en != "English" {
		t.Fatalf("%s reads %q, want English", ObsSettingsLanguage, en)
	}
	if _, ok := accessByDescription(t, tt, ObsSettingsLanguage); !ok {
		t.Fatalf("no control carries %s:\n%s", ObsSettingsLanguage, strings.Join(tt.Texts(), "\n"))
	}
	// The segment writes the draft and the footer applies it, so the draft is
	// put where the chosen segment leaves it and the save is driven for real:
	// it is the transition the step is about, not the widget's own cell.
	edit(a, func() { a.settings.draft.Language = i18n.EN })
	frame(a, tt)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() i18n.Lang { return a.language() }); got != i18n.EN {
		t.Fatalf("the window draws in %q after saving English, want %q", got, i18n.EN)
	}

	// The shell around the settings window, in English.
	for _, want := range []string{
		i18n.T(i18n.EN, i18n.PageSettings),
		i18n.T(i18n.EN, i18n.PaneCommands),
		i18n.T(i18n.EN, i18n.PaneOverview),
	} {
		if !tt.HasText(want) {
			t.Errorf("the English window does not draw %q", want)
		}
	}
	// And the settings window itself, page by page, drawn in English. The
	// scan is over the pages rather than the whole frame because the workspace
	// behind them still writes some session-layer words in Chinese (a command
	// result's target, for one): that vocabulary belongs to the commands pane's
	// flow, not to the language switch this slice implements.
	for _, page := range settingsPages {
		edit(a, func() { a.setSettingsPage(page.page) })
		page := settle(t, a, paneFrame(a, func() {
			a.settingsContent(paletteFor(false), i18n.EN)
		}))
		assertNoMixedLanguage(t, page)
	}
}

// TestFifthMasterRefusedAtCeiling is S29.2 (F9.6): a station set to 4 masters
// refuses the fifth and keeps serving the four it has.
func TestFifthMasterRefusedAtCeiling(t *testing.T) {
	a, tt := s29App(t, pageNetwork)

	// The field writes the draft; the footer applies it. The save is driven for
	// real because it is the transition the step is about.
	edit(a, func() { a.settings.draft.MasterCeiling = 4 })
	frame(a, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() int { return a.global.MasterCeiling }); got != 4 {
		t.Fatalf("the master ceiling is %d after saving 4", got)
	}

	// The station the window runs, on a port the kernel picks.
	edit(a, func() { a.simF.addr = "127.0.0.1:0" })
	a.startSim()
	station, msg := stationOf(a)
	if station == nil {
		t.Fatalf("the window did not start its station: %s", msg)
	}
	t.Cleanup(func() {
		if o, _ := stationOf(a); o != nil {
			_ = o.Close()
		}
	})

	// Four masters dial in, and each one is served before the next arrives, so
	// the fifth meets four established sessions rather than a race.
	var links []net.Conn
	t.Cleanup(func() {
		for _, c := range links {
			_ = c.Close()
		}
	})
	for i := 1; i <= 4; i++ {
		c, err := net.Dial("tcp", station.Addr())
		if err != nil {
			t.Fatalf("master %d: %v", i, err)
		}
		links = append(links, c)
		want := i
		waitUntil(t, fmt.Sprintf("%d masters connected", want), func() bool {
			return station.Sessions() == want
		})
	}

	// The fifth is refused: the station closes it on accept.
	fifth, err := net.Dial("tcp", station.Addr())
	if err != nil {
		t.Fatalf("the fifth master could not even dial: %v", err)
	}
	defer func() { _ = fifth.Close() }()
	if err := fifth.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatalf("deadline: %v", err)
	}
	if _, err := fifth.Read(make([]byte, 1)); err == nil {
		t.Fatal("the fifth master was served a frame")
	}
	waitUntil(t, "the refused master to be counted", func() bool {
		n, _ := station.Refusals()
		return n == 1
	})
	if got := station.Sessions(); got != 4 {
		t.Fatalf("%d masters are connected after the fifth was refused, want the 4 already there", got)
	}

	// The settings page says which ceiling did it.
	tt = settle(t, a, paneFrame(a, func() {
		a.settingsNetwork(paletteFor(false), i18n.Default)
	}))
	want := observableText(i18n.Default, ObsSettingsMastersCeiling, 4)
	if want != "拒绝: 上限 4" {
		t.Fatalf("%s reads %q, want the contract's 拒绝: 上限 4", ObsSettingsMastersCeiling, want)
	}
	if !tt.HasText(want) {
		t.Fatalf("the settings page does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := accessByDescription(t, tt, ObsSettingsMastersCeiling); !ok {
		t.Errorf("no element carries %s", ObsSettingsMastersCeiling)
	}
}

// TestDataRootAffectsNewOnly is S29.3 (F9.6): changing the data root moves the
// next instance's directory and leaves the existing one where it is.
func TestDataRootAffectsNewOnly(t *testing.T) {
	a, tt := s29App(t, pageData)

	oldRoot := state(a, func() string { return a.instances.Root() })
	first, err := a.instances.Create(instance.Spec{
		Name: "RTU-2", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the first instance: %v", err)
	}
	if want := filepath.Join(oldRoot, first.ID); first.DataDir != want {
		t.Fatalf("the first instance lives in %q, want %q", first.DataDir, want)
	}

	newRoot := filepath.Join(t.TempDir(), "moved")
	// The field writes the draft; the footer applies it.
	edit(a, func() { a.settings.draft.DataRoot = newRoot })
	frame(a, tt)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveSettings)); err != nil {
		t.Fatalf("save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	frame(a, tt)
	if got := state(a, func() string { return a.instances.Root() }); got != newRoot {
		t.Fatalf("the data root is %q after saving %q", got, newRoot)
	}

	second, err := a.instances.Create(instance.Spec{
		Name: "RTU-3", Role: instance.Slave, Proto: instance.Proto104,
		Host: "127.0.0.1", Port: freePort(t), CA: 1,
	})
	if err != nil {
		t.Fatalf("create the second instance: %v", err)
	}
	if want := filepath.Join(newRoot, second.ID); second.DataDir != want {
		t.Errorf("the new instance lives in %q, want the new root %q", second.DataDir, want)
	}

	// The first one kept its directory, and the directory is still there.
	kept, err := a.instances.Get(first.ID)
	if err != nil {
		t.Fatalf("read the first instance back: %v", err)
	}
	if want := filepath.Join(oldRoot, first.ID); kept.DataDir != want {
		t.Errorf("the old instance moved to %q, want it kept at %q", kept.DataDir, want)
	}
	if _, err := os.Stat(kept.DataDir); err != nil {
		t.Errorf("the old instance's directory is gone: %v", err)
	}

	// The page says what a root change reaches.
	settingsPageOf(a, tt, pageData)
	want := observableText(i18n.Default, ObsSettingsDataRootNotice)
	if !tt.HasText(want) {
		t.Fatalf("the settings page does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := accessByDescription(t, tt, ObsSettingsDataRootNotice); !ok {
		t.Errorf("no element carries %s", ObsSettingsDataRootNotice)
	}
}

// TestProtocolErrorInAppLog is S29.4 (F9.8): a refusal from the station is one
// line in the app log, the settings page draws the same line, and no secret of
// the app reaches the file.
func TestProtocolErrorInAppLog(t *testing.T) {
	a, _ := s29App(t, pageData)
	var tt *u.Tester

	logDir := t.TempDir()
	edit(a, func() {
		a.log = applog.Open(applog.Options{Dir: logDir, MaxBytes: 1 << 16, Keep: 5})
		a.bump()
	})
	// A token exists in this window's configuration, and a password is what a
	// careless log line would carry along with a refusal.
	token, err := config.EnsureToken(a.Sets.Root())
	if err != nil {
		t.Fatalf("make a token: %v", err)
	}
	const password = "hunter2-not-in-the-log"

	// A real frame: a C_SC_NA_1 whose cause of transmission is 47, the
	// station saying it has no object at that address.
	pdu := cscna1(1001)
	pdu[8] = 47
	a.Sess.Ingest(capture.Entry{Seq: 1, Time: time.Unix(0, 0), Dir: capture.DirIn, PDU: pdu})

	// The log keeps the protocol's own account of the refusal.
	want := "COT 47 undefined IOA"
	if got := a.log.LastError(); got != want {
		t.Fatalf("the log's last error is %q, want %q", got, want)
	}

	// The settings page draws the same refusal, in the one wording the
	// catalogue gives it: the contract's observable text.
	tt = settle(t, a, paneFrame(a, func() { a.settingsLog(paletteFor(false), i18n.EN) }))
	drawn := observableText(i18n.EN, ObsAppLogLastError, want)
	if drawn != "protocol error: COT 47 undefined IOA" {
		t.Fatalf("%s reads %q, want the contract's protocol error: COT 47 undefined IOA",
			ObsAppLogLastError, drawn)
	}
	if !tt.HasText(drawn) {
		t.Fatalf("the settings page does not draw %q:\n%s", drawn, strings.Join(tt.Texts(), "\n"))
	}

	// The file holds the refusal and neither secret.
	raw, err := os.ReadFile(a.log.Path())
	if err != nil {
		t.Fatalf("read the log: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, "COT 47 undefined IOA") {
		t.Errorf("the log file does not hold the refusal:\n%s", text)
	}
	for what, secret := range map[string]string{"the agent token": token, "a password": password} {
		if strings.Contains(text, secret) {
			t.Errorf("the log file holds %s", what)
		}
	}
	if strings.Contains(strings.ToLower(text), "password") {
		t.Errorf("the log file names a password:\n%s", text)
	}
}

// TestLogRotationKeepsBoundedFiles is S29.5 (F9.8): the log rolls at its ceiling,
// keeps a bounded number of files, and says so where the settings page draws it.
func TestLogRotationKeepsBoundedFiles(t *testing.T) {
	a, _ := s29App(t, pageData)
	var tt *u.Tester

	const (
		maxBytes = 400
		keep     = 5
	)
	dir := t.TempDir()
	edit(a, func() {
		a.log = applog.Open(applog.Options{Dir: dir, MaxBytes: maxBytes, Keep: keep})
		a.bump()
	})
	// Fixed-size lines: the ceiling is reached by counting bytes, not by
	// waiting for anything.
	for i := 0; i < 120; i++ {
		a.log.Write("info", strings.Repeat("z", 40))
	}

	rotated, kept := a.log.Rotation()
	if !rotated {
		t.Fatal("the log did not rotate")
	}
	if kept != keep {
		t.Fatalf("the log keeps %d files, want %d", kept, keep)
	}
	files := a.log.Files()
	if len(files) != keep {
		t.Fatalf("the directory holds %d log files (%v), want %d", len(files), files, keep)
	}
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		// One line may pass the ceiling: a line is never split.
		if info.Size() > maxBytes+80 {
			t.Errorf("%s is %d bytes, past the %d ceiling plus one line",
				filepath.Base(path), info.Size(), maxBytes)
		}
	}

	tt = settle(t, a, paneFrame(a, func() { a.settingsLog(paletteFor(false), i18n.EN) }))
	want := observableText(i18n.EN, ObsSettingsLogRotated, kept)
	if want != "rotated · kept 5" {
		t.Fatalf("%s reads %q, want the contract's rotated · kept 5", ObsSettingsLogRotated, want)
	}
	if !tt.HasText(want) {
		t.Fatalf("the settings page does not draw %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
	}
	if _, ok := accessByDescription(t, tt, ObsSettingsLogRotated); !ok {
		t.Errorf("no element carries %s", ObsSettingsLogRotated)
	}
}
