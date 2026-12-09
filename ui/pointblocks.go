package ui

// Grouping the points pane by type block (F5.1, S8.1).
//
// A station answers one ASDU per type block (F13.5), so a block is the unit the
// operator reads in: "M_SP_NA_1 1001–1010" is one answer, and a table that mixed
// the types into one list would hide which answer a row came from.
//
// The rows come from two places. On a master the session folded them from the
// frames; on a station they are the station's own table. Both carry a type and an
// address, which is all the grouping needs.

import (
	"cmp"
	"errors"
	"slices"

	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/dataset"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/objects"
)

// pointBlock is one type block as the pane draws it: a header row and its points.
type pointBlock struct {
	Type   iec.TypeID
	From   uint32
	To     uint32
	Points []objects.Entry
	// Unknown is true for the block holding addresses the imported table does
	// not describe. They are never dropped: a station that answers more than the
	// operator expected is the most interesting thing on the screen.
	Unknown bool
}

// String renders the header: the type and its range.
func (b pointBlock) String() string {
	if b.Unknown {
		return ""
	}
	return b.Type.String() + " " + rangeText(b.From, b.To)
}

// rangeText renders an address range, folding a single address.
func rangeText(from, to uint32) string {
	if from == to {
		return itoa(from)
	}
	return itoa(from) + "–" + itoa(to)
}

// itoa is strconv.FormatUint without the import in every caller.
func itoa(v uint32) string {
	if v == 0 {
		return "0"
	}
	var buf [10]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

// groupByBlock sorts rows into type blocks, each block's points ascending by
// address and the blocks ordered by type then range. Rows whose address the known
// table does not describe land in one trailing block, and the count is reported.
//
// known is the imported point table, or nil when the instance has none: with no
// table every address is unknown, which is what a master connected to an
// unconfigured station sees.
func groupByBlock(rows []objects.Entry, known []knownPoint) (blocks []pointBlock, unknown int) {
	if len(rows) == 0 {
		return nil, 0
	}

	// The known table answers "was this address described", by address and type:
	// the same address in two categories is two points.
	described := make(map[[2]uint32]bool, len(known))
	for _, k := range known {
		described[[2]uint32{uint32(k.Type), k.IOA}] = true
	}

	byType := make(map[iec.TypeID][]objects.Entry)
	var strays []objects.Entry
	for _, r := range rows {
		if len(known) > 0 && !described[[2]uint32{uint32(r.Type), r.IOA}] {
			strays = append(strays, r)
			continue
		}
		byType[r.Type] = append(byType[r.Type], r)
	}

	types := make([]iec.TypeID, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	slices.Sort(types)

	for _, t := range types {
		pts := byType[t]
		slices.SortFunc(pts, func(a, b objects.Entry) int { return cmp.Compare(a.IOA, b.IOA) })
		blocks = append(blocks, pointBlock{
			Type:   t,
			From:   pts[0].IOA,
			To:     pts[len(pts)-1].IOA,
			Points: pts,
		})
	}

	if len(strays) > 0 {
		slices.SortFunc(strays, func(a, b objects.Entry) int { return cmp.Compare(a.IOA, b.IOA) })
		blocks = append(blocks, pointBlock{
			Unknown: true,
			From:    strays[0].IOA,
			To:      strays[len(strays)-1].IOA,
			Points:  strays,
		})
		unknown = len(strays)
	}
	return blocks, unknown
}

// knownPoint is one row of the instance's imported table, reduced to what the
// grouping asks of it: its type and address.
type knownPoint struct {
	Type int
	IOA  uint32
	// Name is the point table's label for this address (F5.1: the panel's first
	// column is 名称). It is empty for an address the table does not describe.
	Name string
}

// knownPoints reads the open instance's imported table. An instance with no table
// answers nil, and every address it reports is then unknown.
func (a *App) knownPoints() []knownPoint {
	if a.openID.Peek() == "" {
		return nil
	}
	inst, err := a.instances.Get(a.openID.Peek())
	if err != nil {
		return nil
	}
	out := make([]knownPoint, 0, len(inst.Spec.Blocks))
	for _, b := range inst.Spec.Blocks {
		t := typeIDOf(b.Type)
		for _, p := range b.Points {
			out = append(out, knownPoint{Type: int(t), IOA: p.IOA, Name: p.Name})
		}
	}
	return out
}

// typeIDOf reads a type name back from the instance's table.
func typeIDOf(name string) iec.TypeID {
	for i := iec.MSPNA1; i <= 127; i++ {
		if i.String() == name {
			return i
		}
	}
	return iec.MSPNA1
}

// savePointTable writes what the session has seen into the library as a point
// table: a dataset with no rules (F5.5, S8.2).
//
// The name comes from the instance the frames arrived on, because that is what
// the operator called the device before any of this existed. A name already in the
// library is reported rather than silently overwritten: the save is a new
// observation of a device that may have changed, and replacing a table three
// machines were built from is not something to do on one press.
func (a *App) savePointTable(rows []objects.Entry) {
	name := i18n.T(a.language(), i18n.DatasetStationDefault)
	if inst, err := a.instances.Get(a.openID.Get()); err == nil && inst.Spec.Name != "" {
		name = inst.Spec.Name
	}
	observations := make([]dataset.Observation, 0, len(rows))
	for _, r := range rows {
		observations = append(observations, dataset.Observation{
			Type: dataset.TypeID(r.Type.String()), IOA: r.IOA,
			Value: r.Value, Quality: qualityByte(r.Quality),
		})
	}
	d, err := dataset.FromObservations(name, observations)
	if err != nil {
		a.notice = err.Error()
		return
	}
	if err := a.datasets.Save(d, false); err != nil {
		if errors.Is(err, dataset.ErrDuplicate) {
			a.notice = i18n.Tf(a.language(), i18n.DatasetErrExists, name)
			return
		}
		a.notice = err.Error()
		return
	}
	a.notice = i18n.Tf(a.language(), i18n.DatasetSaved, name)
}

// qualityByte packs the five quality flags into the byte a dataset stores, in the
// wire's bit order (OV 1, BL 2, SB 4, NT 8, IV 16).
func qualityByte(q iec.Quality) uint8 {
	var b uint8
	if q.OV {
		b |= 1
	}
	if q.BL {
		b |= 2
	}
	if q.SB {
		b |= 4
	}
	if q.NT {
		b |= 8
	}
	if q.IV {
		b |= 16
	}
	return b
}

// pointNames is the address → label map the points table draws in its 名称
// column, built from the open instance's table.
func (a *App) pointNames() map[[2]uint32]string {
	return namesFrom(a.knownPoints())
}

// namesFrom turns a point table into the lookup the 名称 column reads. Keyed by
// type and address, because the same IOA in two categories is two points (F5.1).
// An entry with no name is left out, so the caller draws the em dash rather than
// an empty cell.
func namesFrom(known []knownPoint) map[[2]uint32]string {
	if len(known) == 0 {
		return nil
	}
	out := make(map[[2]uint32]string, len(known))
	for _, k := range known {
		if k.Name != "" {
			out[[2]uint32{uint32(k.Type), k.IOA}] = k.Name
		}
	}
	return out
}
