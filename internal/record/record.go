// Package record writes the frames the ledger carries into a g60870 capture
// file and plays one back into the same ledger.
//
// The file format, the writer, the non-blocking ring and the reader are
// g60870's capture package; this package only decides when a recording starts,
// where it goes and how a replay paces itself. Nothing here opens a connection,
// so a recording can be read again on a machine that never saw the outstation.
package record

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gythialy/g60870/capture"

	"github.com/gythialy/iecscope/internal/ledger"
)

// DefaultPrefix names the files a recording writes.
const DefaultPrefix = "rec"

// Options configures a Recorder.
type Options struct {
	// Dir is the base directory. Each recording gets a fresh sub-directory of
	// it, so two recordings never share a file name and the path reported on
	// stop names exactly one of them.
	Dir string
	// Prefix names the files inside that directory. Empty means DefaultPrefix.
	Prefix string
	// Metadata is written into the file header: what was recorded, on which
	// link and with which field widths. The header is what makes a recording
	// readable without outside knowledge.
	Metadata capture.Metadata
	// MaxBytes rotates the file once a record would push it past this size; a
	// record is never split across files. Zero keeps one file.
	MaxBytes int64
	// Capacity is the recorder's ring size in frames; zero means capture's
	// default. It bounds the memory a burst costs before frames start being
	// counted as dropped.
	Capacity int
}

// Stats is what a finished recording reports.
type Stats struct {
	// Dir is the directory the recording went into.
	Dir string
	// Files are the record files it wrote, oldest first.
	Files []string
	// Frames is how many frames the file accepted: the row count the window
	// reports at stop is the count in the file.
	Frames uint64
	// Dropped is how many frames were lost before they reached the sink because
	// the disk could not keep up.
	Dropped uint64
	// Failed is how many frames the sink refused, for example when the disk
	// filled up.
	Failed uint64
}

// Recorder writes frames to a capture file.
//
// Frames go through a capture.Recorder, which drains them to the file on its own
// goroutine: recording never blocks the caller and never fails it, and whatever
// it loses it counts.
type Recorder struct {
	rec  *capture.Recorder
	sink *counter
	dir  string
}

// New starts one recording in a fresh sub-directory of opts.Dir.
func New(opts Options) (*Recorder, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return nil, errors.New("record: directory is empty")
	}
	if opts.Prefix == "" {
		opts.Prefix = DefaultPrefix
	}
	dir := filepath.Join(opts.Dir, DefaultPrefix+"-"+time.Now().Format("20060102-150405"))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("record: create %s: %w", dir, err)
	}
	// The file writer is created up front and opens its first file on the first
	// record, so an empty recording leaves a directory and no file rather than a
	// header with nothing after it.
	fw, err := capture.NewFileWriter(capture.FileOptions{
		Dir:      dir,
		Prefix:   opts.Prefix,
		MaxBytes: opts.MaxBytes,
	})
	if err != nil {
		return nil, err
	}
	c := &counter{inner: fw}
	rec, err := capture.NewRecorder(capture.Options{
		Capacity: opts.Capacity,
		Metadata: opts.Metadata,
	}, c)
	if err != nil {
		_ = fw.Close()
		return nil, err
	}
	return &Recorder{rec: rec, sink: c, dir: dir}, nil
}

// RecordRow hands one ledger row to the recorder. It never blocks: the wire
// bytes are copied into the recorder's ring and written on its sink goroutine,
// which is what makes it safe to call from the goroutine that appends frames.
//
// The direction is the row's, the bytes are the row's, and nothing else is
// re-encoded: a recording holds what was on the wire, including the frames the
// decoder refused.
func (r *Recorder) RecordRow(row ledger.Row) {
	r.rec.Record(direction(row.Dir), row.Raw)
}

// direction maps a ledger direction onto the recorded one.
func direction(d ledger.Dir) capture.Direction {
	if d == ledger.Tx {
		return capture.DirOut
	}
	return capture.DirIn
}

// Dir reports the directory this recording writes into.
func (r *Recorder) Dir() string { return r.dir }

// Frames reports how many frames the file has accepted so far.
func (r *Recorder) Frames() uint64 { return r.sink.written.Load() }

// Stop closes the file and reports what was written. It waits for the sink
// goroutine, so every frame handed over before it is either in the file or
// counted as dropped or failed.
func (r *Recorder) Stop() (Stats, error) {
	closeErr := r.rec.Close()
	stats := Stats{
		Dir:     r.dir,
		Frames:  r.sink.written.Load(),
		Dropped: r.rec.Dropped(),
		Failed:  r.rec.Failed(),
	}
	files, err := recordFiles(r.dir)
	stats.Files = files
	return stats, errors.Join(closeErr, err)
}

// counter counts the records the file actually accepted, so the count reported
// at stop is the count in the file and not the count handed over.
type counter struct {
	inner   capture.Sink
	written atomic.Uint64
}

// Start passes the session metadata on to the writer that needs it.
func (c *counter) Start(md capture.Metadata) error {
	if st, ok := c.inner.(capture.Starter); ok {
		return st.Start(md)
	}
	return nil
}

func (c *counter) Write(e capture.Entry) error {
	if err := c.inner.Write(e); err != nil {
		return err
	}
	c.written.Add(1)
	return nil
}

func (c *counter) Close() error { return c.inner.Close() }

// recordFiles lists the record files in dir, oldest first. capture names them
// with a UTC timestamp, so name order is time order.
func recordFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("record: read %s: %w", dir, err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".cap") {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	slices.Sort(out)
	return out, nil
}
