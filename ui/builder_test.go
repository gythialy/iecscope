package ui

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// builderApp is a window state with no configuration store and nothing
// connected, which is what the builder pane has to survive: it must draw, preview
// and refuse without a session behind it.
func builderApp() *App {
	return New(ledger.New(64), session.New(ledger.New(64)), nil)
}

// TestBuilderPaneDraws is the smoke test of the pane F4.9–F4.11 share: it settles,
// it previews the bytes of a frame before anything is sent, and it keeps the
// refusal of an invalid frame in place.
func TestBuilderPaneDraws(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)

	tt := u.NewTester(func(c *u.Context) { a.BuilderPane(c, p) }, 1440, 760)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("the pane did not settle")
	}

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
	f.hex = "68 03 0"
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
	if tt.FramePending() {
		t.Fatal("the pane did not settle after the refusal")
	}
}

// TestBuilderPaneDescriptors pins the second section: registering a definition
// through the pane lists it, and the registry refuses a standard type in place.
func TestBuilderPaneDescriptors(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)
	f := a.builder()

	f.desc = `{"type": 201, "elements": [{"name": "kind", "kind": "u8"}]}`
	a.registerDescriptor(f)
	if f.err != "" {
		t.Fatalf("registering a valid definition failed: %s", f.err)
	}
	if got := f.note; !strings.Contains(got, "201") {
		t.Fatalf("the pane reported %q, want the registered type", got)
	}

	// A standard type cannot be redefined, and the pane says why.
	f.desc = `{"type": 1, "elements": [{"name": "x", "kind": "u8"}]}`
	a.registerDescriptor(f)
	if f.err == "" {
		t.Fatal("redefining M_SP_NA_1 was accepted")
	}

	tt := u.NewTester(func(c *u.Context) { a.BuilderPane(c, p) }, 1440, 760)
	tt.Frame()
	if !tt.HasText("类型 201") {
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
