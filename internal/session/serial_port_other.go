//go:build !darwin && !linux

package session

import (
	"errors"
	"fmt"
	"os"
)

// ErrNoSerialPort reports a platform where the app cannot configure a serial
// device node. It is a named error rather than a silent fallback so the connect
// panel can say the carrier is unavailable here instead of failing at the first
// frame.
var ErrNoSerialPort = errors.New("此平台不支持串口传输")

// openPort refuses on a platform without a terminal driver this app can
// configure. The FT1.2 procedures themselves are portable; only the port is
// not.
func openPort(s SerialSettings) (*os.File, error) {
	if s.Device == "" {
		return nil, fmt.Errorf("串口设备不能为空")
	}
	return nil, fmt.Errorf("%w: %s", ErrNoSerialPort, s.Device)
}
