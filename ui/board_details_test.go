package ui

// The board details that the field-name comparison cannot see: a line of advice
// under a block, and the two readings the detail card gained. They are asserted
// on the rendered frame because the point is that they reach the window, not
// that the catalogue has them.

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/objects"
)

// TestUnknownBlockSaysWhy is the Objects-A second line: the block for addresses
// the point table does not describe says so, beside the count.
func TestUnknownBlockSaysWhy(t *testing.T) {
	a := panelApp()
	p := paletteFor(false)
	b := pointBlock{Unknown: true, Points: []objects.Entry{{IOA: 2001}, {IOA: 2002}}}

	tt := settle(t, a, paneFrame(a, func() { a.blockHeader(p, i18n.Default, b, len(b.Points)) }))

	if !tt.HasText(i18n.Tf(i18n.Default, i18n.PointsUnknownGroup, 2)) {
		t.Fatalf("the block does not count its points:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText(i18n.T(i18n.Default, i18n.PointsUnknownHint)) {
		t.Fatalf("the block does not say why:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

// TestDetailCardReadsQualityAndTime is the Telegrams-A 字段解析 card: seven
// readings, including the quality byte and the time tag. Both used to be folded
// into the value's hex and the card drew five rows.
func TestDetailCardReadsQualityAndTime(t *testing.T) {
	a := dumpWindow(t)
	a.panel.Set(panelDetail)
	tt := u.NewTester(a.View, dumpWidth, dumpHeight)
	tt.Frame()

	for _, want := range []string{
		i18n.T(i18n.Default, i18n.ParsedQuality),
		i18n.T(i18n.Default, i18n.ParsedTime),
	} {
		if !tt.HasText(want) {
			t.Fatalf("the detail card does not read %q:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestWizardOpensFromWorkspace: the sidebar's plus is on every workspace
// screen, so the wizard dialog has to be mounted there too. It was mounted only
// on the instances screen, and pressing 新建实例 in a workspace opened a draft
// that could never be drawn.
func TestWizardOpensFromWorkspace(t *testing.T) {
	a, _ := s14App(t)
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCreate)); err != nil {
		t.Fatalf("click 新建实例: %v", err)
	}
	frame(a, tt)

	if !tt.HasText(i18n.T(i18n.Default, i18n.ActionNextStep)) {
		t.Fatalf("the wizard is open but not drawn:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
