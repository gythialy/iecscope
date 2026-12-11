package ledger

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"
)

// Filter narrows which rows the list shows. A field with no value does not
// constrain; every field that does must be satisfied (AND), and a field holding
// several values is satisfied by any one of them (OR).
//
// The matching rules are capture's: this type only turns a field's several
// accepted values into the several capture filters an OR needs, and hands the
// ASDU to capture.Filter.Match for everything else. One rule is this package's
// and is deliberate — a frame that does not decode stays visible under every
// field except an explicit type, because a telegram the decoder rejected is
// exactly the one an operator goes looking for.
type Filter struct {
	// CA, IOA and COT accept several values; capture holds one each, so a field
	// with n values becomes n capture filters and matches when one of them does.
	CA  []uint16
	IOA []uint32
	COT []iec.COT
	// Types and Cats are capture's own lists and go straight through.
	Types []iec.TypeID
	Cats  []iec.Category
	// Paths narrow the list to the connections a frame came through ("A", "B"
	// on a redundant session). It is matched on the row, not the ASDU, so a
	// frame with no decodable body is still attributable to its link.
	Paths []string
	// Fields is the ASDU header layout the filter decodes with, so it reads a
	// frame exactly as the session that recorded it did. Zero means the IEC 104
	// default.
	Fields iec.FieldLengths
}

// Empty reports whether the filter constrains nothing.
func (f Filter) Empty() bool {
	return len(f.CA) == 0 && len(f.IOA) == 0 && len(f.COT) == 0 &&
		len(f.Types) == 0 && len(f.Cats) == 0 && len(f.Paths) == 0
}

// Match reports whether r passes the filter. A nil or empty filter matches every
// row.
func (f Filter) Match(r Row) bool {
	c := f.compile()
	if c == nil {
		return true
	}
	return c.match(r)
}

// compiled is a Filter ready to match. The fields that hold one value each
// collapse into one capture.Filter — one decode per row — and a field that holds
// several values expands into one single-dimension capture.Filter per value,
// kept as one group so the values inside a field stay an OR.
type compiled struct {
	base   capture.Filter
	groups [][]capture.Filter
	// types records that the operator named a type, which is the one constraint
	// that can rule out a frame with no decodable ASDU.
	types bool
	// paths is the connection filter, matched on the row before the ASDU is
	// even looked at.
	paths  []string
	fields iec.FieldLengths
}

// compile prepares f for matching, or reports nil when it constrains nothing.
func (f Filter) compile() *compiled {
	ca := slices.DeleteFunc(slices.Clone(f.CA), isAnyCA)
	ioa := slices.DeleteFunc(slices.Clone(f.IOA), isAnyIOA)
	cot := slices.DeleteFunc(slices.Clone(f.COT), isAnyCOT)
	paths := slices.DeleteFunc(slices.Clone(f.Paths), func(v string) bool { return v == "" })
	if len(ca)+len(ioa)+len(cot)+len(f.Types)+len(f.Cats)+len(paths) == 0 {
		return nil
	}

	fl := f.Fields
	if fl == (iec.FieldLengths{}) {
		fl = iec.IEC104Fields()
	}
	c := &compiled{types: len(f.Types) > 0, paths: paths, fields: fl}
	c.base = capture.Filter{Types: f.Types, Categories: f.Cats, Fields: fl}
	if len(ca) == 1 {
		c.base.CA = ca[0]
	} else if len(ca) > 1 {
		c.groups = append(c.groups, spread(ca, func(v uint16) capture.Filter {
			return capture.Filter{CA: v, Fields: fl}
		}))
	}
	if len(ioa) == 1 {
		c.base.IOA = ioa[0]
	} else if len(ioa) > 1 {
		c.groups = append(c.groups, spread(ioa, func(v uint32) capture.Filter {
			return capture.Filter{IOA: v, Fields: fl}
		}))
	}
	if len(cot) == 1 {
		c.base.COT = cot[0]
	} else if len(cot) > 1 {
		c.groups = append(c.groups, spread(cot, func(v iec.COT) capture.Filter {
			return capture.Filter{COT: v, Fields: fl}
		}))
	}
	return c
}

// spread builds one capture.Filter per value of a field that accepts several.
func spread[T any](values []T, one func(T) capture.Filter) []capture.Filter {
	out := make([]capture.Filter, 0, len(values))
	for _, v := range values {
		out = append(out, one(v))
	}
	return out
}

// The zero value of each capture dimension means "any", so it cannot also name a
// value; compile drops it instead of turning it into a constraint of zero.
func isAnyCA(v uint16) bool   { return v == 0 }
func isAnyIOA(v uint32) bool  { return v == 0 }
func isAnyCOT(v iec.COT) bool { return v == 0 }

func (c *compiled) match(r Row) bool {
	// The connection is judged first: it belongs to the row, and a frame the
	// decoder cannot read still came through one link.
	if len(c.paths) > 0 && !slices.Contains(c.paths, r.Path) {
		return false
	}
	asdu, ok := asduOf(r.Raw)
	if !ok {
		// Nothing to judge: an S or U frame, a payload that is not -104, or one
		// cut short. Such a frame has no type either, so only an explicit type
		// filter can rule it out.
		return !c.types
	}
	if c.types {
		// capture keeps an undecodable frame through every filter. Under a type
		// filter that is wrong — the operator asked which type, and this frame
		// has none — so the decode below is what tells the two apart.
		if _, err := iec.Decode(asdu, c.fields); err != nil {
			return false
		}
	}
	if !c.base.Match(asdu) {
		return false
	}
	for _, group := range c.groups {
		if !anyMatch(group, asdu) {
			return false
		}
	}
	return true
}

// anyMatch is the OR inside one field.
func anyMatch(group []capture.Filter, asdu []byte) bool {
	for i := range group {
		if group[i].Match(asdu) {
			return true
		}
	}
	return false
}

// asduOf locates the ASDU inside a recorded -104 frame. capture.Filter matches
// ASDU octets, so the APCI has to come off first; the offset is the one
// capture's own trace renderer uses.
func asduOf(pdu []byte) ([]byte, bool) {
	if len(pdu) < 7 || pdu[0] != 0x68 || int(pdu[1])+2 != len(pdu) {
		return nil, false
	}
	// An I frame's first control octet is N(S)<<1, so its low bit is always
	// clear. Bit 0 set means an S or U frame, which carries no ASDU at all.
	if pdu[2]&0x01 != 0 {
		return nil, false
	}
	return pdu[6:], true
}

// Query is the text the filter bar holds: one string per field, exactly as
// typed. Compile turns it into a Filter.
type Query struct {
	CA       string
	IOA      string
	COT      string
	TypeID   string
	Category string
	// Path is the connection a frame came through, as the sidebar sets it.
	Path string
}

// Empty reports whether every field is blank. A field holding only separators is
// blank too: it names no value, so it constrains nothing.
func (q Query) Empty() bool {
	for _, field := range []string{q.CA, q.IOA, q.COT, q.TypeID, q.Category, q.Path} {
		if len(values(field)) > 0 {
			return false
		}
	}
	return true
}

// Compile parses the typed text. A blank field does not constrain; a field holds
// one value or a comma-separated list of them.
//
// Every value must be valid. A typo is refused rather than dropped silently: a
// filter that ignores half its input shows rows the operator did not ask for,
// which is worse than saying the filter does not apply.
func (q Query) Compile() (Filter, error) {
	var f Filter
	var err error
	if f.CA, err = numbers[uint16]("CA", q.CA, 1, 65535); err != nil {
		return Filter{}, err
	}
	if f.IOA, err = numbers[uint32]("IOA", q.IOA, 1, 0xFFFFFF); err != nil {
		return Filter{}, err
	}
	if f.COT, err = numbers[iec.COT]("COT", q.COT, 1, 63); err != nil {
		return Filter{}, err
	}
	if f.Types, err = numbers[iec.TypeID]("类型", q.TypeID, 0, 255); err != nil {
		return Filter{}, err
	}
	if f.Cats, err = categories(q.Category); err != nil {
		return Filter{}, err
	}
	f.Paths = values(q.Path)
	return f, nil
}

// separators splits a field. A field is typed by hand, so the separator a
// Chinese keyboard produces is accepted as readily as the ASCII one.
func separators(r rune) bool {
	return r == ',' || r == '，' || r == '、' || r == ';' || r == '；' || unicode.IsSpace(r)
}

// values splits one typed field into its values, dropping the blanks a trailing
// separator leaves behind.
func values(text string) []string {
	return strings.FieldsFunc(text, separators)
}

// numbers parses one field into a list of numbers within [lo, hi]. Base 0 is
// used so a type identifier can be typed as 0x2D, the form the detail view
// prints.
func numbers[T ~uint8 | ~uint16 | ~uint32](field, text string, lo, hi uint64) ([]T, error) {
	tokens := values(text)
	if len(tokens) == 0 {
		return nil, nil
	}
	out := make([]T, 0, len(tokens))
	for _, token := range tokens {
		n, err := strconv.ParseUint(token, 0, 32)
		if err != nil || n < lo || n > hi {
			return nil, fmt.Errorf("%s %q 不是 %d–%d 的整数", field, token, lo, hi)
		}
		out = append(out, T(n))
	}
	return out, nil
}

// categoryWords maps what the category field accepts to the protocol categories.
// The Chinese names are the ones the acceptance uses; the ASCII aliases exist
// because the type column prints ASCII mnemonics.
var categoryWords = map[string][]iec.Category{
	"监视":        {iec.CatMonitor},
	"控制":        {iec.CatControl},
	"系统":        {iec.CatSystem},
	"参数":        {iec.CatParameter},
	"文件":        {iec.CatFile},
	"其他":        {iec.CatPrivate, iec.CatReserved},
	"monitor":   {iec.CatMonitor},
	"control":   {iec.CatControl},
	"system":    {iec.CatSystem},
	"parameter": {iec.CatParameter},
	"file":      {iec.CatFile},
	"other":     {iec.CatPrivate, iec.CatReserved},
}

// categories translates the category field. A word that names no category is
// refused with the list of words that do.
func categories(text string) ([]iec.Category, error) {
	tokens := values(text)
	if len(tokens) == 0 {
		return nil, nil
	}
	out := make([]iec.Category, 0, len(tokens))
	for _, token := range tokens {
		word := strings.ToLower(token)
		got, ok := categoryWords[word]
		if !ok {
			return nil, fmt.Errorf("类别 %q 不在 监视/控制/系统/参数/文件/其他 之内", token)
		}
		out = append(out, got...)
	}
	return out, nil
}
