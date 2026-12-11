package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
)

// The field comparison behind F3.4: up to four frames side by side, a field row
// marked where the frames disagree.
//
// "The same path" needs a key, and a trace.Field has none: two frames both have
// a "type" at offset 1, and a repeating group has several "information element"
// rows. The key is (layer, name, occurrence), so the third row of one frame
// compares with the third of another rather than with the first.

// fieldInformationElement is the trace package's name for the byte that carries
// a point's value and, for a time-tagged type, its tag. Spelled here rather than
// imported because it is a string the decoder emits, not an exported constant.
const fieldInformationElement = "information element"

const (
	// compareLimit is how many columns compare at once. F3.4's non-happy path is
	// "a fifth window is refused with the limit stated", so the number is
	// spoken where the button is rather than silently enforced.
	compareLimit = 4
	// compareColW is one frame's column in the comparison.
	compareColW = 200
)

// fieldKey is one field's identity across frames.
type fieldKey struct {
	Layer trace.Layer
	Name  string
	// Nth is which occurrence of this name within the same layer: 0 for the
	// only one, 2 for the third of a repeating group.
	Nth int
}

// comparedField is one row of the comparison: the field's identity, each frame's
// value for it, and whether the frames that have it disagree.
type comparedField struct {
	Key    fieldKey
	Values []string
	// Present says which frames have this field at all: a shorter frame is not
	// a different value, it is an absent one, and the row draws an em dash.
	Present []bool
	Differ  bool
}

// compareFrames lines up several frames' fields into rows.
//
// The rows keep the first frame's order: the reading order of the frame the
// operator opened is the one they learned, and sorting by key would move every
// row the moment another frame became first.
func compareFrames(frames [][]trace.Field) []comparedField {
	if len(frames) == 0 {
		return nil
	}
	rows := make([]comparedField, 0, len(frames[0]))
	index := make(map[fieldKey]int, len(frames[0]))

	for _, f := range frames[0] {
		k := nextKey(index, f)
		index[k] = len(rows)
		row := comparedField{
			Key:     k,
			Values:  make([]string, len(frames)),
			Present: make([]bool, len(frames)),
		}
		row.Values[0], row.Present[0] = f.Value, true
		rows = append(rows, row)
	}

	// Each later frame fills its column, matching on the same key. A field the
	// first frame does not have is appended rather than dropped: the first
	// frame's order is what the operator learned, but a field only a later frame
	// has is still a thing the comparison can show.
	for i := 1; i < len(frames); i++ {
		occurrence := make(map[fieldKey]int)
		for _, f := range frames[i] {
			base := fieldKey{Layer: f.Layer, Name: f.Name}
			k := base
			k.Nth = occurrence[base]
			occurrence[base]++
			at, ok := index[k]
			if !ok {
				index[k] = len(rows)
				row := comparedField{
					Key:     k,
					Values:  make([]string, len(frames)),
					Present: make([]bool, len(frames)),
				}
				row.Values[i], row.Present[i] = f.Value, true
				rows = append(rows, row)
				continue
			}
			rows[at].Values[i], rows[at].Present[i] = f.Value, true
		}
	}

	// A row differs when the frames that have it do not all say the same thing.
	for i := range rows {
		first, have := "", false
		for j, present := range rows[i].Present {
			if !present {
				continue
			}
			if !have {
				first, have = rows[i].Values[j], true
				continue
			}
			if rows[i].Values[j] != first {
				rows[i].Differ = true
				break
			}
		}
	}
	return rows
}

// nextKey is the key a field takes when it is added to a fresh frame's rows: its
// base identity plus how many of that identity are already taken.
func nextKey(index map[fieldKey]int, f trace.Field) fieldKey {
	k := fieldKey{Layer: f.Layer, Name: f.Name}
	for {
		if _, taken := index[k]; !taken {
			return k
		}
		k.Nth++
	}
}

// compareRefusal is why another frame cannot be added, or "" when it can. The
// panel says it beside the button: a limit discovered by a press that does
// nothing is worse than a limit stated before it.
func compareRefusal(open int, l i18n.Lang) string {
	if open < compareLimit {
		return ""
	}
	return observableText(l, ObsCompareAtLimit, compareLimit)
}

// compareSummary is the count line above the comparison: how many frames, and
// how many fields they disagree about. A silently empty comparison reads as
// "identical" even when the frames are not.
func compareSummary(rows []comparedField, frames int, l i18n.Lang) string {
	differ := 0
	for _, r := range rows {
		if r.Differ {
			differ++
		}
	}
	if frames < 2 {
		return i18n.Tf(l, i18n.ComparePickOne, frames)
	}
	return i18n.Tf(l, i18n.CompareSummary, frames, len(rows), differ)
}

// compareCell is one frame's value in a comparison row, or the em dash when this
// frame has no such field.
func compareCell(row comparedField, frame int) string {
	if frame >= len(row.Present) || !row.Present[frame] {
		return "—"
	}
	return row.Values[frame]
}

// compareRowLabel is the row's visible name: the field's, marked with the
// occurrence when the frame repeats it, so "IOA" and "IOA#2" are two rows an
// operator can tell apart.
func compareRowLabel(k fieldKey) string {
	if k.Nth == 0 {
		return k.Name
	}
	return fmt.Sprintf("%s#%d", k.Name, k.Nth+1)
}

// containsSeq reports whether seq is already in the list.
// pinCompare adds one frame to the comparison, or drops it when it is already
// there.
//
// The limit counts the frame being read as one of the columns, which is what the
// panel shows: four columns total, so three may be pinned. Counting them
// separately let the UI say "one more fits" and then draw five.
func (a *App) pinCompare(seq uint64) {
	for i, s := range a.cmp {
		if s == seq {
			a.cmp = append(a.cmp[:i], a.cmp[i+1:]...)
			return
		}
	}
	if len(a.cmp) >= compareLimit-1 {
		return
	}
	a.cmp = append(a.cmp, seq)
}

// compareBody is the detail panel's body while frames are pinned: one column per
// frame, one row per field, and the rows that differ marked.
//
// The first column is the frame being read, then the pinned ones: the operator
// follows the frame in front of them, and the pinned set is what they compare it
// with.
func (a *App) compareBody(p palette, l i18n.Lang, rows []ledger.Row,
	current ledger.Row, currentFields []trace.Field,
) {
	bySeq := make(map[uint64]ledger.Row, len(rows))
	for _, r := range rows {
		bySeq[r.Seq] = r
	}

	seqs := []uint64{current.Seq}
	for _, s := range a.cmp {
		if s != current.Seq {
			seqs = append(seqs, s)
		}
	}
	frames := make([][]trace.Field, 0, len(seqs))
	labels := make([]string, 0, len(seqs))
	for _, seq := range seqs {
		if seq == current.Seq {
			frames = append(frames, currentFields)
			labels = append(labels, fmt.Sprintf("#%d", seq))
			continue
		}
		r, ok := bySeq[seq]
		if !ok {
			// A pinned frame the ledger no longer holds: its column is empty
			// rather than dropped, so the other columns keep their positions.
			frames = append(frames, nil)
			labels = append(labels, fmt.Sprintf("#%d ✕", seq))
			continue
		}
		f, _ := trace.Frame(r.Raw, a.link().Proto(), a.link().Fields())
		frames = append(frames, f)
		labels = append(labels, fmt.Sprintf("#%d", seq))
	}

	compared := compareFrames(frames)

	u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		// The count line: how many frames, how many fields, how many differ.
		u.Row().Style(s.Height(filterHeight), s.NoShrink(true), s.Width(s.Percent(100)),
			s.Background(p.Sunken), s.Padding(0, 14), s.Gap(10), s.Align(s.Center),
			s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).Children(func() {
			u.Text(i18n.T(l, i18n.CompareTitle)).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(compareSummary(compared, len(frames), l)).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted), s.SingleLine(true)).
				Label(observableText(l, ObsCompareSummary))
			u.Row().Style(s.Grow(1), s.Basis(0))
			b := btn(i18n.T(l, i18n.ActionClear)).Style(s.NoShrink(true))
			b.OnClick(func() { a.cmp = nil })
		})

		// The column headers: which frame each column is.
		u.Row().Style(s.Height(headerHeight), s.NoShrink(true),
			s.Width(s.Percent(100)), s.Background(p.Sunken), s.Padding(0, 8)).
			Children(func() {
				a.cell(p, i18n.T(l, i18n.ColElement), 150, true)
				for _, lb := range labels {
					a.cell(p, lb, compareColW, true)
				}
			})

		u.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			u.Column().Style(s.Width(s.Percent(100))).Children(func() {
				for _, r := range compared {
					a.compareRow(p, l, r, len(frames))
				}
			})
		})
	})
}

// compareRow is one field across the columns. A differing row is marked on the
// name and every value in it, so the mark is visible without reading across.
func (a *App) compareRow(p palette, l i18n.Lang, r comparedField, n int) {
	ink := p.Text
	nameInk := p.TextMuted
	bg := p.Panel
	if r.Differ {
		ink, nameInk, bg = p.Danger, p.Danger, p.ErrBG
	}
	u.Row().Style(s.Height(rowHeight), s.NoShrink(true), s.Width(s.Percent(100)),
		s.Background(bg), s.Padding(0, 8),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).Children(func() {
		name := u.Text(compareRowLabel(r.Key)).Style(s.Width(150), s.NoShrink(true), s.FontSize(typeLabel),
			s.TextColor(nameInk), s.SingleLine(true), s.Ellipsis("…"))
		// S15.2/S17.5 watch the information element be the only marked row when
		// the frames differ only in their time tag. The tag is not a field of
		// its own: g60870's trace reports it inside "information element", so
		// that is the row the id can honestly go on.
		//
		// Only while it differs: the observable's property is "marked", and an
		// id that was there on every comparison would answer yes for a row with
		// no mark on it.
		if r.Differ && r.Key.Name == fieldInformationElement {
			name.Label(observableText(l, ObsCompareTimeTag))
		}
		for i := range n {
			u.Text(compareCell(r, i)).Style(s.Width(compareColW), s.NoShrink(true), s.Font("monospace"),
				s.FontSize(typeData), s.TextColor(ink),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	})
}
