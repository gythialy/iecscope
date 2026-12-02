package ui

import (
	"testing"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// The session names its own result kinds in Chinese for the log; the window
// translates them. A control command arrives already translated and passes
// through.
func TestResultKindIsTranslated(t *testing.T) {
	cases := []struct {
		kind string
		zh   string
		en   string
	}{
		{session.KindInterrogate, "总召", "Interrogate"},
		{session.KindRead, "读", "Read"},
		{session.KindClockSync, "时钟同步", "Clock sync"},
		{session.KindBuildSend, "构造发送", "Build & send"},
		{session.KindCounter, "计数", "Counter"},
		{session.KindParamRead, "参数读", "Parameter read"},
		{session.KindParamWrite, "参数写", "Parameter write"},
		{session.KindParamActivate, "参数激活", "Parameter activate"},
	}
	for _, c := range cases {
		if got := resultKind(i18n.ZH, c.kind); got != c.zh {
			t.Errorf("%s in ZH = %q, want %q", c.kind, got, c.zh)
		}
		if got := resultKind(i18n.EN, c.kind); got != c.en {
			t.Errorf("%s in EN = %q, want %q", c.kind, got, c.en)
		}
	}

	const command = "Single command"
	if got := resultKind(i18n.EN, command); got != command {
		t.Errorf("a control command = %q, want it unchanged", got)
	}
}
