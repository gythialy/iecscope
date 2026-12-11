package ui

// S17 — a frame read down to its byte offset (F3.1–F3.5).
//
// The detail pane was one flat field list: every offset was there, but nothing
// folded, so "expand the ASDU header" and "expand one information object" had
// nothing to expand. The tree now groups the trace's own fields by layer and
// each node carries the contract's observable on the rows it unfolds — a header
// that is always drawn would answer "visible" for a node nobody opened.
//
// S17.4 is the ad-hoc dissector: the same trace, read off pasted hex instead of
// a ledger row, and nothing sent. S17.5 reuses S15's comparison: two frames that
// differ only in their CP56Time2a mark only the information-element row, and
// the time-tag observable rides that row only while it is marked.
//
// What a test can and cannot see: tt.Find reads labels and texts, so a control
// that shows is a control that is there. The mark's colour is not in the access
// tree; that the row differs at all is what the observable on it records.

import (
	"strings"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
)

// s17App is a window on the detail pane with the given raw frames in the
// ledger, the first one selected. The frames are real bytes, so the tree is the
// trace's own, not a fixture's idea of one.
func s17App(t *testing.T, frames ...[]byte) *App {
	t.Helper()
	a := panelApp()
	a.panel.Set(panelDetail)
	for i, raw := range frames {
		a.Rows.Append(ledger.Row{
			Seq: uint64(i + 1), At: time.Date(2026, 12, 10, 10, 24, 31+i, 0, time.UTC),
			Dir: ledger.Rx, Path: "1", Length: len(raw), Raw: raw,
		})
	}
	a.selSeq = 1
	return a
}

// s17TT mounts a and draws one frame.
func s17TT(a *App) *u.Tester {
	tt := u.NewTester(a.View, 1440, 900)
	tt.Frame()
	return tt
}

// obsVisible says whether the element carrying an observable id is on the
// frame. The ids ride labels, so Find is the question; the message is resolved
// through the same registry the view uses, so the test and the widget cannot
// spell the id differently.
func obsVisible(t *testing.T, tt *u.Tester, id string) bool {
	t.Helper()
	_, ok := tt.Find(observableText(i18n.Default, id))
	return ok
}

// countNamed counts the access nodes carrying name. It is how "exactly one row"
// is asked: Find answers whether any is there, not how many.
func countNamed(tt *u.Tester, name string) int {
	n := 0
	for _, ai := range tt.AccessAll() {
		if ai.Name == name {
			n++
		}
	}
	return n
}

// hasSubstr says whether one of the drawn texts contains want.
func hasSubstr(texts []string, want string) bool {
	for _, text := range texts {
		if strings.Contains(text, want) {
			return true
		}
	}
	return false
}

// TestFrameDetailLinkLayer is S17.1: opening a frame opens its link layer, and
// the layer is the trace's rows with their offsets, not a heading.
func TestFrameDetailLinkLayer(t *testing.T) {
	a := s17App(t, cscna1(5001))
	tt := s17TT(a)

	if !obsVisible(t, tt, ObsFrameDetailLinkLayer) {
		t.Fatalf("the link layer is not open on an opened frame:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}
	// The APCI rows themselves: a heading with nothing under it would pass the
	// observable and fail the point of the step.
	for _, want := range []string{"start", "length", "control"} {
		if !tt.HasText(want) {
			t.Errorf("the link layer draws no %q row:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestFrameDetailAsduHeader is S17.2: the ASDU header is folded until it is
// pressed, then its rows are there.
func TestFrameDetailAsduHeader(t *testing.T) {
	a := s17App(t, cscna1(5001))
	tt := s17TT(a)

	if obsVisible(t, tt, ObsFrameDetailAsduHeader) {
		t.Fatal("the ASDU header is open before it was expanded")
	}
	if err := tt.Click("ASDU"); err != nil {
		t.Fatalf("expand ASDU: %v", err)
	}
	tt.Frame()

	if !obsVisible(t, tt, ObsFrameDetailAsduHeader) {
		t.Fatalf("the ASDU header did not open on a press:\n%s",
			strings.Join(tt.Texts(), "\n"))
	}
	for _, want := range []string{"type", "count", "cause", "common address"} {
		if !tt.HasText(want) {
			t.Errorf("the ASDU header draws no %q row:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestFrameDetailObjectExpands is S17.3: an information object is folded until
// it is pressed, then its address and element rows are there.
func TestFrameDetailObjectExpands(t *testing.T) {
	a := s17App(t, cscna1(5001))
	tt := s17TT(a)

	if obsVisible(t, tt, ObsFrameDetailObject1) {
		t.Fatal("the first information object is open before it was expanded")
	}
	title := i18n.T(i18n.Default, i18n.ObjectsTitle) + " 5001"
	if err := tt.Click(title); err != nil {
		t.Fatalf("expand %q: %v", title, err)
	}
	tt.Frame()

	if !obsVisible(t, tt, ObsFrameDetailObject1) {
		t.Fatalf("the object did not open on a press:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	for _, want := range []string{"information object address", "information element"} {
		if !tt.HasText(want) {
			t.Errorf("the object draws no %q row:\n%s", want, strings.Join(tt.Texts(), "\n"))
		}
	}
}

// TestAdHocHexDissects is S17.4: pasting a frame's hex into the ad-hoc
// dissector draws the same layered tree, and sends nothing.
func TestAdHocHexDissects(t *testing.T) {
	raw := cscna1(5001)
	a := s17App(t, raw)
	tt := s17TT(a)

	// The dissector's field is the pane's only text input; it has no label of
	// its own because the tree below it carries the observable.
	var box u.Rect
	found := false
	for _, ai := range tt.AccessAll() {
		if ai.Role == u.RoleTextField {
			box, found = ai.Bounds, true
			break
		}
	}
	if !found {
		t.Fatalf("the detail pane has no hex field:\n%s", strings.Join(tt.Texts(), "\n"))
	}

	tt.ClickAt(box.Center())
	tt.Frame()
	tt.Type(spacedHex(raw))
	tt.Frame()

	if !obsVisible(t, tt, ObsHexInputTree) {
		t.Fatalf("pasting a frame's hex drew no tree:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// The same bytes read the same way: the link layer is in the pasted tree too.
	if !tt.HasText("start") || !tt.HasText("control") {
		t.Errorf("the pasted tree is missing its link rows:\n%s", strings.Join(tt.Texts(), "\n"))
	}
	// Nothing was sent: the ledger still holds only the fixture's frame.
	if got := a.Rows.Len(); got != 1 {
		t.Fatalf("the ad-hoc dissector appended %d frames, want 0", got-1)
	}
}

// mtf1 is one M_ME_TF_1 frame (type 36, COT 20, CA 1, IOA 2001, value 12.48,
// quality clean) whose CP56Time2a is tag. The length octet is computed, not
// written, so a changed tag cannot make the frame disagree with itself.
func mtf1(tag [7]byte) []byte {
	asdu := []byte{
		36, 0x01, 20, 0x00, 0x01, 0x00, // type, VSQ (SQ=0, one object), COT, originator, CA
		0xD1, 0x07, 0x00, // IOA 2001
		0x14, 0xAE, 0x47, 0x41, // value 12.48
		0x00, // quality: clean
	}
	asdu = append(asdu, tag[:]...)
	pdu := []byte{0x68, byte(len(asdu) + 4), 0x00, 0x00, 0x00, 0x00}
	return append(pdu, asdu...)
}

// TestCompareMarksOnlyDiff is S17.5: comparing a frame with one that differs
// only in its time tag marks only the time-tag row.
//
// The UI is driven, not poked: the first frame is pinned with 对比…, the next
// frame is chosen with 下一帧, and the comparison is what the pane draws. The
// time-tag observable is on the row only while the row differs, so counting it
// is counting the marks it stands for.
func TestCompareMarksOnlyDiff(t *testing.T) {
	first := mtf1([7]byte{0x19, 0x7B, 0x18, 0x0A, 0x41, 0x0C, 0x1A})
	second := mtf1([7]byte{0x1A, 0x7B, 0x18, 0x0A, 0x41, 0x0C, 0x1A})
	a := s17App(t, first, second)
	tt := s17TT(a)

	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionCompare)); err != nil {
		t.Fatalf("pin the first frame: %v", err)
	}
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionNext)); err != nil {
		t.Fatalf("move to the second frame: %v", err)
	}
	tt.Frame()

	name := observableText(i18n.Default, ObsCompareTimeTag)
	if got := countNamed(tt, name); got != 1 {
		t.Fatalf("%d rows carry %s, want exactly the one that differs:\n%s",
			got, name, strings.Join(tt.Texts(), "\n"))
	}
	// The summary counts the same one difference, so the line and the mark
	// cannot disagree.
	if !hasSubstr(tt.Texts(), "1 处不同") {
		t.Fatalf("the summary does not report one difference:\n%s", strings.Join(tt.Texts(), "\n"))
	}
}
