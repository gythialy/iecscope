//go:build darwin

package session

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// This file is the one place the app touches a serial device node. It is OS
// transport setup, not protocol: g60870's transport/serial owns the simulated
// line and the FT1.2 framing rules, and every octet still travels through its
// Bus. Opening a real port needs the terminal driver, which is a syscall the
// standard library exposes only per platform.

// openPort opens a serial device and puts its terminal driver in raw mode.
// Raw mode is not a preference: the FT1.2 reader needs the octets exactly as
// they arrived, with no echo, no line editing and no CR/LF translation.
func openPort(s SerialSettings) (*os.File, error) {
	if s.Device == "" {
		return nil, fmt.Errorf("串口设备不能为空")
	}
	f, err := os.OpenFile(s.Device, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, fmt.Errorf("打开串口 %s: %w", s.Device, err)
	}
	if err := setLine(f, s); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}

// setLine writes one port's line parameters. The read is taken first so the
// bits this function does not own — hardware flow control, for one — keep the
// value the system already had.
func setLine(f *os.File, s SerialSettings) error {
	t := &syscall.Termios{}
	if err := ioctlTermios(f.Fd(), syscall.TIOCGETA, t); err != nil {
		return fmt.Errorf("读取串口 %s 参数: %w", s.Device, err)
	}
	speed, err := darwinSpeed(s.Baud)
	if err != nil {
		return fmt.Errorf("串口 %s: %w", s.Device, err)
	}

	// Input: no break or parity translation, no XON/XOFF.
	t.Iflag = 0
	// Output: no post-processing, so a 0x0a in an ASDU stays a 0x0a.
	t.Oflag = 0
	// Local: no echo, no signals from ^C, no canonical line editing.
	t.Lflag = 0
	t.Cflag = syscall.CREAD | syscall.CLOCAL | speed |
		darwinSize(s.DataBits) | darwinParity(s.Parity) | darwinStop(s.StopBits)
	t.Ispeed, t.Ospeed = speed, speed
	// Return from a read as soon as one octet is there; the bus does its own
	// framing and must never wait for a line terminator.
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0

	if err := ioctlTermios(f.Fd(), syscall.TIOCSETA, t); err != nil {
		return fmt.Errorf("设置串口 %s 参数: %w", s.Device, err)
	}
	return nil
}

// ioctlTermios runs one termios ioctl. The pointer is handed to the kernel for
// the duration of the call, which is why it is taken here and not by a caller.
func ioctlTermios(fd uintptr, req uintptr, t *syscall.Termios) error {
	//nolint:gosec // an ioctl argument must be the raw address of the struct
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t)))
	if errno != 0 {
		return errno
	}
	return nil
}

// darwinSpeed maps a baud rate onto the BSD speed code. An unsupported rate is
// refused: silently keeping the previous speed would make a line that answers
// at the wrong rate look like a protocol fault.
func darwinSpeed(baud int) (uint64, error) {
	switch baud {
	case 0, 1200:
		return uint64(syscall.B1200), nil
	case 2400:
		return uint64(syscall.B2400), nil
	case 4800:
		return uint64(syscall.B4800), nil
	case 9600:
		return uint64(syscall.B9600), nil
	case 19200:
		return uint64(syscall.B19200), nil
	case 38400:
		return uint64(syscall.B38400), nil
	case 57600:
		return uint64(syscall.B57600), nil
	case 115200:
		return uint64(syscall.B115200), nil
	default:
		return 0, fmt.Errorf("不支持的波特率 %d（1200–115200）", baud)
	}
}

// darwinSize maps a data-bit count onto CS5..CS8.
func darwinSize(bits int) uint64 {
	switch bits {
	case 5:
		return syscall.CS5
	case 6:
		return syscall.CS6
	case 7:
		return syscall.CS7
	default:
		return syscall.CS8
	}
}

// darwinParity maps a parity onto the parity bits.
func darwinParity(p LineParity) uint64 {
	switch p {
	case ParityEven:
		return syscall.PARENB
	case ParityOdd:
		return syscall.PARENB | syscall.PARODD
	default:
		return 0
	}
}

// darwinStop maps a stop-bit count onto the stop-bit flag.
func darwinStop(bits int) uint64 {
	if bits == 2 {
		return syscall.CSTOPB
	}
	return 0
}
