package ui

// F6.1–F6.3: file transfer, in the information-object pane because that is
// where an operator already is when they need a file off the station.
//
// The pane drives internal/filetransfer, which drives g60870's file-transfer
// master. Three limits are shown where they apply rather than in a manual: the
// master API returns a whole file, so a transfer reports its phase and its octet
// count instead of a percentage it cannot know; the select addresses a file by
// information object address, so a directory entry sets that address; and a
// refused select is only distinguishable from a timeout when the station answers
// F_AF_NA_1 (g60870's own outstation answers F_SC_NA_1 instead).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	u "github.com/egoist/mygo/ui"

	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
)

// fileTimeout bounds one file operation. A file transfer is a multi-frame
// exchange, so it gets more room than a command.
const fileTimeout = 60 * time.Second

// fileResultShown is how many result lines the pane lists. The client keeps
// more; the pane shows what an operator can read without scrolling.
const fileResultShown = 6

// fileForm is the section's state: what the operator typed, the directory the
// station answered, and the wording of the last local refusal.
type fileForm struct {
	ioa     string
	local   string
	dir     string
	entries []filetransfer.Entry

	msg  string
	busy bool
}

func newFileForm() fileForm {
	dir := ""
	if home, err := os.UserHomeDir(); err == nil {
		dir = home
	}
	return fileForm{ioa: "1", dir: dir}
}

// fileClient points the transfer client at the live master and returns it. The
// client holds no master of its own: a session that is not connected must make
// the pane say so instead of transferring into a void.
func (a *App) fileClient() *filetransfer.Client {
	// The nil case is spelled out: a nil *sdk.Master stored in the interface is
	// not nil, and calling it would panic instead of reporting a refusal.
	if m := a.Sess.Master(); m != nil {
		a.files.SetMaster(m)
	} else {
		a.files.SetMaster(nil)
	}
	return a.files
}

// fileSection is the file-transfer page: the directory the station answers, the
// file to move, and one result line per operation.
func (a *App) fileSection(c *u.Context, p palette) {
	l := a.language()
	col := u.Column(c).Grow(1).Basis(0).FillHeight().MinHeight(0).Background(p.Panel).
		Padding(12, 12).Gap(6)
	col.Children(func() {
		u.Text(c, i18n.T(l, i18n.FilesTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
		u.Text(c, "F6.1–F6.3 · F_SC/SR/LS_NA_1").FontSize(typeLabel).TextColor(p.TextMuted)

		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, "IOA").Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.ioa).Width(110).Height(28)
			if b := u.Button(c, i18n.T(l, i18n.ActionListDir)).Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.listFiles()
			}
		})
		a.fileListing(c, p)

		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, i18n.T(l, i18n.FieldDirectory)).Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.dir).Grow(1).Basis(0).Height(28)
		})
		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, i18n.T(l, i18n.FieldFile)).Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.local).Grow(1).Basis(0).Height(28)
		})
		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			if b := u.Button(c, i18n.T(l, i18n.ActionDownload)).Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.download()
			}
			if b := u.Button(c, i18n.T(l, i18n.ActionUpload)).Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.upload()
			}
			if b := u.Button(c, i18n.T(l, i18n.ActionRetry)).Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.retryFile()
			}
		})
		u.Text(c, i18n.T(l, i18n.FilesUsage)).
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")

		if msg := a.file.msg; msg != "" {
			u.Text(c, msg).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
		}

		progress := a.files.Progress()
		u.Row(c).Height(18).Shrink(0).FillWidth().Children(func() {
			u.Text(c, transferPhase(a.language(), progress.Phase)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			if progress.Total > 0 {
				u.Text(c, " "+i18n.Tf(l, i18n.FilesBytes, progress.Bytes)).FontSize(typeLabel).TextColor(p.TextMuted)
			}
			if progress.Path != "" {
				u.Text(c, " · "+filepath.Base(progress.Path)).FontSize(typeLabel).
					TextColor(p.TextMuted).Shrink(0).SingleLine().Ellipsis("…")
			}
		})
		u.Text(c, i18n.Tf(l, i18n.FilesNote, byteSize(l, a.files.Limit()))).
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")

		a.fileResults(c, p)
	})
}

// fileListing draws the directory the station answered. An entry is a button:
// choosing it sets the address the download will select.
func (a *App) fileListing(c *u.Context, p palette) {
	if len(a.file.entries) == 0 {
		u.Text(c, i18n.T(a.language(), i18n.FilesEmptyDir)).FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	u.Scroll(c).Height(110).Shrink(0).FillWidth().Children(func() {
		u.Column(c).FillWidth().Children(func() {
			for _, e := range a.file.entries {
				entry := e
				btn := u.ButtonBase(c).Height(22).Shrink(0).FillWidth().Padding(0, 4).Children(func() {
					a.dataCell(c, p, fileEntry(a.language(), entry), inspectorWide-24)
				})
				if btn.Clicked() {
					a.file.ioa = strconv.FormatUint(uint64(entry.IOA), 10)
				}
			}
		})
	})
}

// fileResults draws the client's result lines, newest last.
func (a *App) fileResults(c *u.Context, p palette) {
	l := a.language()
	rows := a.files.Results()
	if len(rows) == 0 {
		u.Text(c, i18n.T(l, i18n.FilesEmptyRun)).
			FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	if len(rows) > fileResultShown {
		rows = rows[len(rows)-fileResultShown:]
	}
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		u.Text(c, i18n.T(l, i18n.ColResult)).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
		for _, r := range rows {
			u.Row(c).Height(22).Shrink(0).FillWidth().Children(func() {
				u.Text(c, r.At.Format("15:04:05")).Width(70).Shrink(0).Font("monospace").
					FontSize(typeData).TextColor(p.TextMuted)
				u.Text(c, r.Op).Width(36).Shrink(0).FontSize(typeLabel).TextColor(p.Text)
				u.Text(c, fileOutcome(a.language(), r.Out)).Width(60).Shrink(0).FontSize(typeLabel).Bold().
					TextColor(fileOutcomeInk(r.Out, p))
				u.Text(c, r.Detail).FontSize(typeData).TextColor(p.TextMuted).Grow(1).
					SingleLine().Ellipsis("…")
			})
		}
	})
}

// fileOutcomeInk colours one result line by what it says. A checksum failure
// and a refusal are errors; a timeout is a warning, because the link is usually
// still there.
func fileOutcomeInk(o filetransfer.Outcome, p palette) u.Color {
	switch o {
	case filetransfer.OK:
		return p.Success
	case filetransfer.TimedOut:
		return p.Warning
	default:
		return p.Danger
	}
}

// byteSize renders a byte count the way the pane says a limit. MiB and KiB are
// units, not words: only a count of bytes is spelled out, so only that branch
// reads the catalogue.
func byteSize(l i18n.Lang, n int) string {
	switch {
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MiB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KiB", n>>10)
	default:
		return i18n.Tf(l, i18n.FilesSize, n)
	}
}

// fileIOA parses the address field. Its callers hold the lock: it reads the text
// the frame draws and writes the refusal the frame shows.
func (a *App) fileIOA() (uint32, bool) {
	n, err := strconv.ParseUint(a.file.ioa, 10, 32)
	if err != nil {
		a.file.msg = i18n.T(a.language(), i18n.ErrIOA)
		return 0, false
	}
	return uint32(n), true
}

// endFile clears the pane's busy flag and asks for the frame that shows what the
// operation found. Every transfer goroutine ends here, so the one write that says
// "not busy any more" happens in one place, under the lock.
func (a *App) endFile() {
	a.mu.Lock()
	a.file.busy = false
	a.mu.Unlock()
	a.redraw()
}

// fileNotice puts one line of wording on the pane, under the lock.
func (a *App) fileNotice(msg string) {
	a.mu.Lock()
	a.file.msg = msg
	a.mu.Unlock()
}

// fileNoticef is fileNotice for a catalogue message. The language is read under
// the same lock that stores the line, so a switch mid-transfer cannot race it.
func (a *App) fileNoticef(k i18n.Key, args ...any) {
	a.mu.Lock()
	a.file.msg = i18n.Tf(a.language(), k, args...)
	a.mu.Unlock()
}

// listFiles reads the station's directory. It runs off the UI thread: the address
// is read under the lock, the transfer happens without it, and the answer is
// stored under it again.
func (a *App) listFiles() {
	defer a.endFile()

	a.mu.Lock()
	ioa, ok := a.fileIOA()
	a.mu.Unlock()
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), fileTimeout)
	defer cancel()

	entries, err := a.fileClient().Directory(ctx, ioa)

	a.mu.Lock()
	if err != nil {
		// A failed read leaves the listing that is on screen alone: it is still
		// what the station answered last time.
		a.file.msg = err.Error()
	} else {
		l := a.language()
		a.file.entries = entries
		a.file.msg = i18n.Tf(l, i18n.FilesCount, len(entries))
		if len(entries) == 0 {
			a.file.msg = i18n.T(l, i18n.FilesEmpty)
		}
	}
	a.mu.Unlock()
}

// download fetches the file at the typed address into the typed directory.
func (a *App) download() {
	defer a.endFile()

	a.mu.Lock()
	ioa, ok := a.fileIOA()
	req := filetransfer.DownloadRequest{IOA: ioa, Dir: a.file.dir, Name: a.file.local}
	a.mu.Unlock()
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), fileTimeout)
	defer cancel()

	saved, err := a.fileClient().Download(ctx, req)
	if err != nil {
		a.fileNotice(err.Error())
		return
	}
	a.fileNoticef(i18n.NoticeDownloaded, saved.Bytes, saved.Path)
}

// upload sends the typed local file to the typed address.
func (a *App) upload() {
	defer a.endFile()

	a.mu.Lock()
	ioa, ok := a.fileIOA()
	path := a.file.local
	a.mu.Unlock()
	if !ok {
		return
	}
	if path == "" {
		a.fileNoticef(i18n.ErrUploadPath)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), fileTimeout)
	defer cancel()

	if err := a.fileClient().Upload(ctx, filetransfer.UploadRequest{IOA: ioa, Path: path}); err != nil {
		a.fileNotice(err.Error())
		return
	}
	a.fileNoticef(i18n.NoticeUploaded, filepath.Base(path))
}

// retryFile re-issues the last transfer: a checksum failure is retried from
// here rather than by rebuilding the request. The request the client keeps is its
// own field, read under the client's lock, so there is nothing to snapshot here.
func (a *App) retryFile() {
	defer a.endFile()
	ctx, cancel := context.WithTimeout(context.Background(), fileTimeout)
	defer cancel()

	if err := a.fileClient().Retry(ctx); err != nil {
		a.fileNotice(err.Error())
		return
	}
	a.fileNoticef(i18n.NoticeRetried)
}

// filesPanel is the rail's file-transfer page: the section fills the pane, and
// the replay controls sit beside it. Replay used to live on the ledger's filter
// bar, which the canvas keeps for CA/IOA and the pause.
func (a *App) filesPanel(c *u.Context, p palette) {
	l := a.language()
	u.Row(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		a.fileSection(c, p)
		u.Column(c).Width(inspectorWide).Shrink(0).FillHeight().
			Background(p.Panel).BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).
			Padding(12, 12).Gap(8).Children(func() {
			u.Text(c, i18n.T(l, i18n.ReplayTitle)).FontSize(typeTitle).Bold().TextColor(p.Text)
			a.replayControls(c, p)
			if a.replay.msg != "" {
				u.Text(c, a.replay.msg).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
			}
		})
	})
}
