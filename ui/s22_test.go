package ui

// S22 (F1.5 and the link parameters): K refused at zero, a wider COT changing
// the frame that leaves, a named set surviving a restart, and the set in use
// undeletable.
//
// The far end is the same in-process station the S2/S3 flows use; the sets
// live in a temporary config directory the test owns.

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s22SettingsApp is a window on the settings sheet with its own set store.
func s22SettingsApp(t *testing.T) (*App, *config.Store) {
	t.Helper()
	sets, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open the set store: %v", err)
	}
	rows := ledger.New(256)
	sess := session.New(rows)
	app := New(rows, sess, sets, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	app.refreshSets()
	t.Cleanup(func() { _ = sess.Disconnect(context.WithoutCancel(t.Context())) })
	return app, sets
}

// s22Frame draws the settings sheet and returns its tester.
func s22Frame(t *testing.T, a *App) *u.Tester {
	t.Helper()
	return settle(t, a, settingsFrame(a))
}

// TestParamKZeroRefused is S22.1: K set to 0 and submitted is refused in
// place, on the field's own line, and nothing connects.
func TestParamKZeroRefused(t *testing.T) {
	a, _ := s22SettingsApp(t)
	tt := s22Frame(t, a)

	edit(a, func() { a.form.k = "0" })
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionApplyConnect)); err != nil {
		t.Fatalf("click apply: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsParamsK)
	if !ok {
		t.Fatalf("no refusal announced %s:\n%s", ObsParamsK, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.T(i18n.Default, i18n.ErrKPositive); info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsParamsK, info.Name, want)
	}
	if state(a, func() bool { return a.busyNow() }) {
		t.Fatal("a refused submit went busy")
	}
}

// s22StationWide is s2StationMode with both field widths named: the
// COT-length test needs a station that speaks the master's width, or the
// narrow master cannot complete its start against a standard one.
func s22StationWide(t *testing.T, points []station.Point, prof profile.Profile) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	serveCtx, stopServe := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: prof,
		Fields:  prof.Fields(),
		Logger:  discard(),
	}, func(c *apci.Conn) {
		st, stErr := sdk.NewOutstation(c, sdk.OutstationOptions{
			CA:      1,
			Profile: prof,
			Fields:  prof.Fields(),
			Logger:  discard(),
			Points:  points,
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		if err := st.Start(serveCtx); err != nil {
			_ = c.Close()
			return
		}
		<-serveCtx.Done()
		_ = st.Close()
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on loopback: %v", err)
	}
	t.Cleanup(func() {
		stopServe()
		_ = ln.Close()
		cancel()
	})
	return ln.Addr().String()
}

// TestCotSizeChangesFrameLength is S22.2: widening the COT from one octet to
// two makes the frame the master sends one byte longer, and the ledger's
// newest length cell says so. Both ends move together — a narrow master
// against a standard station cannot even start — so this is a real
// round-trip at each width, not an encoder comparison.
func TestCotSizeChangesFrameLength(t *testing.T) {
	points := s2Points()

	// readAt dials a station speaking cotLen, sends one read, and returns
	// the length of the master's own request frame as the ledger recorded
	// it: the TX row for the read, not the station's answer.
	readAt := func(cotLen int) int {
		t.Helper()
		prof := profile.IEC104
		prof.COTLen = cotLen
		addr := s22StationWide(t, points, prof)

		a := s2App(t, addr)
		// The form dials its own fields: point them at this station and
		// through validate, so the width reaches the session the way an
		// operator's edit would.
		hostPort := strings.SplitN(addr, ":", 2)
		edit(a, func() {
			a.form.host = hostPort[0]
			a.form.port = hostPort[1]
			a.form.cotLen = fmt.Sprint(cotLen)
		})
		_, _, sp, ok := a.validate()
		if !ok {
			t.Fatalf("validate cotLen=%d: %v", cotLen, state(a, func() map[string]string { return a.form.errs }))
		}
		if sp.Profile.COTLen != cotLen {
			t.Fatalf("validate carried COTLen %d, want %d", sp.Profile.COTLen, cotLen)
		}
		sp.Addr = addr
		edit(a, func() { a.link().SetParams(sp) })

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := a.link().Connect(ctx, sp); err != nil {
			t.Fatalf("connect cotLen=%d: %v", cotLen, err)
		}
		defer func() { _ = a.link().Disconnect(context.Background()) }()

		before := a.Rows.Len()
		if _, err := a.link().ReadCommand(ctx, 1001); err != nil {
			t.Fatalf("read cotLen=%d: %v", cotLen, err)
		}
		waitUntil(t, "the read to land", func() bool { return a.Rows.Len() > before })

		// The master's request is the first TX row after the connect's own
		// init frames; the answer that follows it is RX. Lengths are the
		// whole APCI frame either way, so the widths compare directly.
		for _, r := range a.Rows.Snapshot()[before:] {
			if r.Dir == ledger.Tx && r.Type != "" {
				return r.Length
			}
		}
		t.Fatalf("no TX frame recorded at cotLen=%d", cotLen)
		return 0
	}

	// The form refuses a third width the way it refuses a bad K.
	{
		a := s2App(t, s2Station(t))
		edit(a, func() { a.form.cotLen = "3" })
		if _, _, _, ok := a.validate(); ok {
			t.Fatal("a 3-octet COT was accepted")
		}
		if msg := state(a, func() string { return a.form.errs["cotLen"] }); msg == "" {
			t.Fatal("the refused COTLen left no error on its field")
		}
		_ = a.link().Disconnect(context.Background())
	}

	narrow := readAt(1)
	wide := readAt(2)
	if wide != narrow+1 {
		t.Fatalf("the wide frame is %d bytes, want the narrow %d plus its COT octet", wide, narrow)
	}

	// And the ledger's newest length cell announces that frame's length by
	// id, on a fresh wide connection: the cell and the wire agree.
	{
		prof := profile.IEC104
		addr := s22StationWide(t, points, prof)
		a := s2App(t, addr)
		sp := session.DefaultParams()
		sp.Addr = addr
		edit(a, func() { a.link().SetParams(sp) })
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := a.link().Connect(ctx, sp); err != nil {
			t.Fatalf("connect for the ledger cell: %v", err)
		}
		defer func() { _ = a.link().Disconnect(context.Background()) }()
		before := a.Rows.Len()
		if _, err := a.link().ReadCommand(ctx, 1001); err != nil {
			t.Fatalf("read for the ledger cell: %v", err)
		}
		waitUntil(t, "the read to land", func() bool { return a.Rows.Len() > before })
		a.panel.Set(panelLedger)
		t2 := u.NewTester(func() { a.View() }, 1440, 900)
		t2.Frame()
		rows := a.Rows.Snapshot()
		last := rows[len(rows)-1]
		info, ok := accessByDescription(t, t2, ObsLedgerLastLength)
		if !ok {
			t.Fatalf("no length announced %s:\n%s", ObsLedgerLastLength, strings.Join(t2.Texts(), "\n"))
		}
		if want := fmt.Sprint(last.Length); info.Name != want {
			t.Fatalf("%s reads %q, want the newest row's length %q", ObsLedgerLastLength, info.Name, want)
		}
	}
}

// TestProfileSetSurvivesRestart is S22.3: a set saved under a name is still
// there, under that name, when a fresh window re-reads the same store.
func TestProfileSetSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	sets, err := config.Open(dir)
	if err != nil {
		t.Fatalf("open the set store: %v", err)
	}
	rows := ledger.New(256)
	sess := session.New(rows)
	a := New(rows, sess, sets, testManager())
	// Seed is System now; pin concrete default for host independence.
	a.lang.Set(i18n.Default)
	a.screen.Set(screenWorkspace)
	a.refreshSets()
	t.Cleanup(func() { _ = sess.Disconnect(context.WithoutCancel(t.Context())) })

	tt := s22Frame(t, a)
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSaveAs)); err != nil {
		t.Fatalf("open save-as: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()
	typeInto(t, tt, i18n.T(i18n.Default, i18n.SetSaveName), "现场 A")
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionSave)); err != nil {
		t.Fatalf("click save: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	tt.Frame()

	info, ok := accessByDescription(t, tt, ObsProfileLibEntry)
	if !ok {
		t.Fatalf("no saved line announced %s:\n%s", ObsProfileLibEntry, strings.Join(tt.Texts(), "\n"))
	}
	want := i18n.Tf(i18n.Default, i18n.SetSaved, "现场 A")
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsProfileLibEntry, info.Name, want)
	}

	// Restart: a new store over the same directory, a new window over it.
	reopened, err := config.Open(dir)
	if err != nil {
		t.Fatalf("reopen the set store: %v", err)
	}
	found := false
	for _, it := range reopened.List() {
		if it.Name == "现场 A" && it.Err == nil {
			found = true
		}
	}
	if !found {
		t.Fatalf("the restarted window does not list 现场 A: %v", reopened.List())
	}
	rows2 := ledger.New(256)
	sess2 := session.New(rows2)
	b := New(rows2, sess2, reopened, testManager())
	b.screen.Set(screenWorkspace)
	b.refreshSets()
	t.Cleanup(func() { _ = sess2.Disconnect(context.WithoutCancel(t.Context())) })
	if got := state(b, func() []string {
		names := []string{}
		for _, it := range b.items() {
			names = append(names, it.Name)
		}
		return names
	}); !slices.Contains(got, "现场 A") {
		t.Fatalf("the restarted window's sets are %v, want 现场 A among them", got)
	}
}

// TestDeletingActiveSetRefused is S22.4: the set the live session opened with
// cannot be deleted — its button is dead, and the file stays.
func TestDeletingActiveSetRefused(t *testing.T) {
	a, sets := s22SettingsApp(t)

	// Save a set, select it, and mark it as the one the session opened with.
	if !a.saveSet("现场 A") {
		t.Fatalf("save the set: %s", state(a, func() string { return a.setMsg }))
	}
	edit(a, func() {
		a.setName = "现场 A"
		a.connectedWith = "现场 A"
	})

	tt := s22Frame(t, a)
	del := i18n.T(i18n.Default, i18n.ActionDelete)
	info, ok := tt.AccessByRole(u.RoleButton, del)
	if !ok {
		t.Fatalf("no delete control named %q:\n%s", del, strings.Join(tt.Texts(), "\n"))
	}
	if !info.Disabled {
		t.Fatalf("the delete button is enabled for the set in use, want disabled")
	}
	// And the refusal behind it: pressing deleteSet keeps the file.
	a.deleteSet()
	if !sets.Exists("现场 A") {
		t.Fatal("the set in use was deleted")
	}
	// A different set deletes cleanly, and its button is live.
	if !a.saveSet("现场 B") {
		t.Fatalf("save the second set: %s", state(a, func() string { return a.setMsg }))
	}
	edit(a, func() {
		a.setName = "现场 B"
		a.bump()
	})
	tt.Frame()
	info, ok = tt.AccessByRole(u.RoleButton, del)
	if !ok {
		t.Fatalf("no delete control after selecting a free set")
	}
	if info.Disabled {
		t.Fatalf("the delete button is disabled for a set not in use")
	}
}
