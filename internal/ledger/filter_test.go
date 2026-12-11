package ledger

import (
	"slices"
	"strings"
	"testing"

	"github.com/gythialy/g60870/iec"
)

// frame wraps an ASDU in the -104 APDU the wire carries, so the filter is tested
// on the bytes a row actually holds rather than on an ASDU in isolation — the
// APCI has to be taken off before capture can judge anything.
func frame(t *testing.T, a *iec.ASDU) []byte {
	t.Helper()
	asdu, err := a.Encode(iec.IEC104Fields())
	if err != nil {
		t.Fatalf("encode %s: %v", a.Type, err)
	}
	pdu := []byte{0x68, byte(len(asdu) + 4), 0x00, 0x00, 0x00, 0x00}
	return append(pdu, asdu...)
}

// samples are five decodable frames that differ in exactly the dimensions the
// filter bar names, plus one frame the decoder rejects. A test says which rows a
// filter keeps by sequence number, so a wrong row is a failing name rather than a
// count.
func samples(t *testing.T) []Row {
	t.Helper()
	frames := []struct {
		seq uint64
		a   *iec.ASDU
	}{
		{1, &iec.ASDU{
			Type: iec.MSPNA1, Cause: iec.Cause{Reason: iec.COTSpontaneous}, CA: 1,
			Objects: []iec.Object{&iec.SinglePoint{IOA: 5, Val: true}},
		}},
		{2, &iec.ASDU{
			Type: iec.CSCNA1, Cause: iec.Cause{Reason: iec.COTActivation}, CA: 1,
			Objects: []iec.Object{&iec.SingleCommand{IOA: 9, On: true}},
		}},
		{3, &iec.ASDU{
			Type: iec.CICNA1, Cause: iec.Cause{Reason: iec.COTActivation}, CA: 2,
			Objects: []iec.Object{&iec.Interrogation{IOA: 0, QOI: 20}},
		}},
		{4, &iec.ASDU{
			Type: iec.PMENA1, Cause: iec.Cause{Reason: iec.COTActivation}, CA: 2,
			Objects: []iec.Object{&iec.Parameter{IOA: 3, Kind: iec.KindNormalized, N: 100}},
		}},
		{5, &iec.ASDU{
			Type: iec.FFRNA1, Cause: iec.Cause{Reason: iec.COTFileTransfer}, CA: 3,
			Objects: []iec.Object{&iec.FileReady{IOA: 1, NOF: 1, LOF: 255, FRQ: 0x80}},
		}},
	}
	rows := make([]Row, 0, len(frames)+1)
	for _, f := range frames {
		rows = append(rows, Row{Seq: f.seq, Dir: Rx, Type: f.a.Type.String(), Raw: frame(t, f.a)})
	}
	// 6 is a frame the decoder cannot read: a -104 I frame whose ASDU is noise.
	rows = append(rows, Row{
		Seq: 6, Dir: Rx, Type: "解析失败",
		Raw: []byte{0x68, 0x0A, 0x00, 0x00, 0x02, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF},
	})
	return rows
}

// kept reports which of rows the filter lets through.
func kept(f Filter, rows []Row) []uint64 {
	var out []uint64
	for _, r := range rows {
		if f.Match(r) {
			out = append(out, r.Seq)
		}
	}
	return out
}

func eq(t *testing.T, what string, got, want []uint64) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s keeps %v, want %v", what, got, want)
	}
}

// TestFilterFieldAlone exercises each field on its own: one dimension must pick
// its rows without help from any other.
func TestFilterFieldAlone(t *testing.T) {
	rows := samples(t)
	cases := []struct {
		name string
		f    Filter
		want []uint64
	}{
		{"no filter", Filter{}, []uint64{1, 2, 3, 4, 5, 6}},
		{"CA 1", Filter{CA: []uint16{1}}, []uint64{1, 2, 6}},
		{"CA 3", Filter{CA: []uint16{3}}, []uint64{5, 6}},
		{"IOA 9", Filter{IOA: []uint32{9}}, []uint64{2, 6}},
		{"IOA 1", Filter{IOA: []uint32{1}}, []uint64{5, 6}},
		{"COT activation", Filter{COT: []iec.COT{iec.COTActivation}}, []uint64{2, 3, 4, 6}},
		{"COT file", Filter{COT: []iec.COT{iec.COTFileTransfer}}, []uint64{5, 6}},
		{"type", Filter{Types: []iec.TypeID{iec.MSPNA1}}, []uint64{1}},
		{"category monitor", Filter{Cats: []iec.Category{iec.CatMonitor}}, []uint64{1, 6}},
		{"category file", Filter{Cats: []iec.Category{iec.CatFile}}, []uint64{5, 6}},
		{"category system and parameter", Filter{Cats: []iec.Category{iec.CatSystem, iec.CatParameter}}, []uint64{3, 4, 6}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { eq(t, c.name, kept(c.f, rows), c.want) })
	}
}

// TestFilterFieldsCombine is the AND across fields: a value from two different
// fields must intersect, never add.
func TestFilterFieldsCombine(t *testing.T) {
	rows := samples(t)
	cases := []struct {
		name string
		f    Filter
		want []uint64
	}{
		{"CA and COT", Filter{CA: []uint16{2}, COT: []iec.COT{iec.COTActivation}}, []uint64{3, 4, 6}},
		{"CA and category", Filter{CA: []uint16{1}, Cats: []iec.Category{iec.CatControl}}, []uint64{2, 6}},
		{"CA IOA COT", Filter{CA: []uint16{1}, IOA: []uint32{5}, COT: []iec.COT{iec.COTSpontaneous}}, []uint64{1, 6}},
		// Naming a type rules out the frame that does not decode, so 6 is gone
		// from both of these where every field before it kept it.
		{"everything at once", Filter{
			CA: []uint16{1}, IOA: []uint32{9}, COT: []iec.COT{iec.COTActivation},
			Types: []iec.TypeID{iec.CSCNA1}, Cats: []iec.Category{iec.CatControl},
		}, []uint64{2}},
		{"no row satisfies both", Filter{CA: []uint16{1}, COT: []iec.COT{iec.COTFileTransfer}}, []uint64{6}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { eq(t, c.name, kept(c.f, rows), c.want) })
	}
}

// TestFilterSeveralValues is the OR inside a field: "1,2" means CA 1 or CA 2.
func TestFilterSeveralValues(t *testing.T) {
	rows := samples(t)
	cases := []struct {
		name string
		f    Filter
		want []uint64
	}{
		{"two causes", Filter{CA: []uint16{1, 3}}, []uint64{1, 2, 5, 6}},
		{"three causes", Filter{CA: []uint16{3, 2, 1}}, []uint64{1, 2, 3, 4, 5, 6}},
		{"two addresses", Filter{IOA: []uint32{5, 9}}, []uint64{1, 2, 6}},
		{"two types", Filter{Types: []iec.TypeID{iec.CSCNA1, iec.FFRNA1}}, []uint64{2, 5}},
		{"two causes of transmission", Filter{COT: []iec.COT{iec.COTSpontaneous, iec.COTFileTransfer}}, []uint64{1, 5, 6}},
		{"several values and a second field", Filter{CA: []uint16{1, 2}, Cats: []iec.Category{iec.CatMonitor}}, []uint64{1, 6}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { eq(t, c.name, kept(c.f, rows), c.want) })
	}
}

// TestFilterKeepsUndecodable is the acceptance rule that matters most: a frame
// the decoder rejected is the one an operator is hunting, so every field except
// an explicit type keeps it on screen.
func TestFilterKeepsUndecodable(t *testing.T) {
	undecodable := Row{Seq: 99, Dir: Rx, Raw: []byte{0x68, 0x09, 0x00, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}}
	last := func(f Filter) bool { return f.Match(undecodable) }

	keeps := []struct {
		name string
		f    Filter
	}{
		{"no filter", Filter{}},
		{"CA", Filter{CA: []uint16{42}}},
		{"IOA", Filter{IOA: []uint32{42}}},
		{"COT", Filter{COT: []iec.COT{iec.COTSpontaneous}}},
		{"category", Filter{Cats: []iec.Category{iec.CatMonitor}}},
	}
	for _, c := range keeps {
		if !last(c.f) {
			t.Errorf("%s hid an undecodable frame", c.name)
		}
	}

	// The exception: asking for a type is asking a question this frame cannot
	// answer, so it goes.
	byType := Filter{Types: []iec.TypeID{iec.MSPNA1}}
	if byType.Match(undecodable) {
		t.Error("an explicit type filter kept an undecodable frame")
	}
	// The same holds for a frame with no ASDU at all: an S frame names no type.
	sFrame := Row{Seq: 98, Raw: []byte{0x68, 0x04, 0x01, 0x00, 0x04, 0x00}}
	if byType.Match(sFrame) {
		t.Error("a type filter kept an S frame, which carries no type")
	}
	if !(Filter{COT: []iec.COT{iec.COTPeriodic}}).Match(sFrame) {
		t.Error("a COT filter hid an S frame, which no field can judge")
	}
}

// TestQueryCompiles covers the five fields together, the way the bar types them.
func TestQueryCompiles(t *testing.T) {
	q := Query{CA: "1, 2", IOA: "5", COT: "3，6", TypeID: "1, 0x03", Category: "监视, 控制"}
	f, err := q.Compile()
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if !slices.Equal(f.CA, []uint16{1, 2}) {
		t.Fatalf("CA = %v, want [1 2]", f.CA)
	}
	if !slices.Equal(f.IOA, []uint32{5}) {
		t.Fatalf("IOA = %v, want [5]", f.IOA)
	}
	if !slices.Equal(f.COT, []iec.COT{iec.COTSpontaneous, iec.COTActivation}) {
		t.Fatalf("COT = %v, want [3 6]", f.COT)
	}
	if !slices.Equal(f.Types, []iec.TypeID{iec.MSPNA1, iec.MDPNA1}) {
		t.Fatalf("Types = %v, want [M_SP_NA_1 M_DP_NA_1]", f.Types)
	}
	if !slices.Equal(f.Cats, []iec.Category{iec.CatMonitor, iec.CatControl}) {
		t.Fatalf("Categories = %v, want [monitor control]", f.Cats)
	}

	// The two words the acceptance does not spell out: 文件 and 其他.
	other, err := Query{Category: "文件,其他"}.Compile()
	if err != nil {
		t.Fatalf("compile categories: %v", err)
	}
	if !slices.Equal(other.Cats, []iec.Category{iec.CatFile, iec.CatPrivate, iec.CatReserved}) {
		t.Fatalf("Categories = %v, want file, private and reserved", other.Cats)
	}
}

// TestQueryBlankDoesNotConstrain: an empty bar is no filter at all.
func TestQueryBlankDoesNotConstrain(t *testing.T) {
	q := Query{CA: " ", IOA: "", COT: "\t", TypeID: "", Category: ","}
	if !q.Empty() {
		t.Fatalf("%+v should be empty", q)
	}
	f, err := q.Compile()
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if !f.Empty() {
		t.Fatalf("compiled %+v, want an empty filter", f)
	}
	for _, r := range samples(t) {
		if !f.Match(r) {
			t.Fatalf("an empty filter hid row %d", r.Seq)
		}
	}
}

// TestQueryRejectsMalformed: a field that does not parse is refused with the
// field named, so the bar can say which one and leave the list alone.
func TestQueryRejectsMalformed(t *testing.T) {
	cases := []struct {
		name, field string
		q           Query
	}{
		{"CA not a number", "CA", Query{CA: "abc"}},
		{"CA zero", "CA", Query{CA: "0"}},
		{"CA too large", "CA", Query{CA: "65536"}},
		{"CA negative", "CA", Query{CA: "-1"}},
		{"CA half a list", "CA", Query{CA: "1,x"}},
		{"IOA zero", "IOA", Query{IOA: "0"}},
		{"IOA beyond three octets", "IOA", Query{IOA: "16777216"}},
		{"COT zero", "COT", Query{COT: "0"}},
		{"COT beyond six bits", "COT", Query{COT: "64"}},
		{"type beyond a byte", "类型", Query{TypeID: "256"}},
		{"type not a number", "类型", Query{TypeID: "M_SP_NA_1"}},
		{"unknown category", "类别", Query{Category: "报警"}},
		{"half a category list", "类别", Query{Category: "监视,报警"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := c.q.Compile()
			if err == nil {
				t.Fatalf("%+v compiled, want an error", c.q)
			}
			if got := err.Error(); !strings.Contains(got, c.field) {
				t.Fatalf("error %q does not name the field %q", got, c.field)
			}
		})
	}
}

// TestFilterPathKeepsOneConnection: the connection filter is judged on the row,
// not the ASDU, so it keeps a frame the decoder rejected as long as it came
// through the named link. That is what the sidebar's 只看该连接的报文 means.
func TestFilterPathKeepsOneConnection(t *testing.T) {
	rows := samples(t)
	for i := range rows {
		if i%2 == 0 {
			rows[i].Path = "A"
		} else {
			rows[i].Path = "B"
		}
	}
	// The last row is the one the decoder rejects; it belongs to A on purpose.
	rows[len(rows)-1].Path = "A"

	f := Filter{Paths: []string{"A"}}
	var want []uint64
	for _, r := range rows {
		if r.Path == "A" {
			want = append(want, r.Seq)
		}
	}
	eq(t, "path A", kept(f, rows), want)

	if (Filter{Paths: []string{"A"}}).Empty() {
		t.Fatal("a path filter reports itself empty")
	}
	if !(Filter{Paths: []string{""}}).Match(rows[0]) {
		t.Fatal("a blank path string hid a row")
	}
}

// TestQueryPathCompiles: the sidebar writes the field, the dialog shows it, and
// the two values are an OR like every other list field.
func TestQueryPathCompiles(t *testing.T) {
	f, err := Query{Path: "A, B"}.Compile()
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if !slices.Equal(f.Paths, []string{"A", "B"}) {
		t.Fatalf("Paths = %v, want [A B]", f.Paths)
	}
	if !(Query{Path: "A"}).Empty() == false {
		t.Fatal("a query holding a path reports itself empty")
	}
}
