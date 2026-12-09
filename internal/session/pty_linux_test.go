//go:build linux

package session_test

import (
	"os"

	"golang.org/x/sys/unix"
)

// makeRaw clears the line discipline on a pty end, so the bytes cross as bytes.
//
// Linux reaches termios through TCGETS/TCSETS rather than the BSDs' TIOCGETA/
// TIOCSETA; the flag words sit in the same places once the struct is in hand.
func makeRaw(f *os.File) error {
	termios, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	if err != nil {
		return err
	}
	termios.Iflag = 0
	termios.Oflag = 0
	termios.Lflag = 0
	termios.Cflag = unix.CS8 | unix.CREAD | unix.CLOCAL
	termios.Cc[unix.VMIN] = 1
	termios.Cc[unix.VTIME] = 0
	return unix.IoctlSetTermios(int(f.Fd()), unix.TCSETS, termios)
}
