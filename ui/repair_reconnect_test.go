package ui

// accept27 O8: Connect after a manual Disconnect must dial again. Disconnect
// sets manualClose so the auto-reconnect watcher stays quiet; dial checked that
// flag after the handshake and aborted a fresh Connect as "closed during
// connect" before clearing it. A manual Connect is the operator asking again,
// so it clears the guard at the start; a Disconnect that lands mid-dial sets it
// again and the post-handshake check still honours it.

import (
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

func TestConnectAfterDisconnectReconnects(t *testing.T) {
	a := s2App(t, s2Station(t))
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	tt.Frame()
	connect := i18n.T(i18n.Default, i18n.ActionConnect)
	disconnect := i18n.T(i18n.Default, i18n.ActionDisconnect)
	if err := tt.Click(connect); err != nil {
		t.Fatal(err)
	}
	waitFrame(t, tt, "the link to come up", func() bool {
		st, _ := a.link().State()
		return st == session.Ready
	})
	if err := tt.Click(disconnect); err != nil {
		t.Fatal(err)
	}
	waitFrame(t, tt, "the link to close", func() bool {
		st, _ := a.link().State()
		return st == session.Closed
	})
	if err := tt.Click(connect); err != nil {
		t.Fatal(err)
	}
	waitFrame(t, tt, "the link to come back up", func() bool {
		st, _ := a.link().State()
		return st == session.Ready
	})
}
