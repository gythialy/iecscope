package session

// A negative answer is the station saying it could not do what was asked: an
// unknown type, an unknown cause, another common address, or an address it has
// no object at. The ledger row already shows the cause; the window's log wants
// the same fact in one line an operator can search for, and the settings page
// shows the newest one. The spelling is the protocol's own English, like every
// other diagnostic in this package: COT and IOA are the words on the wire, not
// prose to translate.

import (
	"fmt"

	"github.com/gythialy/g60870/iec"
)

// ProtocolError names a refusal as one line, or reports false when the cause is
// not one. The four it knows are the four the standard reserves for "I do not
// know that":
//
//	44 unknown type identification
//	45 unknown cause of transmission
//	46 unknown common address
//	47 unknown information object address
func ProtocolError(c iec.Cause) (string, bool) {
	switch c.Reason {
	case iec.COTUnknownType:
		return fmt.Sprintf("COT %d undefined type", uint8(c.Reason)), true
	case iec.COTUnknownCause:
		return fmt.Sprintf("COT %d undefined cause", uint8(c.Reason)), true
	case iec.COTUnknownCommonAddress:
		return fmt.Sprintf("COT %d undefined common address", uint8(c.Reason)), true
	case iec.COTUnknownObjectAddress:
		return fmt.Sprintf("COT %d undefined IOA", uint8(c.Reason)), true
	}
	return "", false
}
