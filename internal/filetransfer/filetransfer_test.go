package filetransfer_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/filetransfer"
)

// fakeMaster is the backend the acceptance asks for: a master whose directory,
// download and upload can each be made to fail with one specific protocol
// error, so every outcome line has a cause to point at.
type fakeMaster struct {
	mu sync.Mutex

	entries []iec.FileDirectory
	data    []byte

	dirErr  error
	readErr error
	putErr  error

	dirs, reads, writes int
	uploaded            []byte
}

func (f *fakeMaster) FileDirectory(context.Context, uint32) ([]iec.FileDirectory, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dirs++
	if f.dirErr != nil {
		return nil, f.dirErr
	}
	return append([]iec.FileDirectory(nil), f.entries...), nil
}

func (f *fakeMaster) DownloadFileTo(_ context.Context, _ uint32, w io.Writer) error {
	f.mu.Lock()
	f.reads++
	data := append([]byte(nil), f.data...)
	err := f.readErr
	f.mu.Unlock()
	if err != nil {
		return err
	}
	// Deliver in pieces, the way a real transfer does: a single Write would not
	// exercise the progress path or the limit.
	const segment = 7
	for off := 0; off < len(data); off += segment {
		end := min(off+segment, len(data))
		if _, err := w.Write(data[off:end]); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeMaster) UploadFileFrom(_ context.Context, _ uint32, size uint32, r io.Reader, progress func(int)) error {
	f.mu.Lock()
	f.writes++
	err := f.putErr
	f.mu.Unlock()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if uint32(len(data)) != size {
		return fmt.Errorf("size %d does not match the %d octets read", size, len(data))
	}
	if progress != nil {
		progress(len(data))
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.uploaded = data
	return nil
}

// setReadErr swaps the download's answer between calls; a retry after a checksum
// failure is exactly that: the same request, a different answer.
func (f *fakeMaster) setReadErr(err error) {
	f.mu.Lock()
	f.readErr = err
	f.mu.Unlock()
}

// threeEntries is the directory F6.1 accepts against: three files with the
// sizes it asks to see.
func threeEntries() []iec.FileDirectory {
	return []iec.FileDirectory{
		{IOA: 5, NOF: 1, LOF: 1024, FRQ: 0},
		{IOA: 5, NOF: 2, LOF: 2048, FRQ: 0},
		{IOA: 5, NOF: 3, LOF: 4096, FRQ: 0},
	}
}

// lastResult is the newest line of the history.
func lastResult(t *testing.T, c *filetransfer.Client) filetransfer.Result {
	t.Helper()
	all := c.Results()
	if len(all) == 0 {
		t.Fatal("the client recorded no result line")
	}
	return all[len(all)-1]
}

// tempDir is a directory of the test's own, so a download never lands in the
// shared temporary directory.
func tempDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

// TestDirectoryListsEntries is F6.1: three files in, three entries out with
// matching sizes, and one result line saying how many.
func TestDirectoryListsEntries(t *testing.T) {
	f := &fakeMaster{entries: threeEntries()}
	c := filetransfer.New(f)

	entries, err := c.Directory(t.Context(), 5)
	if err != nil {
		t.Fatalf("directory: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("the directory listed %d entries, want 3", len(entries))
	}
	want := []uint32{1024, 2048, 4096}
	for i, e := range entries {
		if e.Size != want[i] {
			t.Fatalf("entry %d has size %d, want %d", i, e.Size, want[i])
		}
		if e.IOA != 5 {
			t.Fatalf("entry %d names IOA %d, want the address it was listed under (5)", e.IOA, e.IOA)
		}
	}
	if r := lastResult(t, c); r.Out != filetransfer.OK || !strings.Contains(r.Detail, "3 个文件") {
		t.Fatalf("the result line is %+v, want success and the entry count", r)
	}
	if p := c.Progress(); p.Phase != filetransfer.PhaseDone {
		t.Fatalf("progress reports %s, want %s", p.Phase, filetransfer.PhaseDone)
	}
}

// TestDirectoryFailureIsALine is the non-happy path of F6.1: a station that
// answers negatively is one result line, and no entries.
func TestDirectoryFailureIsALine(t *testing.T) {
	f := &fakeMaster{dirErr: fmt.Errorf("%w: 站端不认识该地址", station.ErrFileTransfer)}
	c := filetransfer.New(f)

	entries, err := c.Directory(t.Context(), 99)
	if err == nil {
		t.Fatal("a refused directory read returned no error")
	}
	if entries != nil {
		t.Fatalf("a refused directory read returned %d entries", len(entries))
	}
	r := lastResult(t, c)
	if r.Out != filetransfer.Refused {
		t.Fatalf("the result outcome is %s, want %s", r.Out, filetransfer.Refused)
	}
	if !strings.Contains(r.Detail, "站端不认识该地址") {
		t.Fatalf("the result line does not carry the cause: %q", r.Detail)
	}
}

// TestDownloadWritesTheFile is F6.2: the bytes come back and land in a file
// rather than staying in memory.
func TestDownloadWritesTheFile(t *testing.T) {
	payload := make([]byte, 2<<20) // the 2 MB of the acceptance
	for i := range payload {
		payload[i] = byte(i)
	}
	f := &fakeMaster{data: payload}
	c := filetransfer.New(f)

	saved, err := c.Download(t.Context(), filetransfer.DownloadRequest{
		IOA: 7, Dir: tempDir(t), Name: "points.bin",
	})
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	if saved.Bytes != len(payload) {
		t.Fatalf("the download reports %d bytes, want %d", saved.Bytes, len(payload))
	}
	got, err := os.ReadFile(saved.Path)
	if err != nil {
		t.Fatalf("read back %s: %v", saved.Path, err)
	}
	if len(got) != len(payload) || got[0] != payload[0] || got[len(got)-1] != payload[len(payload)-1] {
		t.Fatalf("the file on disk is %d bytes and does not match the %d the station sent", len(got), len(payload))
	}
	r := lastResult(t, c)
	if r.Out != filetransfer.OK || !strings.Contains(r.Detail, saved.Path) {
		t.Fatalf("the result line is %+v, want success naming %s", r, saved.Path)
	}
	// Progress reports what happened, not a rate: the octet count appears once
	// the master has answered, never before.
	p := c.Progress()
	if p.Phase != filetransfer.PhaseDone || p.Bytes != len(payload) || p.Total != len(payload) {
		t.Fatalf("progress is %+v, want done at %d bytes", p, len(payload))
	}
}

// TestChecksumTimeoutAndRefusalAreDistinct is the acceptance of #15: a failed
// checksum, a timeout and a refused selection each surface as a result line of
// their own, not one generic error.
func TestChecksumTimeoutAndRefusalAreDistinct(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want filetransfer.Outcome
	}{
		{
			name: "checksum",
			err:  fmt.Errorf("%w: 0x12, want 0x34", station.ErrFileChecksum),
			want: filetransfer.ChecksumFailed,
		},
		{
			// The master's waiter reports a missing answer as ErrInitTimeout;
			// a cancelled call reports the context error. Both are timeouts.
			name: "timeout",
			err:  fmt.Errorf("file select: %w", station.ErrInitTimeout),
			want: filetransfer.TimedOut,
		},
		{
			name: "deadline",
			err:  fmt.Errorf("file select: %w", context.DeadlineExceeded),
			want: filetransfer.TimedOut,
		},
		{
			name: "refused",
			err:  fmt.Errorf("%w: select refused", station.ErrFileTransfer),
			want: filetransfer.Refused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeMaster{data: []byte("0123456789"), readErr: tc.err}
			c := filetransfer.New(f)
			dir := tempDir(t)

			_, err := c.Download(t.Context(), filetransfer.DownloadRequest{IOA: 3, Dir: dir, Name: "f.bin"})
			if err == nil {
				t.Fatal("the download reported success for a failing backend")
			}
			r := lastResult(t, c)
			if r.Out != tc.want {
				t.Fatalf("outcome = %s, want %s", r.Out, tc.want)
			}
			if r.Op != "下载" || r.Target != "f.bin" {
				t.Fatalf("the line does not name the operation: %+v", r)
			}
			if r.Detail == "" {
				t.Fatalf("the line carries no detail: %+v", r)
			}
			// A failed transfer leaves no file, and no temporary file either.
			if _, err := os.Stat(filepath.Join(dir, "f.bin")); err == nil {
				t.Fatalf("a failed download left %s behind", filepath.Join(dir, "f.bin"))
			}
			left, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("read %s: %v", dir, err)
			}
			if len(left) != 0 {
				t.Fatalf("a failed download left %d files in %s", len(left), dir)
			}
			if p := c.Progress(); p.Phase != filetransfer.PhaseFailed {
				t.Fatalf("progress reports %s, want %s", p.Phase, filetransfer.PhaseFailed)
			}
		})
	}

	// The three lines differ in the outcome they print, so an operator can tell
	// them apart without reading the detail.
	seen := map[string]bool{}
	for _, o := range []filetransfer.Outcome{
		filetransfer.ChecksumFailed, filetransfer.TimedOut, filetransfer.Refused,
	} {
		label := o.String()
		if seen[label] {
			t.Fatalf("two outcomes print %q", label)
		}
		seen[label] = true
	}
}

// TestChecksumFailureCanBeRetried is the second half of F6.2: the failure is
// explicit and the same request can be re-issued, so the operator does not have
// to rebuild it.
func TestChecksumFailureCanBeRetried(t *testing.T) {
	f := &fakeMaster{
		data:    []byte("payload"),
		readErr: fmt.Errorf("%w: 0x00, want 0x63", station.ErrFileChecksum),
	}
	c := filetransfer.New(f)
	dir := tempDir(t)

	if _, err := c.Download(t.Context(), filetransfer.DownloadRequest{IOA: 4, Dir: dir, Name: "retry.bin"}); err == nil {
		t.Fatal("the first download reported success despite a checksum mismatch")
	}
	if r := lastResult(t, c); r.Out != filetransfer.ChecksumFailed {
		t.Fatalf("the first line is %s, want %s", r.Out, filetransfer.ChecksumFailed)
	}

	// The station answers correctly the second time.
	f.setReadErr(nil)
	if err := c.Retry(t.Context()); err != nil {
		t.Fatalf("retry: %v", err)
	}
	r := lastResult(t, c)
	if r.Out != filetransfer.OK || r.Op != "重试" {
		t.Fatalf("the retry line is %+v, want a success named 重试", r)
	}
	got, err := os.ReadFile(filepath.Join(dir, "retry.bin"))
	if err != nil {
		t.Fatalf("the retried download wrote no file: %v", err)
	}
	if string(got) != "payload" {
		t.Fatalf("the retried file holds %q, want %q", got, "payload")
	}
	if f.reads != 2 {
		t.Fatalf("the backend saw %d downloads, want 2 (the original and the retry)", f.reads)
	}
}

// TestRetryWithoutAnOperation is the guard: a pane with nothing to retry says
// so instead of re-sending something else.
func TestRetryWithoutAnOperation(t *testing.T) {
	c := filetransfer.New(&fakeMaster{})
	err := c.Retry(t.Context())
	if !errors.Is(err, filetransfer.ErrNothingToRetry) {
		t.Fatalf("retry with no operation = %v, want %v", err, filetransfer.ErrNothingToRetry)
	}
	if r := lastResult(t, c); r.Out != filetransfer.Failed {
		t.Fatalf("the line is %s, want %s", r.Out, filetransfer.Failed)
	}
}

// TestPayloadLimitRefusesBeforeAllocating is the mitigation for the one thing
// the master API cannot do: because it returns the whole file, the client has
// to refuse a file past its limit rather than grow with it.
func TestPayloadLimitRefusesBeforeAllocating(t *testing.T) {
	f := &fakeMaster{data: make([]byte, 64)}
	c := filetransfer.New(f)
	c.SetLimit(16)
	dir := tempDir(t)

	_, err := c.Download(t.Context(), filetransfer.DownloadRequest{IOA: 1, Dir: dir, Name: "big.bin"})
	if !errors.Is(err, filetransfer.ErrTooLarge) {
		t.Fatalf("download of 64 bytes with a 16-byte limit = %v, want %v", err, filetransfer.ErrTooLarge)
	}
	if r := lastResult(t, c); r.Out != filetransfer.Failed || !strings.Contains(r.Detail, "上限") {
		t.Fatalf("the line is %+v, want a local failure naming the limit", r)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "big.bin")); statErr == nil {
		t.Fatal("a refused download wrote a file")
	}
	if c.Limit() != 16 {
		t.Fatalf("the limit reads back as %d, want 16", c.Limit())
	}
	c.SetLimit(0)
	if c.Limit() != filetransfer.DefaultLimit {
		t.Fatalf("a zero limit reads back as %d, want the default %d", c.Limit(), filetransfer.DefaultLimit)
	}
}

// TestNoMasterIsAResultLine pins what an unconnected pane does: no panic, no
// silent success, one line saying why.
func TestNoMasterIsAResultLine(t *testing.T) {
	c := filetransfer.New(nil)
	if _, err := c.Directory(t.Context(), 1); !errors.Is(err, filetransfer.ErrNoMaster) {
		t.Fatalf("directory without a master = %v, want %v", err, filetransfer.ErrNoMaster)
	}
	if _, err := c.Download(t.Context(), filetransfer.DownloadRequest{IOA: 1, Dir: t.TempDir(), Name: "x"}); !errors.Is(err, filetransfer.ErrNoMaster) {
		t.Fatalf("download without a master = %v, want %v", err, filetransfer.ErrNoMaster)
	}
	if err := c.Upload(t.Context(), filetransfer.UploadRequest{IOA: 1, Path: "x"}); !errors.Is(err, filetransfer.ErrNoMaster) {
		t.Fatalf("upload without a master = %v, want %v", err, filetransfer.ErrNoMaster)
	}
	all := c.Results()
	if len(all) != 3 {
		t.Fatalf("the client recorded %d lines, want 3", len(all))
	}
	for _, r := range all {
		if r.Out != filetransfer.Failed {
			t.Fatalf("line %+v is not a failure", r)
		}
	}

	// A client pointed at a master later works with no other change, which is
	// how the pane is built before anything is dialled.
	c.SetMaster(&fakeMaster{entries: threeEntries()})
	if _, err := c.Directory(t.Context(), 5); err != nil {
		t.Fatalf("directory after SetMaster: %v", err)
	}
}

// TestUploadSendsTheFile is F6.3's happy path, and its refusal line: the
// station's own cause has to reach the operator.
func TestUploadSendsTheFile(t *testing.T) {
	dir := tempDir(t)
	local := filepath.Join(dir, "upload.bin")
	if err := os.WriteFile(local, []byte("telecontrol"), 0o600); err != nil {
		t.Fatalf("write %s: %v", local, err)
	}
	f := &fakeMaster{}
	c := filetransfer.New(f)

	if err := c.Upload(t.Context(), filetransfer.UploadRequest{IOA: 9, Path: local}); err != nil {
		t.Fatalf("upload: %v", err)
	}
	if string(f.uploaded) != "telecontrol" {
		t.Fatalf("the station received %q, want %q", f.uploaded, "telecontrol")
	}
	if r := lastResult(t, c); !strings.Contains(r.Target, "upload.bin") {
		t.Fatalf("the upload line names %q, want the local file name", r.Target)
	}
	if r := lastResult(t, c); r.Out != filetransfer.OK || !strings.Contains(r.Detail, "IOA 9") {
		t.Fatalf("the upload line is %+v, want success naming the address", r)
	}

	// A refusal: the station's negative confirmation carries its cause, and the
	// line shows it rather than a generic failure.
	f.putErr = fmt.Errorf("%w: cause %s", station.ErrFileTransfer, "F_LS_NA_1")
	err := c.Upload(t.Context(), filetransfer.UploadRequest{IOA: 9, Path: local})
	if err == nil {
		t.Fatal("a refused upload reported success")
	}
	r := lastResult(t, c)
	if r.Out != filetransfer.Refused {
		t.Fatalf("the refused upload line is %s, want %s", r.Out, filetransfer.Refused)
	}
	if !strings.Contains(r.Detail, "F_LS_NA_1") {
		t.Fatalf("the refusal does not name the station's cause: %q", r.Detail)
	}

	// A missing local file is a local failure, not a station refusal.
	err = c.Upload(t.Context(), filetransfer.UploadRequest{IOA: 9, Path: filepath.Join(dir, "absent.bin")})
	if err == nil {
		t.Fatal("an upload of a missing file reported success")
	}
	if r := lastResult(t, c); r.Out != filetransfer.Failed {
		t.Fatalf("the missing-file line is %s, want %s", r.Out, filetransfer.Failed)
	}
}

// TestDefaultNameKeepsTwoDownloadsApart pins the fallback name: two downloads of
// the same address must not overwrite each other.
func TestDefaultNameKeepsTwoDownloadsApart(t *testing.T) {
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	first := filetransfer.DefaultName(42, at)
	second := filetransfer.DefaultName(42, at.Add(time.Second))
	if first == second {
		t.Fatalf("both downloads got the name %q", first)
	}
	if !strings.Contains(first, "42") || !strings.HasSuffix(first, ".bin") {
		t.Fatalf("the fallback name %q does not carry the address", first)
	}
}
