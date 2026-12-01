package filetransfer_test

// The fake backend above proves the state machine and the outcome lines. This
// file proves the other half of #15: that the client is wired to g60870's real
// file-transfer master. Two peers are used:
//
//   - a real station inside this process — one apci.Listener, one
//     station.Outstation with a FileProvider behind it — so the directory, the
//     download and the upload are the real frames; and
//   - a scripted link.Conn for the one answer g60870's own outstation cannot
//     produce: a negative F_AF_NA_1 to a file select, which is what the master
//     reports as "select refused".
//
// Two g60870 v0.1.0 properties are visible here and are stated rather than
// worked around, because both belong in g60870, not in this layer:
//
//   - The outstation drops frames once its outbound queue is full, so the
//     answer to a large file is incomplete and the master times it out. The
//     station below is sized with QueueSize for the 2 MB of the acceptance; a
//     default-sized station (1024) drops about 9 400 of the 10 241 segment
//     frames and the download fails as a timeout.
//   - The outstation answers a refused select with a negative F_SC_NA_1
//     (COT 47), which the master's file waiter does not accept: DownloadFile
//     waits for F_SR_NA_1 or F_AF_NA_1 only. Against that peer a refused select
//     therefore surfaces as a timeout. The Refused outcome is reached when the
//     peer answers F_AF_NA_1 negatively, which the scripted link below does.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gythialy/g60870/apci"
	"github.com/gythialy/g60870/iec"
	"github.com/gythialy/g60870/link"
	"github.com/gythialy/g60870/profile"
	"github.com/gythialy/g60870/sdk"
	"github.com/gythialy/g60870/station"

	"github.com/gythialy/iecscope/internal/filetransfer"
)

// loopbackFields is the ASDU header width both ends speak.
func loopbackFields() iec.FieldLengths { return profile.IEC104.Fields() }

// memFiles is the station's file backend: the files it serves, plus whatever a
// master uploads.
type memFiles struct {
	mu       sync.Mutex
	files    map[uint32][]byte
	readErr  error
	uploads  int
	uploaded []byte
	readNOF  uint8
	writeNOF uint8
}

func (m *memFiles) List(_ context.Context, ioa uint32) ([]station.FileEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[ioa]
	if !ok {
		return nil, station.ErrNoFiles
	}
	// NOF 1 names the single file each address holds; the master sends it back
	// when it selects one.
	return []station.FileEntry{{NOF: 1, Name: fmt.Sprintf("file-%d.bin", ioa), Size: uint32(len(data))}}, nil
}

func (m *memFiles) Read(_ context.Context, ioa uint32, nof uint8) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.readNOF = nof
	if m.readErr != nil {
		return nil, m.readErr
	}
	data, ok := m.files[ioa]
	if !ok {
		return nil, fmt.Errorf("%w: no file at IOA %d", station.ErrNoFiles, ioa)
	}
	return append([]byte(nil), data...), nil
}

func (m *memFiles) Write(_ context.Context, ioa uint32, nof uint8, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeNOF = nof
	m.uploads++
	m.uploaded = append([]byte(nil), data...)
	if m.files == nil {
		m.files = map[uint32][]byte{}
	}
	m.files[ioa] = append([]byte(nil), data...)
	return nil
}

func (m *memFiles) readState() (int, []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.uploads, append([]byte(nil), m.uploaded...)
}

// fileStation is an in-process controlled station with a file provider behind
// it, serving on an ephemeral loopback port. The queue is sized for the file it
// serves: a 2 MB answer is 10 241 segment frames.
func fileStation(t *testing.T, ctx context.Context, files *memFiles) string {
	t.Helper()
	serveCtx, cancel := context.WithCancel(ctx)
	ln, err := apci.Listen(serveCtx, net.JoinHostPort("127.0.0.1", "0"), apci.Options{
		Profile: profile.IEC104,
		Fields:  loopbackFields(),
		Logger:  slog.New(slog.DiscardHandler),
	}, func(c *apci.Conn) {
		st, err := station.NewOutstation(c, station.OutstationOptions{
			CA:        1,
			Profile:   profile.IEC104,
			Fields:    loopbackFields(),
			QueueSize: 16384,
			Files:     files,
			Command:   station.CommandOptions{Mode: station.DirectExecute},
		})
		if err != nil {
			_ = c.Close()
			return
		}
		_ = st.Run(serveCtx)
	})
	if err != nil {
		cancel()
		t.Fatalf("listen on loopback port 0: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		_ = ln.Close()
	})
	return ln.Addr().String()
}

// fileMaster dials a station and returns it started, with the file-transfer
// master the client drives.
func fileMaster(t *testing.T, ctx context.Context, addr string) *sdk.Master {
	t.Helper()
	m, err := sdk.NewMaster(ctx, addr, sdk.MasterOptions{
		CA:      1,
		Profile: profile.IEC104,
		Fields:  loopbackFields(),
		Timeout: 5 * time.Second,
		Logger:  slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	if err := m.Start(ctx); err != nil {
		t.Fatalf("start against %s: %v", addr, err)
	}
	t.Cleanup(func() { _ = m.Stop(context.WithoutCancel(ctx)) })
	return m
}

// TestLoopbackDirectoryAndDownload is F6.1 and F6.2 against a real station: the
// directory lists the file the provider holds, and the download writes exactly
// the bytes it sent.
func TestLoopbackDirectoryAndDownload(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	payload := make([]byte, 2<<20) // the 2 MB of the acceptance
	for i := range payload {
		payload[i] = byte(i * 7)
	}
	files := &memFiles{files: map[uint32][]byte{21: payload}}
	addr := fileStation(t, ctx, files)
	client := filetransfer.New(fileMaster(t, ctx, addr))

	entries, err := client.Directory(ctx, 21)
	if err != nil {
		t.Fatalf("directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("the station listed %d entries, want 1", len(entries))
	}
	if entries[0].Size != uint32(len(payload)) {
		t.Fatalf("the entry is %d bytes, the provider holds %d", entries[0].Size, len(payload))
	}

	saved, err := client.Download(ctx, filetransfer.DownloadRequest{
		IOA: 21, Dir: t.TempDir(), Name: "downloaded.bin",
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
	if len(got) != len(payload) {
		t.Fatalf("the file holds %d bytes, want %d", len(got), len(payload))
	}
	for i := range got {
		if got[i] != payload[i] {
			t.Fatalf("byte %d of the file is %#02x, the station sent %#02x", i, got[i], payload[i])
		}
	}
	if r := lastResult(t, client); r.Out != filetransfer.OK {
		t.Fatalf("the download line is %+v, want success", r)
	}
}

// TestLoopbackUploadIsF6_3 is F6.3 against the real station: the bytes arrive at
// the provider, and the directory then lists the uploaded file with the size it
// was given.
func TestLoopbackUploadIsF6_3(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	files := &memFiles{files: map[uint32][]byte{}}
	addr := fileStation(t, ctx, files)
	client := filetransfer.New(fileMaster(t, ctx, addr))

	local := filepath.Join(t.TempDir(), "to-station.bin")
	payload := []byte("patrol-log-0123456789")
	if err := os.WriteFile(local, payload, 0o600); err != nil {
		t.Fatalf("write %s: %v", local, err)
	}
	if err := client.Upload(ctx, filetransfer.UploadRequest{IOA: 23, Path: local}); err != nil {
		t.Fatalf("upload: %v", err)
	}
	if r := lastResult(t, client); r.Out != filetransfer.OK {
		t.Fatalf("the upload line is %+v, want success", r)
	}

	uploads, got := files.readState()
	if uploads != 1 {
		t.Fatalf("the provider saw %d uploads, want 1", uploads)
	}
	if string(got) != string(payload) {
		t.Fatalf("the station received %q, want %q", got, payload)
	}

	entries, err := client.Directory(ctx, 23)
	if err != nil {
		t.Fatalf("directory after upload: %v", err)
	}
	if len(entries) != 1 || entries[0].Size != uint32(len(payload)) {
		t.Fatalf("the station directory holds %+v, want one entry of %d bytes", entries, len(payload))
	}
}

// TestLoopbackRefusedSelectFromG60870Outstation records what a refused select
// does against g60870 v0.1.0's own outstation: it answers a negative
// F_SC_NA_1, the master's file waiter only accepts F_SR_NA_1 or F_AF_NA_1, and
// the transfer ends as a timeout. The refusal is therefore not distinguishable
// from a timeout against this peer — a g60870 gap that blocks one half of the
// F6.2 acceptance, tracked as such rather than papered over here. When g60870
// accepts the negative confirmation this test fails and must assert Refused.
func TestLoopbackRefusedSelectIsReported(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	files := &memFiles{
		files:   map[uint32][]byte{},
		readErr: fmt.Errorf("%w: the provider says no", station.ErrNoFiles),
	}
	addr := fileStation(t, ctx, files)
	client := filetransfer.New(fileMaster(t, ctx, addr))
	dir := t.TempDir()

	if _, err := client.Download(ctx, filetransfer.DownloadRequest{IOA: 22, Dir: dir, Name: "refused.bin"}); err == nil {
		t.Fatal("a refused select reported success")
	}
	r := lastResult(t, client)
	if r.Out != filetransfer.Refused {
		t.Fatalf("the refused select surfaced as %s (%s), want %s", r.Out, r.Detail, filetransfer.Refused)
	}
	left, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatalf("read %s: %v", dir, readErr)
	}
	if len(left) != 0 {
		t.Fatalf("a refused select left %d files in %s", len(left), dir)
	}
}

// scriptedConn is a station that answers one thing: a file select, negatively,
// with F_AF_NA_1 — the answer g60870's master reports as "select refused".
type scriptedConn struct {
	mu     sync.Mutex
	recv   chan link.Event
	stats  link.Stats
	closed bool
	sels   int
}

func newScriptedConn() *scriptedConn {
	return &scriptedConn{recv: make(chan link.Event, 8)}
}

func (s *scriptedConn) Start(context.Context) error { return nil }

func (s *scriptedConn) Send(ctx context.Context, pdu []byte, _ link.SendOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// A link.Conn carries ASDUs, not 104 frames: the APCI is the apci layer's
	// business and is already gone by the time Send is called.
	a, err := iec.Decode(pdu, loopbackFields())
	if err != nil || a.Type != iec.FSCNA1 || len(a.Objects) != 1 {
		return nil
	}
	call, ok := a.Objects[0].(*iec.FileCall)
	if !ok || call.SCQ != 1 { // 1 is the select qualifier
		return nil
	}
	s.mu.Lock()
	s.sels++
	s.mu.Unlock()

	ack := &iec.ASDU{
		Type: iec.FAFNA1,
		Cause: iec.Cause{
			Reason: iec.COTActivationConfirm,
			PN:     true,
		},
		CA:      a.CA,
		Objects: []iec.Object{&iec.FileAck{IOA: call.IOA, NOF: call.NOF, AFQ: 0}},
	}
	b, err := ack.Encode(loopbackFields())
	if err != nil {
		return nil
	}
	select {
	case s.recv <- link.Event{Kind: link.EventData, PDU: b}:
	case <-ctx.Done():
	}
	return nil
}

func (s *scriptedConn) Recv() <-chan link.Event { return s.recv }

func (s *scriptedConn) State() link.State { return link.StateTransfer }

func (s *scriptedConn) Stats() *link.Stats { return &s.stats }

func (s *scriptedConn) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	close(s.recv)
	return nil
}

// TestRefusedSelectIsItsOwnLine drives the real master over a scripted peer that
// refuses the select with F_AF_NA_1. This is the peer-independent half of the
// acceptance: whenever the station does answer the select negatively, the
// result line says 否定 rather than 超时.
func TestRefusedSelectIsItsOwnLine(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	peer := newScriptedConn()
	m, err := sdk.NewMaster(ctx, "scripted", sdk.MasterOptions{
		CA:      1,
		Profile: profile.IEC104,
		Fields:  loopbackFields(),
		Timeout: 2 * time.Second,
		// Nothing to initialise: the peer answers what this test asks and
		// nothing else. An unknown step is skipped by Master.Start.
		InitSteps: []station.InitStep{"none"},
		Conn:      peer,
		Logger:    slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatalf("master over a scripted link: %v", err)
	}
	if err := m.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { _ = m.Stop(context.WithoutCancel(ctx)) })

	client := filetransfer.New(m)
	dir := t.TempDir()
	_, err = client.Download(ctx, filetransfer.DownloadRequest{IOA: 31, Dir: dir, Name: "denied.bin"})
	if err == nil {
		t.Fatal("a refused select reported success")
	}
	if !errors.Is(err, station.ErrFileTransfer) {
		t.Fatalf("the error is %v, want one wrapping %v", err, station.ErrFileTransfer)
	}
	r := lastResult(t, client)
	if r.Out != filetransfer.Refused {
		t.Fatalf("the line is %s (%s), want %s", r.Out, r.Detail, filetransfer.Refused)
	}
	if !strings.Contains(r.Detail, "refused") {
		t.Fatalf("the line does not name the refusal: %q", r.Detail)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "denied.bin")); statErr == nil {
		t.Fatal("a refused select wrote a file")
	}
	peer.mu.Lock()
	sels := peer.sels
	peer.mu.Unlock()
	if sels != 1 {
		t.Fatalf("the peer saw %d selects, want 1", sels)
	}
}
