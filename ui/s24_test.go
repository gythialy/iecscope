package ui

// S24 (F6.1–F6.3): file transfer from the files pane — a directory read, a
// 2 MB download whose checksum matches, an upload the station refuses with
// its cause, and the same upload succeeding into the directory.
//
// The far end is a real g60870 outstation on an ephemeral loopback port with
// a FileProvider behind it, sized for the 2 MB answer (see
// internal/filetransfer/loopback_test.go for why the queue matters). The
// window's session dials it the way the app dials, and the pane drives the
// transfer client exactly as an operator does.

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/ledger"
	"github.com/gythialy/iecscope/internal/session"
)

// s24Files is the station's file backend: the files it serves, plus whatever
// a master uploads. A write error refuses the upload the way a full station
// storage would.
type s24Files struct {
	mu       sync.Mutex
	files    map[uint32][]byte
	writeErr error
}

func (m *s24Files) List(_ context.Context, ioa uint32) ([]station.FileEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[ioa]
	if !ok {
		return nil, station.ErrNoFiles
	}
	return []station.FileEntry{{NOF: 1, Name: fmt.Sprintf("file-%d.bin", ioa), Size: uint32(len(data))}}, nil
}

func (m *s24Files) Read(_ context.Context, ioa uint32, _ uint8) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[ioa]
	if !ok {
		return nil, fmt.Errorf("%w: no file at IOA %d", station.ErrNoFiles, ioa)
	}
	return append([]byte(nil), data...), nil
}

func (m *s24Files) Write(_ context.Context, ioa uint32, _ uint8, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.writeErr != nil {
		return m.writeErr
	}
	if m.files == nil {
		m.files = map[uint32][]byte{}
	}
	m.files[ioa] = append([]byte(nil), data...)
	return nil
}

const s24DirIOA uint32 = 21

// s24FileStation brings the flow's station up and returns its address. The
// queue is sized for the 2 MB the download moves.
func s24FileStation(t *testing.T, backend *s24Files) string {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	serveCtx, stopServe := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  profile.IEC104.Fields(),
		Logger:  slog.New(slog.DiscardHandler),
	}, func(c *apci.Conn) {
		st, stErr := station.NewOutstation(c, station.OutstationOptions{
			CA:        1,
			Profile:   profile.IEC104,
			Fields:    profile.IEC104.Fields(),
			QueueSize: 16384,
			Files:     backend,
			Command:   station.CommandOptions{Mode: station.DirectExecute},
		})
		if stErr != nil {
			_ = c.Close()
			return
		}
		_ = st.Run(serveCtx)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() {
		stopServe()
		_ = ln.Close()
		cancel()
	})
	return ln.Addr().String()
}

// s24App connects the window's session to the flow's station and opens the
// files pane on it.
func s24App(t *testing.T, backend *s24Files) (*App, *u.Tester) {
	t.Helper()
	addr := s24FileStation(t, backend)

	rows := ledger.New(256)
	sess := session.New(rows)
	p := session.DefaultParams()
	p.Addr = addr
	sess.SetParams(p)

	connectCtx, connectCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := sess.Connect(connectCtx, p); err != nil {
		connectCancel()
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = sess.Disconnect(context.Background()) })
	t.Cleanup(connectCancel)

	app := New(rows, sess, nil, testManager())
	// Seed is System now; pin concrete default for host independence.
	app.lang.Set(i18n.Default)
	app.screen.Set(screenWorkspace)
	app.panel.Set(panelFiles)
	tt := settle(t, app, app.View)
	return app, tt
}

// s24Payload is the 2 MB the acceptance moves, patterned so a byte swapped
// anywhere shows up in the read-back.
func s24Payload() []byte {
	payload := make([]byte, 2<<20)
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	return payload
}

// waitFileIdle waits for the pane's busy flag to clear, as the other panes do.
// busy lives under busyMu now (the file pane's race fix), so the read goes
// through fileBusyNow instead of state()'s a.mu.
func waitFileIdle(t *testing.T, a *App) {
	t.Helper()
	waitUntil(t, "the transfer to finish", func() bool {
		return !a.fileBusyNow()
	})
}

// TestDirectoryReadListsEntries is S24.1: reading the directory lists the
// file the station holds, as Files.Entry.1.
func TestDirectoryReadListsEntries(t *testing.T) {
	backend := &s24Files{files: map[uint32][]byte{s24DirIOA: s24Payload()}}
	a, tt := s24App(t, backend)

	edit(a, func() { a.file.ioa = fmt.Sprint(s24DirIOA) })
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionListDir)); err != nil {
		t.Fatalf("click list directory: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFileIdle(t, a)
	frame(a, tt)

	got := a.fileEntriesNow()
	if len(got) != 1 {
		t.Fatalf("the pane holds %d entries, want 1", len(got))
	}
	info, ok := accessByDescription(t, tt, ObsFilesEntry1)
	if !ok {
		t.Fatalf("no entry announced %s:\n%s", ObsFilesEntry1, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsFilesEntry1, info.Bounds)
	}
	want := fileEntry(i18n.Default, got[0])
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsFilesEntry1, info.Name, want)
	}
	if !strings.Contains(info.Name, "2097152") {
		t.Fatalf("%s reads %q, want the 2 MB size in it", ObsFilesEntry1, info.Name)
	}
}

// TestDownloadChecksumMatches is S24.2: downloading the 2 MB file writes
// exactly the bytes the station held, and the pane's outcome says they match.
func TestDownloadChecksumMatches(t *testing.T) {
	payload := s24Payload()
	backend := &s24Files{files: map[uint32][]byte{s24DirIOA: payload}}
	a, tt := s24App(t, backend)

	dir := t.TempDir()
	edit(a, func() {
		a.file.ioa = fmt.Sprint(s24DirIOA)
		a.file.dir = dir
		a.file.local = "firmware.bin"
	})
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionDownload)); err != nil {
		t.Fatalf("click download: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFileIdle(t, a)
	frame(a, tt)

	got, err := os.ReadFile(filepath.Join(dir, "firmware.bin"))
	if err != nil {
		t.Fatalf("read the download: %v", err)
	}
	if len(got) != len(payload) {
		t.Fatalf("the download holds %d bytes, want %d", len(got), len(payload))
	}
	for i := range got {
		if got[i] != payload[i] {
			t.Fatalf("byte %d is %#02x, the station sent %#02x", i, got[i], payload[i])
		}
	}

	info, ok := accessByDescription(t, tt, ObsFilesChecksum)
	if !ok {
		t.Fatalf("no outcome announced %s:\n%s", ObsFilesChecksum, strings.Join(tt.Texts(), "\n"))
	}
	if want := i18n.T(i18n.Default, i18n.ResultSucceeded); info.Name != want {
		t.Fatalf("%s reads %q, want the catalogue's success word %q", ObsFilesChecksum, info.Name, want)
	}
}

// TestUploadRefusalShowsCause is S24.3: an upload the station refuses is
// refused on the pane's result line with the cause it answered with — not
// silently truncated, and not a timeout.
func TestUploadRefusalShowsCause(t *testing.T) {
	backend := &s24Files{
		files:    map[uint32][]byte{},
		writeErr: fmt.Errorf("%w: storage full", station.ErrFileRefused),
	}
	a, tt := s24App(t, backend)

	local := filepath.Join(t.TempDir(), "firmware.bin")
	if err := os.WriteFile(local, s24Payload(), 0o600); err != nil {
		t.Fatalf("write the upload: %v", err)
	}
	edit(a, func() {
		a.file.ioa = fmt.Sprint(s24DirIOA)
		a.file.local = local
	})
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionUpload)); err != nil {
		t.Fatalf("click upload: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFileIdle(t, a)
	frame(a, tt)

	// The station's refusal is the newest line, and it names its cause.
	rows := a.files.Results()
	if len(rows) == 0 {
		t.Fatal("the refused upload recorded no result line")
	}
	last := rows[len(rows)-1]
	if last.Out.String() != "Refused" && last.Out.String() != "否定" {
		t.Fatalf("the upload outcome is %s (%s), want a refusal", last.Out, last.Detail)
	}
	if !strings.Contains(last.Detail, "COT(44)") && !strings.Contains(last.Detail, "44") &&
		!strings.Contains(last.Detail, "refused") {
		t.Fatalf("the refusal line %q does not name its cause", last.Detail)
	}
	// Nothing landed: a refused upload truncates nothing.
	backend.mu.Lock()
	_, held := backend.files[s24DirIOA]
	backend.mu.Unlock()
	if held {
		t.Fatal("the station stored bytes from a refused upload")
	}

	// Files.UploadResult is that line's id: the refusal word with its cause.
	// A missing line is a failure, not a pass: the step's observable is the
	// refusal on screen, and a test that shrugs when it is absent proves
	// nothing.
	info, ok := accessByDescription(t, tt, ObsFilesUploadResult)
	if !ok {
		t.Fatalf("no line announced %s:\n%s", ObsFilesUploadResult, strings.Join(tt.Texts(), "\n"))
	}
	if !strings.Contains(info.Name, i18n.T(i18n.Default, i18n.ResultRefused)) {
		t.Fatalf("%s reads %q, want the refusal word", ObsFilesUploadResult, info.Name)
	}
}

// TestUploadVisibleInDirectory is S24.4: an upload that succeeds is listed by
// the next directory read, as Files.Entry.New.
func TestUploadVisibleInDirectory(t *testing.T) {
	backend := &s24Files{files: map[uint32][]byte{}}
	a, tt := s24App(t, backend)

	local := filepath.Join(t.TempDir(), "firmware.bin")
	payload := s24Payload()
	if err := os.WriteFile(local, payload, 0o600); err != nil {
		t.Fatalf("write the upload: %v", err)
	}
	edit(a, func() {
		a.file.ioa = fmt.Sprint(s24DirIOA)
		a.file.local = local
	})
	tt.Frame()
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionUpload)); err != nil {
		t.Fatalf("click upload: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFileIdle(t, a)
	frame(a, tt)

	backend.mu.Lock()
	stored, held := backend.files[s24DirIOA]
	backend.mu.Unlock()
	if !held || len(stored) != len(payload) {
		t.Fatalf("the station holds %d bytes, want the %d uploaded", len(stored), len(payload))
	}

	// Read the directory again: the uploaded file is the newest entry.
	if err := tt.Click(i18n.T(i18n.Default, i18n.ActionListDir)); err != nil {
		t.Fatalf("click list directory: %v\n%s", err, strings.Join(tt.Texts(), "\n"))
	}
	waitFileIdle(t, a)
	frame(a, tt)

	got := a.fileEntriesNow()
	if len(got) != 1 {
		t.Fatalf("the pane holds %d entries after the upload, want 1", len(got))
	}
	info, ok := accessByDescription(t, tt, ObsFilesEntryNew)
	if !ok {
		t.Fatalf("no entry announced %s:\n%s", ObsFilesEntryNew, strings.Join(tt.Texts(), "\n"))
	}
	if !visible(info.Bounds) {
		t.Fatalf("%s is in the tree but clipped: %+v", ObsFilesEntryNew, info.Bounds)
	}
	want := fileEntry(i18n.Default, got[len(got)-1])
	if info.Name != want {
		t.Fatalf("%s reads %q, want %q", ObsFilesEntryNew, info.Name, want)
	}
	if !strings.Contains(info.Name, "2097152") {
		t.Fatalf("%s reads %q, want the uploaded size in it", ObsFilesEntryNew, info.Name)
	}
}
