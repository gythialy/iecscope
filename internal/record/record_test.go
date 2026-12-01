package record

import (
	"os"
	"slices"
	"testing"

	"github.com/gythialy/g60870/capture"
	"github.com/gythialy/g60870/iec"

	"github.com/gythialy/iecscope/internal/ledger"
)

// meta is the header a recording of this app carries: the -104 profile and the
// field widths its payloads were decoded with.
func meta() capture.Metadata {
	return capture.Metadata{
		Proto:    "iec104",
		Profile:  "IEC 60870-5-104",
		LinkName: "127.0.0.1:2404",
		Fields:   iec.IEC104Fields(),
	}
}

// iFrame builds one -104 I frame carrying a, whose N(S) is ns.
func iFrame(t *testing.T, a *iec.ASDU, ns byte) []byte {
	t.Helper()
	asdu, err := a.Encode(iec.IEC104Fields())
	if err != nil {
		t.Fatalf("encode %s: %v", a.Type, err)
	}
	pdu := []byte{0x68, byte(len(asdu) + 4), ns << 1, 0x00, 0x00, 0x00}
	return append(pdu, asdu...)
}

// frames are four rows that differ in direction, in format and in length, so a
// recording that loses one, reorders two or flattens the direction shows up.
func frames(t *testing.T) []ledger.Row {
	t.Helper()
	return []ledger.Row{
		{Dir: ledger.Tx, Raw: []byte{0x68, 0x04, 0x07, 0x00, 0x00, 0x00}}, // STARTDT act
		{Dir: ledger.Rx, Raw: []byte{0x68, 0x04, 0x0B, 0x00, 0x00, 0x00}}, // STARTDT con
		{Dir: ledger.Tx, Raw: iFrame(t, &iec.ASDU{
			Type:    iec.CICNA1,
			Cause:   iec.Cause{Reason: iec.COTActivation},
			CA:      1,
			Objects: []iec.Object{&iec.Interrogation{IOA: 0, QOI: 20}},
		}, 0)},
		{Dir: ledger.Rx, Raw: iFrame(t, &iec.ASDU{
			Type:    iec.MSPNA1,
			Cause:   iec.Cause{Reason: iec.COTInterrogatedStation},
			CA:      1,
			Objects: []iec.Object{&iec.SinglePoint{IOA: 5001, Val: true}},
		}, 2)},
		{Dir: ledger.Rx, Raw: []byte{0x68, 0x04, 0x01, 0x00, 0x04, 0x00}}, // S frame
	}
}

// ledgerSink is the seam a live session fills: capture.Sink. A replay writes into
// it, so this stands in for the session's own tap and proves a replayed frame
// lands in the ledger the way a live one does.
type ledgerSink struct {
	rows *ledger.Buffer
	seen []capture.Entry
}

func newLedgerSink() *ledgerSink { return &ledgerSink{rows: ledger.New(64)} }

func (s *ledgerSink) Write(e capture.Entry) error {
	s.seen = append(s.seen, capture.Entry{Seq: e.Seq, Time: e.Time, Dir: e.Dir, PDU: slices.Clone(e.PDU)})
	s.rows.Append(ledger.Row{
		Seq: e.Seq, At: e.Time, Dir: dirOf(e.Dir), Length: len(e.PDU), Raw: slices.Clone(e.PDU),
	})
	return nil
}

func (s *ledgerSink) Close() error { return nil }

// dirOf is the inverse of the recorder's direction mapping.
func dirOf(d capture.Direction) ledger.Dir {
	if d == capture.DirOut {
		return ledger.Tx
	}
	return ledger.Rx
}

// TestRecordThenReplayKeepsCountAndOrder is the acceptance's round trip: what
// went in comes out, in the same order, with the same direction and the same
// bytes, and the frame count the recorder reported is the count that replays.
func TestRecordThenReplayKeepsCountAndOrder(t *testing.T) {
	rows := frames(t)
	rec, err := New(Options{Dir: t.TempDir(), Metadata: meta()})
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	for _, r := range rows {
		rec.RecordRow(r)
	}
	stats, err := rec.Stop()
	if err != nil {
		t.Fatalf("stop: %v", err)
	}
	if stats.Dropped != 0 || stats.Failed != 0 {
		t.Fatalf("dropped %d failed %d, want none", stats.Dropped, stats.Failed)
	}
	if want := uint64(len(rows)); stats.Frames != want {
		t.Fatalf("recorder wrote %d frames, want %d", stats.Frames, want)
	}
	if len(stats.Files) != 1 {
		t.Fatalf("%d record files, want 1: %v", len(stats.Files), stats.Files)
	}

	played := replay(t, stats.Files[0], 0)
	if played.Frames != uint64(len(rows)) {
		t.Fatalf("replayed %d frames, the recorder wrote %d", played.Frames, len(rows))
	}
	if played.Truncated || played.Warning != "" {
		t.Fatalf("a complete recording warned: %+v", played)
	}

	sink := played.sink
	if len(sink.seen) != len(rows) {
		t.Fatalf("sink saw %d frames, want %d", len(sink.seen), len(rows))
	}
	for i, want := range rows {
		got := sink.seen[i]
		if !slices.Equal(got.PDU, want.Raw) {
			t.Fatalf("frame %d is % x, want % x", i, got.PDU, want.Raw)
		}
		if d := dirOf(got.Dir); d != want.Dir {
			t.Fatalf("frame %d direction is %s, want %s", i, d, want.Dir)
		}
		if got.Seq != uint64(i+1) {
			t.Fatalf("frame %d has sequence %d, want %d", i, got.Seq, i+1)
		}
	}

	// The same frames reached the ledger, in order: a replay is not a side
	// channel, it is the path a live frame takes.
	got := sink.rows.Snapshot()
	if len(got) != len(rows) {
		t.Fatalf("ledger holds %d rows, want %d", len(got), len(rows))
	}
	for i, r := range got {
		if !slices.Equal(r.Raw, rows[i].Raw) {
			t.Fatalf("ledger row %d is % x, want % x", i, r.Raw, rows[i].Raw)
		}
	}
}

// TestReplayReportsATruncatedTail: a file cut off mid-record replays up to its
// last complete frame and says so. It is the file a crash leaves behind, and it
// must not take the window with it.
func TestReplayReportsATruncatedTail(t *testing.T) {
	rows := frames(t)
	rec, err := New(Options{Dir: t.TempDir(), Metadata: meta()})
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	for _, r := range rows {
		rec.RecordRow(r)
	}
	stats, err := rec.Stop()
	if err != nil {
		t.Fatalf("stop: %v", err)
	}

	path := stats.Files[0]
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	// Cut five octets off the last record: short enough to leave its CRC unread,
	// long enough to keep every record before it whole.
	if err := os.Truncate(path, info.Size()-5); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	played := replay(t, path, 0)
	if !played.Truncated {
		t.Fatalf("a file cut short was not reported as truncated: %+v", played)
	}
	if played.Warning == "" {
		t.Fatal("a truncated tail was reported without a reason")
	}
	if want := uint64(len(rows) - 1); played.Frames != want {
		t.Fatalf("replayed %d frames, want the %d complete ones", played.Frames, want)
	}
	if got := played.sink.rows.Len(); uint64(got) != played.Frames {
		t.Fatalf("ledger holds %d rows, the replay reported %d", got, played.Frames)
	}
}

// TestReplayADirectory: a recording that rotated is replayed as a whole, in the
// order the files were written.
func TestReplayADirectory(t *testing.T) {
	rows := frames(t)
	// MaxBytes small enough that every record starts a new file.
	rec, err := New(Options{Dir: t.TempDir(), Metadata: meta(), MaxBytes: 40})
	if err != nil {
		t.Fatalf("new recorder: %v", err)
	}
	for _, r := range rows {
		rec.RecordRow(r)
	}
	stats, err := rec.Stop()
	if err != nil {
		t.Fatalf("stop: %v", err)
	}
	if len(stats.Files) < 2 {
		t.Fatalf("%d record files, want a rotated recording", len(stats.Files))
	}

	played := replay(t, stats.Dir, 0)
	if played.Frames != uint64(len(rows)) {
		t.Fatalf("replayed %d frames over %d files, want %d", played.Frames, len(stats.Files), len(rows))
	}
	for i, want := range rows {
		if got := played.sink.seen[i].PDU; !slices.Equal(got, want.Raw) {
			t.Fatalf("frame %d is % x, want % x", i, got, want.Raw)
		}
	}
}

// playedRecording is the replay result plus the sink it filled.
type playedRecording struct {
	Played
	sink *ledgerSink
}

// replay plays path at speed and returns what the sink received.
func replay(t *testing.T, path string, speed float64) playedRecording {
	t.Helper()
	p, err := Open(PlayOptions{Path: path, Speed: speed})
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() {
		if err := p.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}
	}()
	sink := newLedgerSink()
	finished, err := p.Run(t.Context(), sink)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return playedRecording{Played: finished, sink: sink}
}

// TestRecordingRefusesAnEmptyDirectory and the rest of the option checks: a
// recording that cannot say where it goes must fail at the button, not after the
// first frame.
func TestRecordingRefusesAnEmptyDirectory(t *testing.T) {
	if _, err := New(Options{Metadata: meta()}); err == nil {
		t.Fatal("a recording with no directory started")
	}
	if _, err := Open(PlayOptions{Path: "  "}); err == nil {
		t.Fatal("a replay with no path opened")
	}
	if _, err := Open(PlayOptions{Path: "/nonexistent/iecscope/none.cap"}); err == nil {
		t.Fatal("a replay of a missing file opened")
	}
}

// TestParseSpeed keeps the speed field honest: empty is one, a number is a
// factor, and anything that would stop a replay dead is refused.
func TestParseSpeed(t *testing.T) {
	cases := []struct {
		text string
		want float64
		bad  bool
	}{
		{text: "", want: 1},
		{text: "1", want: 1},
		{text: "2.5", want: 2.5},
		{text: " 0.25 ", want: 0.25},
		{text: "0", bad: true},
		{text: "-1", bad: true},
		{text: "fast", bad: true},
	}
	for _, c := range cases {
		got, err := ParseSpeed(c.text)
		if c.bad {
			if err == nil {
				t.Errorf("ParseSpeed(%q) = %v, want an error", c.text, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseSpeed(%q): %v", c.text, err)
			continue
		}
		if got != c.want {
			t.Errorf("ParseSpeed(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}
