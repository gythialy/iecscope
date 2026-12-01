package session

import (
	"testing"
	"time"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/profile"
)

// iFrame builds one C_SC_NA_1 I frame whose first control octet carries N(S).
func iFrame(ns byte) []byte {
	pdu := []byte{0x68, 0x0E, 0x00, 0x00, 0x00, 0x00}
	pdu[2] = ns << 1
	pdu = append(pdu, 0x2D, 0x01, 0x06, 0x00, 0x01, 0x00, 0x89, 0x13, 0x00, 0x01)
	return pdu
}

// TestEveryIFrameIsNamed is the guard for the APCI classification: an I frame's
// first control octet is N(S)<<1, so bit 0 says "I frame" and the low pair does
// not. Classifying on the pair leaves every second information frame unnamed,
// which the viewer draws as an empty line.
func TestEveryIFrameIsNamed(t *testing.T) {
	fl := profile.IEC104.Fields()
	for ns := range byte(8) {
		e := capture.Entry{Time: time.Now(), Dir: capture.DirIn, PDU: iFrame(ns)}
		r, a := row(e, fl)
		if r.Type != "C_SC_NA_1" {
			t.Fatalf("N(S)=%d: type = %q, want C_SC_NA_1", ns, r.Type)
		}
		if r.CA != "1" || r.IOA != "5001" {
			t.Fatalf("N(S)=%d: CA/IOA = %q/%q, want 1/5001", ns, r.CA, r.IOA)
		}
		if r.Cause == "" {
			t.Fatalf("N(S)=%d: cause is empty", ns)
		}
		if a == nil {
			t.Fatalf("N(S)=%d: no ASDU returned, so the object table would miss it", ns)
		}
	}
}

// TestUAndSFramesAreNamed covers the other two formats so the guard above cannot
// pass by naming every frame an information frame.
func TestUAndSFramesAreNamed(t *testing.T) {
	fl := profile.IEC104.Fields()

	u := capture.Entry{Time: time.Now(), Dir: capture.DirIn, PDU: []byte{0x68, 0x04, 0x0B, 0x00, 0x00, 0x00}}
	if r, a := row(u, fl); r.Type != "U · STARTDT con" || a != nil {
		t.Fatalf("U frame: type = %q, asdu = %v", r.Type, a)
	}

	s := capture.Entry{Time: time.Now(), Dir: capture.DirIn, PDU: []byte{0x68, 0x04, 0x01, 0x00, 0x04, 0x00}}
	r, a := row(s, fl)
	if r.Type != "S · 确认" || a != nil {
		t.Fatalf("S frame: type = %q, asdu = %v", r.Type, a)
	}
	if want := "N(R) 2"; r.Cause != want {
		t.Fatalf("S frame cause = %q, want %q", r.Cause, want)
	}
}

// TestUndecodableFrameKeepsItsBytes: a frame that does not decode still shows.
func TestUndecodableFrameKeepsItsBytes(t *testing.T) {
	fl := profile.IEC104.Fields()
	e := capture.Entry{Time: time.Now(), Dir: capture.DirIn, PDU: []byte{0x68, 0x02, 0x00}}
	r, a := row(e, fl)
	if a != nil {
		t.Fatal("short frame returned an ASDU")
	}
	if r.Type == "" || r.Summary == "" {
		t.Fatalf("short frame produced an empty row: %+v", r)
	}
}

// TestCommandSummaries keeps the one-line value rendering honest: an operator
// reads this column instead of opening the frame.
func TestCommandSummaries(t *testing.T) {
	cases := []struct {
		name string
		obj  iec.Object
		want string
	}{
		{"single on", &iec.SinglePoint{Val: true}, "合"},
		{"single off", &iec.SinglePoint{Val: false}, "分"},
		{"double on", &iec.DoublePoint{Val: 1}, "双点 · 通"},
		{"double off", &iec.DoublePoint{Val: 2}, "双点 · 断"},
		{"float", &iec.Float{Val: 12.48}, "12.48"},
		{"scaled", &iec.Scaled{Val: -1204}, "-1204"},
		{"counter", &iec.Counter{Count: 18402}, "18402"},
	}
	for _, c := range cases {
		got := summarize(&iec.ASDU{Type: iec.MSPNA1, Objects: []iec.Object{c.obj}})
		if got != c.want {
			t.Errorf("%s: summarize = %q, want %q", c.name, got, c.want)
		}
	}
}
