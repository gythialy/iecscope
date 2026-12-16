package ui

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// builderApp is a window state with no configuration store and nothing
// connected, which is what the builder pane has to survive: it must draw, preview
// and refuse without a session behind it.
func builderApp() *App {
	a := New(ledger.New(64), session.New(ledger.New(64)), nil, testManager())
	// Seed is System now; pin the concrete default for host independence.
	a.lang.Set(i18n.Default)
	// The command pane's counter/parameter cards start folded (batch B7a);
	// pane tests that read them unfold once here.
	a.cmdFolded = u.NewSignal(false)
	return a
}

// descriptorRun counts the runs of the descriptor test. The registry a custom type
// is installed in is the process's, so a fixed type id would make the second run
// of the test fail on "already registered" instead of testing the pane.
var descriptorRun atomic.Uint32

// nextDescriptorID hands one run a custom type id of its own, inside the 200–249
// window the standard leaves for user types.
func nextDescriptorID() uint8 {
	return uint8(200 + (descriptorRun.Add(1)-1)%50)
}

// TestBuilderPaneDraws is the smoke test of the pane F4.9–F4.11 share: it settles,
// it previews the bytes of a frame before anything is sent, and it keeps the
// refusal of an invalid frame in place.
func TestBuilderPaneDraws(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)

	tt := u.NewTester(paneFrame(a, func() { a.BuilderPane(p) }), 1440, 760)
	tt.Frame()

	// The default text is one valid M_SP_NA_1, so the preview names it before any
	// frame is sent.
	if !tt.HasText("M_SP_NA_1 · CA 1 · COT(3) · 10 字节 · 1 个对象") {
		t.Fatalf("the preview line is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("01 01 03 00 01 00 64 00 00 01") {
		t.Fatalf("the byte preview is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if !tt.HasText("发送这些字节") || !tt.HasText("开始监听") {
		t.Fatalf("the pane's actions are missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// An invalid frame is refused in place, with the reason on the pane and not
	// one byte on the wire.
	f := a.builder()
	f.hex.Set("68 03 0")
	// A cell changed from the test is a change the frame has to be told about:
	// v1 repaints what a cell says changed, and the pane's own preview is built
	// from the field, not from the cell.
	edit(a, func() { a.bump() })
	tt.Frame()
	if !tt.HasText("奇数位") && !hasPrefix(tt.Texts(), "十六进制有") {
		t.Fatalf("the refusal of an odd-digit input is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	if got := a.Rows.Len(); got != 0 {
		t.Fatalf("the pane sent %d frames while previewing invalid hex", got)
	}
	if err := tt.Click("发送这些字节"); err != nil {
		t.Fatalf("click the send button: %v", err)
	}
	tt.Frame()
	f = a.builder()
	if f.err == "" {
		t.Fatal("sending an invalid frame left no refusal behind")
	}
	if got := a.Rows.Len(); got != 0 {
		t.Fatalf("an invalid frame reached the wire: %d rows", got)
	}
}

// TestBuilderPaneDescriptors pins the second section: registering a definition
// through the pane lists it, and the registry refuses a standard type in place.
func TestBuilderPaneDescriptors(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)
	f := a.builder()
	typ := nextDescriptorID()

	f.desc.Set(fmt.Sprintf(`{"type": %d, "elements": [{"name": "kind", "kind": "u8"}]}`, typ))
	a.drawFrame(func() { a.registerDescriptor(f) })
	if f.err != "" {
		t.Fatalf("registering a valid definition failed: %s", f.err)
	}
	if got := f.note; !strings.Contains(got, fmt.Sprint(typ)) {
		t.Fatalf("the pane reported %q, want the registered type %d", got, typ)
	}

	// A standard type cannot be redefined, and the pane says why.
	f.desc.Set(`{"type": 1, "elements": [{"name": "x", "kind": "u8"}]}`)
	a.drawFrame(func() { a.registerDescriptor(f) })
	if f.err == "" {
		t.Fatal("redefining M_SP_NA_1 was accepted")
	}

	tt := u.NewTester(paneFrame(a, func() { a.BuilderPane(p) }), 1440, 760)
	tt.Frame()
	if !tt.HasText(fmt.Sprintf("类型 %d", typ)) {
		t.Fatalf("the registered type is not listed:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}

func hasPrefix(texts []string, prefix string) bool {
	for _, s := range texts {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}
