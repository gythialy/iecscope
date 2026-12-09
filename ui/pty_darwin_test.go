//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package ui

import (
	"os"

	"golang.org/x/sys/unix"
)

// makeRaw clears the line discipline on a pty end, so the bytes cross as bytes.
//
// The BSDs reach termios with get/set ioctls and put the four flag words straight
// into the struct. Linux uses TCGETS/TCSETS instead; pty_linux_test.go has it.
func makeRaw(f *os.File) error {
	termios, err := unix.IoctlGetTermios(int(f.Fd()), unix.TIOCGETA)
	if err != nil {
		return err
	}
	termios.Iflag = 0
	termios.Oflag = 0
	termios.Lflag = 0
	termios.Cflag = unix.CS8 | unix.CREAD | unix.CLOCAL
	termios.Cc[unix.VMIN] = 1
	termios.Cc[unix.VTIME] = 0
	return unix.IoctlSetTermios(int(f.Fd()), unix.TIOCSETA, termios)
}
