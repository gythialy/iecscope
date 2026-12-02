package mcp

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/trace"

	"github.com/gythialy/iecscope/internal/ledger"
)

// Limits on one read. A page has to be small enough for a model to hold and
// large enough that paging is not the whole conversation.
const (
	defaultLedgerLimit = 50
	maxLedgerLimit     = 200
)

// rowData is one ledger line as a caller reads it.
type rowData struct {
	Seq     uint64    `json:"seq"`
	At      time.Time `json:"at"`
	Dir     string    `json:"dir"`
	Path    string    `json:"path,omitempty"`
	Type    string    `json:"type"`
	Cause   string    `json:"cot"`
	CA      string    `json:"ca"`
	IOA     string    `json:"ioa"`
	Length  int       `json:"length"`
	Summary string    `json:"summary"`
	Hex     string    `json:"hex"`
}

// fieldData is one decoded field with its position inside the frame.
type fieldData struct {
	Layer  string `json:"layer"`
	Name   string `json:"name"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
	Hex    string `json:"hex"`
	Value  string `json:"value"`
}

type ledgerPage struct {
	Rows    []rowData `json:"rows"`
	Next    uint64    `json:"next"`
	Limit   int       `json:"limit"`
	Matched int       `json:"matched"`
	More    bool      `json:"more"`
	Dropped uint64    `json:"dropped"`
	Ceiling int       `json:"ceiling"`
}

const ledgerSchema = `{
  "type": "object",
  "properties": {
    "since": {"type": "integer", "minimum": 0, "description": "return rows with a seq greater than this; 0 reads from the oldest retained row"},
    "limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "rows per page; default 50, capped at 200"},
    "dir": {"type": "string", "enum": ["tx", "rx"]},
    "ca": {"type": "integer"},
    "ioa": {"type": "integer"},
    "cot": {"type": "integer", "description": "cause of transmission as a number"},
    "type": {"type": "integer", "description": "type identification as a number"}
  },
  "additionalProperties": false
}`

const frameSchema = `{
  "type": "object",
  "properties": {
    "seq": {"type": "integer", "minimum": 1, "description": "the ledger sequence number the ledger tool reported"}
  },
  "required": ["seq"],
  "additionalProperties": false
}`

const noArgumentsSchema = `{
  "type": "object",
  "properties": {},
  "additionalProperties": false
}`

const resultsSchema = `{
  "type": "object",
  "properties": {
    "since": {"type": "integer", "minimum": 0, "description": "index of the last result already seen; 0 returns from the oldest retained one"}
  },
  "additionalProperties": false
}`

type ledgerArgs struct {
	Since *uint64 `json:"since"`
	Limit *int    `json:"limit"`
	Dir   *string `json:"dir"`
	CA    *uint32 `json:"ca"`
	IOA   *uint32 `json:"ioa"`
	COT   *int    `json:"cot"`
	Type  *int    `json:"type"`
}

type frameArgs struct {
	Seq uint64 `json:"seq"`
}

type resultsArgs struct {
	Since *int `json:"since"`
}

type objectRow struct {
	CA      uint16    `json:"ca"`
	IOA     uint32    `json:"ioa"`
	Type    string    `json:"type"`
	Value   string    `json:"value"`
	Quality []string  `json:"quality"`
	Time    time.Time `json:"time"`
	COT     string    `json:"cot"`
	Updates int       `json:"updates"`
}

type counterRow struct {
	IOA      uint32    `json:"ioa"`
	Count    int32     `json:"count"`
	Frozen   bool      `json:"frozen"`
	Sequence int       `json:"sequence"`
	Carry    bool      `json:"carry"`
	Adjusted bool      `json:"adjusted"`
	Invalid  bool      `json:"invalid"`
	Type     string    `json:"type"`
	COT      string    `json:"cot"`
	At       time.Time `json:"at"`
	Updates  int       `json:"updates"`
}

type resultRow struct {
	Index   int       `json:"index"`
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Target  string    `json:"target"`
	Outcome string    `json:"outcome"`
	Detail  string    `json:"detail"`
	TookMS  float64   `json:"took_ms"`
}

func (a *App) readTools() []tool {
	return []tool{
		{
			name: "ledger",
			description: "Page the telegram ledger by sequence number. Each row carries the header fields, the " +
				"summary and the raw bytes. Bounded: 50 rows by default, 200 at most.",
			schema:      ledgerSchema,
			annotations: readOnly(),
			run:         a.ledgerPage,
		},
		{
			name: "frame",
			description: "Decode one ledger row into layered fields: every field carries its offset, length, bytes " +
				"and meaning, and the offsets sum to the frame length.",
			schema:      frameSchema,
			annotations: readOnly(),
			run:         a.frame,
		},
		{
			name: "objects",
			description: "The latest value table: one row per information object address, with the quality bits " +
				"separately, the time tag and how many updates it took.",
			schema:      noArgumentsSchema,
			annotations: readOnly(),
			run:         a.objects,
		},
		{
			name:        "counters",
			description: "The counter table folded from every counter interrogation this session received.",
			schema:      noArgumentsSchema,
			annotations: readOnly(),
			run:         a.counters,
		},
		{
			name: "results",
			description: "The command history: one line per command, with its outcome and duration. " +
				"An index cursor pages it.",
			schema:      resultsSchema,
			annotations: readOnly(),
			run:         a.results,
		},
	}
}

func (a *App) ledgerPage(_ context.Context, raw json.RawMessage) Envelope {
	var args ledgerArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	limit := defaultLedgerLimit
	if args.Limit != nil && *args.Limit > 0 {
		limit = min(*args.Limit, maxLedgerLimit)
	}
	var since uint64
	if args.Since != nil {
		since = *args.Since
	}
	if args.Dir != nil {
		d := strings.ToLower(*args.Dir)
		if d != "tx" && d != "rx" {
			return fail(usageField("dir", "expected tx or rx"))
		}
	}

	rows := a.rows.Snapshot()
	page := ledgerPage{
		Rows:    make([]rowData, 0, limit),
		Limit:   limit,
		Next:    since,
		Dropped: a.rows.Dropped(),
		Ceiling: a.ceiling,
	}
	for _, r := range rows {
		if r.Seq <= since || !matchesRow(r, &args) {
			continue
		}
		page.Matched++
		if len(page.Rows) == limit {
			page.More = true
			continue
		}
		page.Rows = append(page.Rows, rowOf(r))
	}
	if n := len(page.Rows); n > 0 {
		page.Next = page.Rows[n-1].Seq
	}
	return ok(page)
}

// matchesRow applies the header filters with the row's own strings. Re-decoding
// every retained frame to test a filter would cost more than the page it
// returns, and the row already carries the fields the filter names.
func matchesRow(r ledger.Row, args *ledgerArgs) bool {
	if args.Dir != nil && !strings.EqualFold(*args.Dir, r.Dir.String()) {
		return false
	}
	if args.CA != nil && r.CA != strconv.FormatUint(uint64(*args.CA), 10) {
		return false
	}
	if args.IOA != nil && r.IOA != strconv.FormatUint(uint64(*args.IOA), 10) {
		return false
	}
	if args.COT != nil {
		if *args.COT < 0 || *args.COT > 255 || r.Cause != causeName(*args.COT) {
			return false
		}
	}
	if args.Type != nil {
		if *args.Type < 0 || *args.Type > 255 || r.Type != typeName(*args.Type) {
			return false
		}
	}
	return true
}

func (a *App) frame(_ context.Context, raw json.RawMessage) Envelope {
	var args frameArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	if args.Seq == 0 {
		return fail(usageField("seq", "expected a ledger sequence number above 0"))
	}
	data, e := a.frameData(args.Seq)
	if e != nil {
		return fail(e)
	}
	return ok(data)
}

// frameData is the decode one frame or one resource hands back.
func (a *App) frameData(seq uint64) (any, *Error) {
	rows := a.rows.Snapshot()
	for _, r := range rows {
		if r.Seq != seq {
			continue
		}
		fields, err := trace.Frame(r.Raw, a.sess.Proto(), a.sess.Fields())
		out := make([]fieldData, 0, len(fields))
		coverage := 0
		for _, f := range fields {
			out = append(out, fieldData{
				Layer:  string(f.Layer),
				Name:   f.Name,
				Offset: f.Offset,
				Length: f.Length,
				Hex:    strings.ToUpper(hex.EncodeToString(f.Raw)),
				Value:  f.Value,
			})
			coverage += f.Length
		}
		if err != nil && len(fields) == 0 {
			return nil, &Error{
				Code:      CodeInvalidArgument,
				Layer:     LayerApplication,
				Message:   "the frame cannot be decoded at all",
				Retriable: false,
				Details:   map[string]any{"seq": seq},
			}
		}
		answer := struct {
			rowData
			Fields   []fieldData `json:"fields"`
			Coverage int         `json:"coverage"`
			Decode   string      `json:"decode_error,omitempty"`
		}{rowData: rowOf(r), Fields: out, Coverage: coverage}
		if err != nil {
			answer.Decode = err.Error()
		}
		return answer, nil
	}

	// Not retained: either the ceiling dropped it or it never existed. The two
	// are different repairs, so they are different codes.
	if len(rows) > 0 && seq < rows[0].Seq {
		return nil, &Error{
			Code:      CodeEvicted,
			Layer:     LayerApplication,
			Message:   "the ledger ceiling has already dropped this sequence",
			Retriable: false,
			Details: map[string]any{
				"seq":    seq,
				"oldest": rows[0].Seq,
				"newest": rows[len(rows)-1].Seq,
			},
		}
	}
	return nil, &Error{
		Code:      CodeInvalidArgument,
		Layer:     LayerUsage,
		Message:   fmt.Sprintf("no ledger row with seq %d yet", seq),
		Retriable: false,
		Details:   map[string]any{"seq": seq},
	}
}

func (a *App) objects(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	entries := a.sess.Objects().Snapshot()
	rows := make([]objectRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, objectRow{
			CA:      e.CA,
			IOA:     e.IOA,
			Type:    e.Type.String(),
			Value:   e.Value,
			Quality: qualityBits(e.Quality),
			Time:    e.Time,
			COT:     e.COT.String(),
			Updates: e.Updates,
		})
	}
	return ok(struct {
		Rows  int         `json:"rows"`
		Items []objectRow `json:"items"`
	}{Rows: len(rows), Items: rows})
}

func (a *App) counters(_ context.Context, raw json.RawMessage) Envelope {
	var args emptyArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	readings := a.sess.Counters()
	rows := make([]counterRow, 0, len(readings))
	for _, r := range readings {
		rows = append(rows, counterRow{
			IOA: r.IOA, Count: r.Count, Frozen: r.Frozen, Sequence: int(r.Seq),
			Carry: r.Carry, Adjusted: r.Adjusted, Invalid: r.Invalid,
			Type: r.Type.String(), COT: r.COT.String(), At: r.At, Updates: r.Updates,
		})
	}
	return ok(struct {
		Rows  int          `json:"rows"`
		Items []counterRow `json:"items"`
	}{Rows: len(rows), Items: rows})
}

func (a *App) results(_ context.Context, raw json.RawMessage) Envelope {
	var args resultsArgs
	if e := decode(raw, &args); e != nil {
		return fail(e)
	}
	since := 0
	if args.Since != nil {
		since = *args.Since
	}
	if since < 0 {
		return fail(usageField("since", "expected an index at or above 0"))
	}
	all := a.sess.Results()
	rows := make([]resultRow, 0, len(all))
	next := since
	for i, r := range all {
		index := i + 1
		if index <= since {
			continue
		}
		rows = append(rows, resultRow{
			Index: index, At: r.At, Kind: r.Kind, Target: r.Target,
			Outcome: outcomeName(r.Out), Detail: r.Detail, TookMS: durationMillis(r.Took),
		})
		next = index
	}
	return ok(struct {
		Rows  int         `json:"rows"`
		Next  int         `json:"next"`
		Items []resultRow `json:"items"`
	}{Rows: len(rows), Next: next, Items: rows})
}

// rowOf renders one ledger row.
func rowOf(r ledger.Row) rowData {
	return rowData{
		Seq:     r.Seq,
		At:      r.At,
		Dir:     r.Dir.String(),
		Path:    r.Path,
		Type:    r.Type,
		Cause:   r.Cause,
		CA:      r.CA,
		IOA:     r.IOA,
		Length:  r.Length,
		Summary: r.Summary,
		Hex:     strings.ToUpper(hex.EncodeToString(r.Raw)),
	}
}

// typeName and causeName are the spellings the ledger uses, so a filter and a
// row compare the same bytes.
func typeName(v int) string { return iec.TypeID(v).String() }

func causeName(v int) string { return (iec.Cause{Reason: iec.COT(v)}).String() }

// qualityBits renders the set quality flags by their standard names, so a
// caller does not have to know which bit of a byte each one is.
func qualityBits(q iec.Quality) []string {
	out := make([]string, 0, 5)
	for _, f := range []struct {
		name string
		set  bool
	}{{"OV", q.OV}, {"BL", q.BL}, {"SB", q.SB}, {"NT", q.NT}, {"IV", q.IV}} {
		if f.set {
			out = append(out, f.name)
		}
	}
	return out
}

// outcomeName is the English spelling of a command outcome.
func outcomeName(o interface{ String() string }) string {
	switch o.String() {
	case "成功":
		return "succeeded"
	case "否定":
		return "refused"
	case "超时":
		return "timed_out"
	default:
		return "not_sent"
	}
}

// durationMillis renders a duration the way a JSON reader compares it.
func durationMillis(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
