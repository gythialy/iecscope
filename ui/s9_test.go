package ui

import (
	"strconv"
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/instance"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

func fill(t *testing.T, m *instance.Manager, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		name := "RTU-" + strconv.Itoa(i+1)
		if _, err := m.Create(instance.Spec{
			Name: name, Role: instance.Slave, Proto: instance.Proto104,
			Port: 2404 + i, CA: 1,
		}); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
}

func TestCreateNotBlockedByCount(t *testing.T) {
	m := instance.NewManager(t.TempDir(), 1)
	t.Cleanup(func() { _ = m.Close() })
	fill(t, m, 3)
	app := listApp(ledger.New(64), session.New(ledger.New(64)), m)
	tt := u.NewTester(app.View, 1440, 900)
	tt.Frame()

	// Two create entries are drawn now, by design: the rail's plus follows the
	// ceiling (F12.3) and disables itself past it, while the strip's button is
	// the manager's door. This test is about the manager, so it reads the one
	// right of the rail.
	create := observableText(i18n.Default, ObsActionNewInstance)
	in, ok := accessRightOf(t, tt, create, sidebarWidth)
	if !ok {
		t.Fatalf("%q not found right of the sidebar:\n%s", create, strings.Join(tt.Texts(), "\n"))
	}
	if in.Disabled {
		t.Fatalf("create should not be disabled when count exceeds old ceiling")
	}
	// By point, not by name: Click takes the first element showing the words,
	// and the rail's disabled plus comes first.
	tt.ClickAt(in.Bounds.Center())
	tt.Frame()
	if _, ok := accessByRole(t, tt, u.RoleRadioGroup, observableText(i18n.Default, ObsWizardStep1Protocol)); !ok {
		t.Fatalf("wizard did not open:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// accessRightOf is access, but only for a node starting right of x: the rail
// draws a create entry of its own, and the ceiling disables that one (F12.3), so
// a test about the manager's door has to say which one it means.
func accessRightOf(t *testing.T, tt *u.Tester, name string, x float32) (accessInfo, bool) {
	t.Helper()
	for _, n := range tt.Access().Nodes {
		if n.Label != name || float32(n.Bounds.X) <= x {
			continue
		}
		return accessInfo{
			Label: n.Label, Value: n.Value, Description: n.Description,
			Bounds: u.Rect{
				X: float32(n.Bounds.X), Y: float32(n.Bounds.Y),
				W: float32(n.Bounds.W), H: float32(n.Bounds.H),
			},
			Disabled: uint32(n.States)&stateDisabled != 0,
			Checked:  uint32(n.States)&stateChecked != 0,
		}, true
	}
	return accessInfo{}, false
}
