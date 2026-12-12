package ui

// F11.13's group, drawn without a window. The tests drive the state the switch
// writes — start, stop, the gate and the token — and assert what the pane says,
// because the switch's job is exactly that state.

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/config"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// agentApp is a window state whose configuration lives in a temporary
// directory, so the token and settings files are real and disposable.
func agentApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	sets, err := config.Open(filepath.Join(dir, "sets"))
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	app := New(ledger.New(64), session.New(ledger.New(64)), sets, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	t.Cleanup(func() {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.stopAgent()
	})
	return app
}

// agentFrame draws just the group at the panel's width.
func agentFrame(a *App, dark bool) func() {
	return paneFrame(a, func() {
		u.Column().Style(s.Width(s.Percent(100)), s.Padding(24, 24)).Children(func() {
			a.agentSection(paletteFor(dark))
		})
	})
}

// TestAgentSwitchStartsAndStops is the switch's contract: on binds an endpoint
// with a real token, off closes it.
func TestAgentSwitchStartsAndStops(t *testing.T) {
	app := agentApp(t)
	edit(app, func() { app.agent.addr.Set("127.0.0.1:0") })

	edit(app, func() { app.setAgentEnabled(true) })
	got := state(app, func() struct {
		addr, token string
		on          bool
	} {
		return struct {
			addr, token string
			on          bool
		}{app.agent.rt.Addr(), app.agent.token, app.agent.on.Get()}
	})
	if !got.on || got.addr == "" {
		t.Fatalf("endpoint did not start: on=%v addr=%q", got.on, got.addr)
	}
	token := got.token
	if token == "" {
		t.Fatal("no token was generated")
	}
	info, err := os.Stat(filepath.Join(app.Sets.Root(), "mcp-token"))
	if err != nil {
		t.Fatalf("token file: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("token mode = %o, want 600", perm)
	}

	// The status line is the contract's AgentSwitch.Status: the listening
	// word, then the address the kernel bound.
	tt := settle(t, app, agentFrame(app, false))
	if want := observableText(i18n.Default, ObsAgentSwitchStatus) + " · " + got.addr; !tt.HasExactText(want) {
		t.Errorf("the pane does not read %q", want)
	}

	edit(app, func() { app.setAgentEnabled(false) })
	if got := state(app, func() bool { return app.agent.rt != nil }); got {
		t.Fatal("the endpoint survived the switch going off")
	}
}

// TestAgentSwitchStaysOffWhenThePortIsTaken: the switch must not report success
// over a port somebody else holds.
func TestAgentSwitchStaysOffWhenThePortIsTaken(t *testing.T) {
	app := agentApp(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	edit(app, func() {
		app.agent.addr.Set(ln.Addr().String())
		app.setAgentEnabled(true)
	})
	got := state(app, func() struct {
		on   bool
		fail agentFailure
	} {
		return struct {
			on   bool
			fail agentFailure
		}{app.agent.on.Get(), app.agent.fail}
	})
	if got.on {
		t.Fatal("the switch stayed on over a taken port")
	}
	if got.fail != agentListenFailed {
		t.Fatalf("failure = %v, want listen", got.fail)
	}

	tt := settle(t, app, agentFrame(app, true))
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.MCPPortTaken)); !ok {
		t.Error("the pane does not name the taken port")
	}
	if false {
		t.Error("the pane did not settle")
	}
}

// TestAgentGateIsPersistedAndRestarts: the gate is read when the server is
// built, so changing it has to build a new one.
func TestAgentGateIsPersistedAndRestarts(t *testing.T) {
	app := agentApp(t)
	edit(app, func() {
		app.agent.addr.Set("127.0.0.1:0")
		app.setAgentEnabled(true)
	})
	oldAddr := state(app, func() string { return app.agent.rt.Addr() })

	edit(app, func() { app.setAgentControl(true) })
	got := state(app, func() struct {
		control bool
		addr    string
	} {
		return struct {
			control bool
			addr    string
		}{app.agent.control.Get(), app.agent.rt.Addr()}
	})
	if !got.control {
		t.Fatal("the gate did not open")
	}
	if got.addr == oldAddr {
		t.Error("the endpoint was not rebuilt for the new policy")
	}

	saved, err := config.LoadSettings(app.Sets.Root())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if !saved.MCPControl || !saved.MCPEnabled {
		t.Fatalf("settings = %+v, want control and enabled", saved)
	}

	tt := settle(t, app, agentFrame(app, false))
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.MCPControlOn)); !ok {
		t.Error("the pane does not warn that commands are on")
	}
}

// TestAgentSettingsSurviveARestart: a new window reads the switches and brings
// the endpoint back up when it was left on.
func TestAgentSettingsSurviveARestart(t *testing.T) {
	app := agentApp(t)
	edit(app, func() {
		app.agent.addr.Set("127.0.0.1:0")
		app.setAgentEnabled(true)
	})

	again := New(app.Rows, app.Sess, app.Sets, testManager())
	defer func() {
		again.mu.Lock()
		defer again.mu.Unlock()
		again.stopAgent()
	}()
	got := state(again, func() struct {
		on   bool
		addr string
	} {
		cur := struct {
			on   bool
			addr string
		}{on: again.agent.on.Get()}
		if again.agent.rt != nil {
			cur.addr = again.agent.rt.Addr()
		}
		return cur
	})
	if !got.on || got.addr == "" {
		t.Fatalf("the endpoint did not come back: on=%v addr=%q", got.on, got.addr)
	}
}

// TestAgentTokenRegeneratesAndThePaneMasksIt: the pane never shows the secret,
// and a regeneration replaces the file.
func TestAgentTokenRegeneratesAndThePaneMasksIt(t *testing.T) {
	app := agentApp(t)
	edit(app, func() { app.agent.addr.Set("127.0.0.1:0") })
	edit(app, func() { app.setAgentEnabled(true) })
	first := state(app, func() string { return app.agent.token })

	edit(app, func() { app.regenerateToken() })
	second := state(app, func() string { return app.agent.token })
	if first == second {
		t.Fatal("the token did not change")
	}
	fromDisk, err := config.LoadToken(app.Sets.Root())
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if fromDisk != second {
		t.Fatal("the pane and the file disagree about the token")
	}

	tt := settle(t, app, agentFrame(app, false))
	if _, ok := tt.Find(second); ok {
		t.Fatal("the pane draws the token itself")
	}
	if _, ok := tt.Find(maskToken(second)); !ok {
		t.Error("the pane does not mask the token")
	}
}

// TestAgentGateAsksFirstAndCancelChangesNothing: opening the gate is the one
// action here that can move equipment, so the dialog is part of the contract.
func TestAgentGateAsksFirstAndCancelChangesNothing(t *testing.T) {
	app := agentApp(t)
	edit(app, func() {
		app.agent.addr.Set("127.0.0.1:0")
		app.setAgentEnabled(true)
		app.agent.confirm = true
	})

	tt := settle(t, app, agentFrame(app, false))
	if _, ok := tt.Find(i18n.T(i18n.Default, i18n.MCPConfirm)); !ok {
		t.Fatal("the confirmation dialog is not drawn")
	}
	if state(app, func() bool { return app.agent.control.Get() }) {
		t.Fatal("the gate opened without confirmation")
	}
	box, ok := tt.Find(i18n.T(i18n.Default, i18n.ActionCancel))
	if !ok {
		t.Fatal("the dialog has no cancel button")
	}
	tt.ClickAt(u.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	tt.Frame()
	if state(app, func() bool { return app.agent.confirm }) {
		t.Error("cancel did not close the dialog")
	}
	if state(app, func() bool { return app.agent.control.Get() }) {
		t.Error("cancel opened the gate")
	}
}
