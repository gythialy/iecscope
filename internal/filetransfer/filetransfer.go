// Package filetransfer drives IEC 60870-5-104 file transfer (F6.1–F6.3) through
// g60870's file-transfer master API: directory read, download and upload.
//
// The protocol work is g60870's (station.Master.FileDirectory, DownloadFile and
// UploadFile). This package adds what the pane needs around it: the directory
// as a list of entries, a download that lands in a file rather than in memory it
// keeps, and a result line per operation whose outcome separates a checksum
// failure from a timeout and from a refusal.
//
// Two limits of the API underneath are stated here rather than papered over:
//
//   - DownloadFile returns the whole file as one []byte, and UploadFile takes
//     one, so memory grows with file size. There is no segment callback to hang
//     a progress bar on, so a transfer reports its phases (listing,
//     downloading, done) and the octet count once the master has answered —
//     never a percentage computed from nothing. Limit bounds what the client
//     will pull in at all.
//   - The select call addresses a file by information object address, and the
//     directory entries the wire carries name a file by number, not by name
//     (iec.FileDirectory has no name field). Choosing an entry therefore sets
//     the IOA of the download; it cannot address a second file behind the same
//     address. The pane says so next to the list.
package filetransfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/station"
)

// The operation words a result line carries. They are the direction the pane
// filters on, so they are named once here rather than spelled in two packages.
const (
	OpDirectory = "目录"
	OpDownload  = "下载"
	OpUpload    = "上传"
	OpRetry     = "重试"
)

// DefaultLimit bounds one transfer's payload. It exists because the master API
// is whole-file: a station offering a large file has to be refused before the
// process allocates it, not after.
const DefaultLimit = 16 << 20

// Errors this package returns.
var (
	// ErrNoMaster reports an operation with no connected master.
	ErrNoMaster = errors.New("filetransfer: no connected master")
	// ErrTooLarge reports a file past the client's limit.
	ErrTooLarge = errors.New("filetransfer: file exceeds the transfer limit")
	// ErrNothingToRetry reports Retry before any operation ran.
	ErrNothingToRetry = errors.New("filetransfer: no operation to retry")
)

// Master is the part of g60870's master a transfer uses. It is an interface so
// the state machine, the outcomes and the result lines can be tested against a
// fake backend that returns a checksum mismatch, a timeout or a refusal on
// demand.
type Master interface {
	FileDirectory(ctx context.Context, ioa uint32) ([]iec.FileDirectory, error)
	// DownloadFileTo hands each segment over as it arrives, so a file larger
	// than memory is a file this client can still fetch.
	DownloadFileTo(ctx context.Context, ioa uint32, w io.Writer) error
	// UploadFileFrom reads from r and reports how much has gone out, which is
	// what the progress line shows.
	UploadFileFrom(ctx context.Context, ioa uint32, size uint32, r io.Reader, progress func(sent int)) error
}

// Entry is one directory entry as the pane lists it.
type Entry struct {
	// IOA is the information object address the directory call answered on. It
	// is what a download selects, because the master API selects by address.
	IOA uint32
	// NOF is the file number the entry names, in the order the station sent it.
	NOF uint8
	// Size is the length of the file in octets.
	Size uint32
	// Qualifier is the FRQ of the entry, carried verbatim.
	Qualifier uint8
}

// String renders one entry as the list shows it.
func (e Entry) String() string {
	return fmt.Sprintf("#%d · %d 字节 · IOA %d", e.NOF, e.Size, e.IOA)
}

// Entries turns the wire directory into the pane's list.
func Entries(in []iec.FileDirectory) []Entry {
	out := make([]Entry, 0, len(in))
	for _, d := range in {
		out = append(out, Entry{IOA: d.IOA, NOF: d.NOF, Size: d.LOF, Qualifier: d.FRQ})
	}
	return out
}

// Phase is where an operation is. It is only ever set from what the operation
// actually did.
type Phase uint8

// Phases an operation passes through.
const (
	// PhaseIdle is a client that has run nothing.
	PhaseIdle Phase = iota
	// PhaseListing is a directory read in flight.
	PhaseListing
	// PhaseDownloading is a file coming from the station.
	PhaseDownloading
	// PhaseUploading is a file going to the station.
	PhaseUploading
	// PhaseDone is an operation that finished successfully.
	PhaseDone
	// PhaseFailed is an operation that did not.
	PhaseFailed
)

// String returns the phase name.
func (p Phase) String() string {
	switch p {
	case PhaseListing:
		return "读取目录"
	case PhaseDownloading:
		return "下载中"
	case PhaseUploading:
		return "上传中"
	case PhaseDone:
		return "完成"
	case PhaseFailed:
		return "失败"
	default:
		return "空闲"
	}
}

// Outcome is what one operation did, as its result line says it. A checksum
// failure, a timeout and a refusal are three different outcomes, because an
// operator does something different about each of them.
type Outcome uint8

// Outcomes one operation can reach.
const (
	// OK means the station answered and the data is intact.
	OK Outcome = iota + 1
	// Refused means the station answered and said no: a refused select, a
	// negative confirmation, or no section and no last section.
	Refused
	// TimedOut means nothing came back in time.
	TimedOut
	// ChecksumFailed means the bytes arrived and their section checksum did not
	// match: the file is wrong, which is neither a refusal nor a timeout.
	ChecksumFailed
	// Failed is a local failure — a payload past the limit, a disk that refused
	// the write, a missing local file — or anything else unclassified.
	Failed
)

// String returns the label the result line prints.
func (o Outcome) String() string {
	switch o {
	case OK:
		return "成功"
	case Refused:
		return "否定"
	case TimedOut:
		return "超时"
	case ChecksumFailed:
		return "校验失败"
	default:
		return "失败"
	}
}

// Classify maps an error onto the outcome its result line shows. The order
// matters: a checksum mismatch travels as station.ErrFileChecksum, and a
// timeout as station.ErrInitTimeout, which is what the master's waiter reports
// for an answer that did not arrive.
func Classify(err error) Outcome {
	switch {
	case err == nil:
		return OK
	case errors.Is(err, station.ErrFileChecksum):
		return ChecksumFailed
	case errors.Is(err, station.ErrInitTimeout),
		errors.Is(err, link.ErrTimeout),
		errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled):
		return TimedOut
	case errors.Is(err, station.ErrFileRefused),
		errors.Is(err, station.ErrFileTransfer),
		errors.Is(err, station.ErrRefused):
		return Refused
	default:
		return Failed
	}
}

// Result is one line of the file-transfer history.
type Result struct {
	At     time.Time
	Op     string
	Target string
	Out    Outcome
	Detail string
	Took   time.Duration
}

// maxResults bounds the history, for the same reason the command history is
// bounded: an operator reads the last few operations.
const maxResults = 50

// Progress is what the pane knows about the operation in flight. Bytes and
// Total stay zero until the master has answered, because the API reports a file
// as one transfer: saying "40 %" while it runs would be invention.
type Progress struct {
	Phase Phase
	Bytes int
	Total int
	Path  string
}

// DownloadRequest is one download: which file and where it lands.
type DownloadRequest struct {
	// IOA is the information object address to select.
	IOA uint32
	// Dir is the directory the file is written into. Empty means the OS
	// temporary directory.
	Dir string
	// Name is the local file name. Empty means one derived from the address and
	// the clock, so two downloads never overwrite each other by accident.
	Name string
}

// UploadRequest is one upload: which local file and to which address.
type UploadRequest struct {
	// IOA is the information object address the station files it under.
	IOA uint32
	// Path is the local file to send.
	Path string
	// Name is the name reported to the station. g60870's upload path does not
	// put it on the wire — the file types carry a number, not a name — so it
	// names the result line only.
	Name string
}

// Saved is what a finished download reports.
type Saved struct {
	Path  string
	Bytes int
	Took  time.Duration
}

// Client runs file transfers and keeps the result lines. It is written from the
// goroutine that runs an operation and read from the UI thread, so every access
// takes the lock.
type Client struct {
	mu      sync.Mutex
	master  Master
	limit   int
	phase   Phase
	bytes   int
	total   int
	path    string
	results []Result

	// last is the operation Retry re-issues: a checksum failure is retried from
	// the pane, so the request has to outlive the call that failed.
	last func(context.Context) (string, error)
}

// New returns a client for m. A nil master is allowed: an operation then fails
// with ErrNoMaster instead of panicking, which is what an unconnected pane does.
func New(m Master) *Client { return &Client{master: m, limit: DefaultLimit} }

// SetMaster points the client at the session's master. It is called when a
// session connects, so the pane can be built before anything is dialled. Pass a
// nil interface, not a nil *sdk.Master: a typed nil would be called and would
// panic instead of reporting ErrNoMaster.
func (c *Client) SetMaster(m Master) {
	c.mu.Lock()
	c.master = m
	c.mu.Unlock()
}

// SetLimit changes the payload ceiling. A non-positive value restores
// DefaultLimit.
func (c *Client) SetLimit(n int) {
	if n <= 0 {
		n = DefaultLimit
	}
	c.mu.Lock()
	c.limit = n
	c.mu.Unlock()
}

// Limit reports the payload ceiling.
func (c *Client) Limit() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limit
}

// Results returns a copy of the history, oldest first.
func (c *Client) Results() []Result {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Result, len(c.results))
	copy(out, c.results)
	return out
}

// Clear drops the result history. The pane's 清空 is this: what happened is
// still in the log file if it was recorded, and the table starts empty.
func (c *Client) Clear() {
	c.mu.Lock()
	c.results = nil
	c.mu.Unlock()
}

// Progress returns where the last or current operation is.
func (c *Client) Progress() Progress {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Progress{Phase: c.phase, Bytes: c.bytes, Total: c.total, Path: c.path}
}

// Directory reads the file directory at ioa.
func (c *Client) Directory(ctx context.Context, ioa uint32) ([]Entry, error) {
	m, err := c.connected()
	if err != nil {
		c.note(OpDirectory, fmt.Sprint(ioa), err)
		return nil, err
	}
	var entries []Entry
	err = c.do(ctx, OpDirectory, fmt.Sprint(ioa), func(ctx context.Context) (string, error) {
		c.set(PhaseListing, 0, 0, fmt.Sprintf("IOA %d", ioa))
		files, err := m.FileDirectory(ctx, ioa)
		if err != nil {
			return "", err
		}
		entries = Entries(files)
		c.set(PhaseDone, len(entries), len(entries), fmt.Sprintf("IOA %d", ioa))
		return fmt.Sprintf("%d 个文件", len(entries)), nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// Download selects, fetches and writes one file. The bytes go to a temporary
// file in the target directory and are renamed into place, so a failed or
// partial transfer leaves no half file behind.
func (c *Client) Download(ctx context.Context, req DownloadRequest) (Saved, error) {
	m, err := c.connected()
	if err != nil {
		c.note(OpDownload, fmt.Sprint(req.IOA), err)
		return Saved{}, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = DefaultName(req.IOA, time.Now())
	}
	dir := strings.TrimSpace(req.Dir)
	if dir == "" {
		dir = os.TempDir()
	}
	path := filepath.Join(dir, name)

	var saved Saved
	err = c.do(ctx, OpDownload, name, func(ctx context.Context) (string, error) {
		c.set(PhaseDownloading, 0, 0, path)
		start := time.Now()
		// A part file keeps a failed transfer from looking like a finished one:
		// the rename only happens once every segment has landed.
		part := path + ".part"
		f, err := os.Create(part)
		if err != nil {
			return "", err
		}
		sink := &countingWriter{
			w:     f,
			limit: c.Limit(),
			onWrite: func(n int) {
				c.set(PhaseDownloading, n, 0, path)
			},
		}
		err = m.DownloadFileTo(ctx, req.IOA, sink)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(part)
			return "", err
		}
		if err := os.Rename(part, path); err != nil {
			return "", err
		}
		saved = Saved{Path: path, Bytes: sink.n, Took: time.Since(start)}
		c.set(PhaseDone, sink.n, sink.n, path)
		return fmt.Sprintf("%d 字节 → %s", sink.n, path), nil
	})
	if err != nil {
		return Saved{}, err
	}
	return saved, nil
}

// Upload reads one local file and sends it to the station.
func (c *Client) Upload(ctx context.Context, req UploadRequest) error {
	m, err := c.connected()
	if err != nil {
		c.note(OpUpload, req.Path, err)
		return err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = filepath.Base(req.Path)
	}
	return c.do(ctx, OpUpload, name, func(ctx context.Context) (string, error) {
		c.set(PhaseUploading, 0, 0, req.Path)
		f, err := os.Open(req.Path)
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		info, err := f.Stat()
		if err != nil {
			return "", err
		}
		// An upload knows its size before the first frame, so the limit is
		// decided here rather than mid-transfer.
		if limit := c.Limit(); limit > 0 && info.Size() > int64(limit) {
			return "", fmt.Errorf("%w: %d > %d 字节上限", ErrTooLarge, info.Size(), limit)
		}
		size := uint32(info.Size())
		err = m.UploadFileFrom(ctx, req.IOA, size, f, func(sent int) {
			c.set(PhaseUploading, sent, int(size), req.Path)
		})
		if err != nil {
			return "", err
		}
		c.set(PhaseDone, int(size), int(size), req.Path)
		return fmt.Sprintf("%d 字节 → IOA %d", size, req.IOA), nil
	})
}

// Retry re-issues the last operation with the same request. It is what a
// checksum failure needs: the transfer failed, the request did not.
func (c *Client) Retry(ctx context.Context) error {
	c.mu.Lock()
	run := c.last
	c.mu.Unlock()
	if run == nil {
		err := ErrNothingToRetry
		c.note(OpRetry, "—", err)
		return err
	}
	return c.do(ctx, OpRetry, "—", run)
}

// do runs one operation, records its result line and keeps the operation for
// Retry. detail is what the operation did; on failure the error supplies the
// line instead, so a caller never has to describe a failure twice.
func (c *Client) do(ctx context.Context, op, target string, run func(context.Context) (string, error)) error {
	start := time.Now()
	detail, err := run(ctx)

	r := Result{At: start, Op: op, Target: target, Out: Classify(err), Took: time.Since(start)}
	if err != nil {
		detail = oneLine(err)
		c.fail()
	}
	r.Detail = detail

	c.mu.Lock()
	c.last = run
	c.mu.Unlock()
	c.record(r)
	return err
}

// note records a result line for an operation that never reached the master.
func (c *Client) note(op, target string, err error) {
	c.record(Result{At: time.Now(), Op: op, Target: target, Out: Classify(err), Detail: oneLine(err)})
}

// connected returns the master, or the error the pane shows.
func (c *Client) connected() (Master, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.master == nil {
		return nil, ErrNoMaster
	}
	return c.master, nil
}

// set moves the phase under the lock.
func (c *Client) set(p Phase, bytes, total int, path string) {
	c.mu.Lock()
	c.phase, c.bytes, c.total, c.path = p, bytes, total, path
	c.mu.Unlock()
}

// fail moves the phase to Failed, keeping the counts the operation reached: how
// far it got is the one number a failure still has.
func (c *Client) fail() {
	c.mu.Lock()
	c.phase = PhaseFailed
	c.mu.Unlock()
}

// record appends one result line, dropping the oldest past the ceiling.
func (c *Client) record(r Result) {
	if r.At.IsZero() {
		r.At = time.Now()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.results) == maxResults {
		copy(c.results, c.results[1:])
		c.results[len(c.results)-1] = r
		return
	}
	c.results = append(c.results, r)
}

// countingWriter reports bytes as they land and stops a download that would
// pass the limit, so an oversized file fails mid-transfer instead of filling
// the disk first.
type countingWriter struct {
	w       io.Writer
	limit   int
	n       int
	onWrite func(int)
}

func (c *countingWriter) Write(p []byte) (int, error) {
	if c.limit > 0 && c.n+len(p) > c.limit {
		return 0, fmt.Errorf("%w: > %d 字节上限", ErrTooLarge, c.limit)
	}
	n, err := c.w.Write(p)
	c.n += n
	if c.onWrite != nil {
		c.onWrite(c.n)
	}
	return n, err
}

// DefaultName derives a local file name for a download: the address and the
// time it started, so a second download of the same address does not overwrite
// the first.
func DefaultName(ioa uint32, now time.Time) string {
	return fmt.Sprintf("iecscope-file-%d-%s.bin", ioa, now.Format("20060102-150405"))
}

// oneLine keeps the first line of a wrapped protocol error: a result line has
// room for one.
func oneLine(err error) string {
	if err == nil {
		return ""
	}
	return strings.SplitN(err.Error(), "\n", 2)[0]
}
