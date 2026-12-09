package session_test

// A pseudo-terminal stands in for a serial port (S10).
//
// The CI machine has no field device and no USB adapter, so the tests that need a
// serial line open a pty pair instead: the master writes into the slave end,
// which is what a real adapter looks like to `os.Open`, and whatever answers on
// the other end is this process. That exercises the port setup, the framing and
// the FT1.2 link procedures — everything except the wire, which only a real
// device can prove.

import (
	"os"
	"testing"

	"github.com/creack/pty"
)

// ptyPair is one pseudo-terminal: a master end and the slave path a session
// opens as if it were a serial device.
type ptyPair struct {
	master *os.File
	slave  *os.File
	name   string
}

// openPTY opens a pty pair and puts it in raw mode, which is what a serial port
// is: no line discipline interpreting the bytes between the two ends.
//
// The termios call is per platform — the ioctl numbers differ and are not
// portable — so makeRaw lives in pty_darwin_test.go and pty_linux_test.go.
func openPTY(t *testing.T) *ptyPair {
	t.Helper()

	master, slave, err := pty.Open()
	if err != nil {
		t.Skipf("no pty on this host: %v", err)
	}
	for _, f := range []*os.File{master, slave} {
		if err := makeRaw(f); err != nil {
			_ = master.Close()
			_ = slave.Close()
			t.Skipf("put the pty in raw mode: %v", err)
		}
	}
	p := &ptyPair{master: master, slave: slave, name: slave.Name()}
	t.Cleanup(func() {
		_ = p.master.Close()
		_ = p.slave.Close()
	})
	return p
}
