// F4.8: parameter read, write and activation. The typed value is converted
// before anything reaches the wire, so the unit half of this file pins the
// conversion and the loopback half proves the write survives the station and
// comes back unchanged.
package session_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/session"
)

// TestParseParameter pins the conversion of the three encodings, including the
// two forms a normalized parameter accepts.
func TestParseParameter(t *testing.T) {
	ok := []struct {
		kind iec.ValueKind
		text string
		want iec.ParameterValue
	}{
		{iec.KindNormalized, "0.5", iec.ParameterValue{Kind: iec.KindNormalized, N: 16384}},
		{iec.KindNormalized, "-1", iec.ParameterValue{Kind: iec.KindNormalized, N: -1}}, // an integer is a raw N
		{iec.KindNormalized, "-1.0", iec.ParameterValue{Kind: iec.KindNormalized, N: -32767}},
		{iec.KindNormalized, "16384", iec.ParameterValue{Kind: iec.KindNormalized, N: 16384}},
		{iec.KindScaled, "-7", iec.ParameterValue{Kind: iec.KindScaled, S: -7}},
		{iec.KindFloat, "21.5", iec.ParameterValue{Kind: iec.KindFloat, F: 21.5}},
	}
	for _, c := range ok {
		name := session.ParameterKindName(c.kind)
		got, err := session.ParseParameter(c.kind, c.text)
		if err != nil {
			t.Errorf("%s %q: %v", name, c.text, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s %q = %+v, want %+v", name, c.text, got, c.want)
		}
	}

	bad := []struct {
		kind iec.ValueKind
		text string
	}{
		{iec.KindNormalized, ""},
		{iec.KindNormalized, "1.5"},   // outside -1..1 as a fraction
		{iec.KindNormalized, "40000"}, // outside the raw range
		{iec.KindNormalized, "abc"},
		{iec.KindScaled, "40000"},
		{iec.KindScaled, "1.5"},
		{iec.KindFloat, "NaN"},
		{iec.KindFloat, ""},
		{iec.ValueKind(9), "1"},
	}
	for _, c := range bad {
		if _, err := session.ParseParameter(c.kind, c.text); err == nil {
			t.Errorf("%s %q was accepted, want a refusal", session.ParameterKindName(c.kind), c.text)
		}
	}

	// The rendered value of a decoded parameter is what the result line shows, and
	// it names the raw N beside the fraction for a normalized one.
	s, okFormatted := session.FormatParameter(&iec.Parameter{IOA: 1, Kind: iec.KindNormalized, N: 16384})
	if !okFormatted || s != "0.500 (N 16384)" {
		t.Errorf("normalized parameter renders as %q (%v)", s, okFormatted)
	}
	if _, okFormatted := session.FormatParameter(&iec.SinglePoint{IOA: 1}); okFormatted {
		t.Error("a single point was rendered as a parameter")
	}
}

// TestLoopbackParameters is the acceptance for F4.8: write each encoding, read it
// back through the station, activate it, and refuse what is not a parameter.
func TestLoopbackParameters(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	remote := startStation(t, ctx, counterPoints())
	h := newHarness()
	dial(t, ctx, h, remote.addr)
	remote.wait(t)

	const paramIOA uint32 = 1000
	set := []struct {
		kind iec.ValueKind
		text string
		want string
	}{
		{iec.KindFloat, "21.5", "21.5"},
		{iec.KindScaled, "-7", "-7"},
		{iec.KindNormalized, "0.5", "0.500 (N 16384)"},
	}
	for _, c := range set {
		name := session.ParameterKindName(c.kind)
		got, err := h.sess.ParameterCommand(ctx, session.ParameterSpec{
			Op: session.ParameterSet, IOA: paramIOA, Kind: c.kind, Text: c.text,
		})
		if err != nil {
			t.Fatalf("write %s %q: %v\n%s", name, c.text, err, h.report())
		}
		if got != c.want {
			t.Errorf("write %s %q reported %q, want %q", name, c.text, got, c.want)
		}

		// Write then read back: the station answers C_RD_NA_1 from the parameter it
		// stored, so a lost or mangled value shows up here.
		back, err := h.sess.ParameterCommand(ctx, session.ParameterSpec{
			Op: session.ParameterRead, IOA: paramIOA,
		})
		if err != nil {
			t.Fatalf("read %s back: %v\n%s", name, err, h.report())
		}
		if back != c.want {
			t.Fatalf("%s read back %q, want %q\n%s", name, back, c.want, h.report())
		}
	}

	// Activation of a parameter the station knows, and of one it does not.
	if _, err := h.sess.ParameterCommand(ctx, session.ParameterSpec{
		Op: session.ParameterActivate, IOA: paramIOA,
	}); err != nil {
		t.Fatalf("activate parameter %d: %v\n%s", paramIOA, err, h.report())
	}
	_, err := h.sess.ParameterCommand(ctx, session.ParameterSpec{
		Op: session.ParameterActivate, IOA: 9999,
	})
	if err == nil {
		t.Fatal("activation of an unknown parameter was accepted")
	}
	if !errors.Is(err, station.ErrRefused) {
		t.Fatalf("unknown activation = %v, want station.ErrRefused", err)
	}

	// A process-data object read through the parameter command is refused with the
	// reason the library gives, not with an empty answer.
	_, err = h.sess.ParameterCommand(ctx, session.ParameterSpec{Op: session.ParameterRead, IOA: 100})
	if err == nil {
		t.Fatal("reading a single point as a parameter was accepted")
	}
	if !errors.Is(err, station.ErrNotParameter) {
		t.Fatalf("non-parameter read = %v, want station.ErrNotParameter", err)
	}

	// Every attempt left a result line, so the pane can show what happened.
	for _, kind := range []string{"参数写", "参数读", "参数激活"} {
		if countResults(h.sess.Results(), kind) == 0 {
			t.Errorf("no %s result line was recorded:\n%v", kind, h.sess.Results())
		}
	}
	last := lastResult(h.sess.Results(), "参数读")
	if last.Out != session.Refused || !strings.Contains(last.Detail, "parameter") {
		t.Errorf("refused read recorded as %+v, want the library's reason", last)
	}

	// A malformed value never reaches the wire: the refusal is in place. Drain
	// first, or a row from the call before this one lands inside the window and
	// is read as a frame this call sent.
	h.drain()
	frames := txRows(h)
	if _, err := h.sess.ParameterCommand(ctx, session.ParameterSpec{
		Op: session.ParameterSet, IOA: paramIOA, Kind: iec.KindScaled, Text: "99999",
	}); err == nil {
		t.Fatal("an out-of-range scaled parameter was accepted")
	}
	if got := txRows(h); got != frames {
		t.Fatalf("an invalid parameter value sent %d frames", got-frames)
	}
}
