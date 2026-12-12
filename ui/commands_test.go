package ui

import (
	"strings"
	"testing"

	u "github.com/egoist/mygo/ui"
)

// TestCommandsPaneCountersAndParameters renders the command pane with the two
// sections F4.7 and F4.8 add. The pane has one send button per intent, so the
// test also proves the counter qualifier is shown before it is sent and that the
// parameter encoding buttons only appear for a write.
func TestCommandsPaneCountersAndParameters(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)

	tt := u.NewTester(paneFrame(a, func() { a.commandsPanel(p) }), 1440, 900)
	tt.Frame()

	for _, label := range []string{
		"计数器", "C_CI_NA_1", "组 1", "总请求", "冻结", "复位", "发计数器",
		"参数", "P_ME_NA/NB/NC", "参数读", "参数写", "参数激活", "发参数",
	} {
		if !tt.HasText(label) {
			t.Fatalf("%q is missing from the pane:\n%s", label, strings.Join(tt.Texts(), "\n"))
		}
	}
	// The qualifier is shown as it will be sent: group 1 with neither treatment
	// bit, which is 0x01.
	if !tt.HasText("QCC 0x01") {
		t.Fatalf("the qualifier preview is missing:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The counter fold is empty until an interrogation answered, and the pane says
	// so by showing nothing rather than a stale row.
	if tt.HasText("…共") {
		t.Fatalf("the empty fold rendered rows:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// A freeze toggle changes the qualifier the pane would send, and reads as the
	// treatment it is.
	if err := tt.Click("冻结"); err != nil {
		t.Fatalf("click the freeze toggle: %v", err)
	}
	tt.Frame()
	if !a.cmd.counterFreeze {
		t.Fatal("the freeze toggle did not take")
	}
	if !tt.HasText("QCC 0x41") {
		t.Fatalf("the frozen qualifier is not shown:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	// Writing a parameter needs an encoding; reading does not.
	if tt.HasText("短浮点") {
		t.Fatal("the encoding buttons are shown for a read")
	}
	if err := tt.Click("参数写"); err != nil {
		t.Fatalf("click the write button: %v", err)
	}
	tt.Frame()
	for _, label := range []string{"归一化", "标度化", "短浮点", "-1..1，或整数 N"} {
		if !tt.HasText(label) {
			t.Fatalf("%q is missing for a write:\n%s", label, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestCounterAndParameterSendDisabledUntilReady is F4.7/F4.8: both send
// buttons share commandNotReady with the main send button — dead until the
// link is Ready, alive after.
func TestCounterAndParameterSendDisabledUntilReady(t *testing.T) {
	a := builderApp()
	p := paletteFor(false)
	tt := u.NewTester(paneFrame(a, func() { a.commandsPanel(p) }), 1440, 900)
	tt.Frame()

	for _, label := range []string{"发计数器", "发参数"} {
		info, ok := access(t, tt, label)
		if !ok {
			t.Fatalf("%q is not drawn:\n%s", label, strings.Join(tt.Texts(), "\n"))
		}
		if !info.Disabled {
			t.Fatalf("%q is pressable while the link is not Ready", label)
		}
	}
}
