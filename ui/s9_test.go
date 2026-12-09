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

	create := observableText(i18n.Default, ObsActionNewInstance)
	if in, ok := access(t, tt, create); !ok {
		t.Fatalf("%q not found:\n%s", create, strings.Join(tt.Texts(), "\n"))
	} else if in.Disabled {
		t.Fatalf("create should not be disabled when count exceeds old ceiling")
	}
	if err := tt.Click(create); err != nil {
		t.Fatalf("click create: %v", err)
	}
	tt.Frame()
	if _, ok := accessByRole(t, tt, u.RoleRadioGroup, observableText(i18n.Default, ObsWizardStep1Protocol)); !ok {
		t.Fatalf("wizard did not open:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
