//go:build linux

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
	f, err := os.OpenFile(s.Device, os.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("打开串口 %s: %w", s.Device, err)
	}
	if err := setLine(f, s); err != nil {
		_ = f.Close()
		return nil, err
	}
	// The port was opened non-blocking so it could not hang on carrier detect;
	// the bus reads it blocking, one octet at a time.
	if err := syscall.SetNonblock(int(f.Fd()), false); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("串口 %s 切回阻塞模式: %w", s.Device, err)
	}
	return f, nil
}

// setLine writes one port's line parameters. The read is taken first so the
// bits this function does not own — hardware flow control, for one — keep the
// value the system already had.
func setLine(f *os.File, s SerialSettings) error {
	t := &syscall.Termios{}
	if err := ioctlTermios(f.Fd(), syscall.TCGETS, t); err != nil {
		return fmt.Errorf("读取串口 %s 参数: %w", s.Device, err)
	}
	speed, err := linuxSpeed(s.Baud)
	if err != nil {
		return fmt.Errorf("串口 %s: %w", s.Device, err)
	}

	t.Iflag = 0
	t.Oflag = 0
	t.Lflag = 0
	t.Cflag = syscall.CREAD | syscall.CLOCAL | speed |
		linuxSize(s.DataBits) | linuxParity(s.Parity) | linuxStop(s.StopBits)
	t.Ispeed, t.Ospeed = speed, speed
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0

	if err := ioctlTermios(f.Fd(), syscall.TCSETS, t); err != nil {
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

// linuxSpeed maps a baud rate onto the encoded speed. An unsupported rate is
// refused: silently keeping the previous speed would make a line that answers
// at the wrong rate look like a protocol fault.
func linuxSpeed(baud int) (uint32, error) {
	switch baud {
	case 0, 1200:
		return syscall.B1200, nil
	case 2400:
		return syscall.B2400, nil
	case 4800:
		return syscall.B4800, nil
	case 9600:
		return syscall.B9600, nil
	case 19200:
		return syscall.B19200, nil
	case 38400:
		return syscall.B38400, nil
	case 57600:
		return syscall.B57600, nil
	case 115200:
		return syscall.B115200, nil
	default:
		return 0, fmt.Errorf("不支持的波特率 %d（1200–115200）", baud)
	}
}

// linuxSize maps a data-bit count onto CS5..CS8.
func linuxSize(bits int) uint32 {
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

// linuxParity maps a parity onto the parity bits.
func linuxParity(p LineParity) uint32 {
	switch p {
	case ParityEven:
		return syscall.PARENB
	case ParityOdd:
		return syscall.PARENB | syscall.PARODD
	default:
		return 0
	}
}

// linuxStop maps a stop-bit count onto the stop-bit flag.
func linuxStop(bits int) uint32 {
	if bits == 2 {
		return syscall.CSTOPB
	}
	return 0
}
