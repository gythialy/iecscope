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

// fileSection is the information-object pane's inspector: the directory the
// station answers, the file to move, and one result line per operation.
func (a *App) fileSection(c *u.Context, p palette) {
	u.Column(c).Width(inspectorWide).Shrink(0).FillHeight().MinHeight(0).
		Background(p.Panel).BorderWidth(0, 0, 0, 1).BorderColor(p.Hairline).
		Padding(12, 12).Gap(6).Children(func() {
		u.Text(c, "文件传输").FontSize(typeTitle).Bold().TextColor(p.Text)
		u.Text(c, "F6.1–F6.3 · F_SC/SR/LS_NA_1").FontSize(typeLabel).TextColor(p.TextMuted)

		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, "IOA").Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.ioa).Width(110).Height(28)
			if b := u.Button(c, "列目录").Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.listFiles()
			}
		})
		a.fileListing(c, p)

		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, "目录").Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.dir).Grow(1).Basis(0).Height(28)
		})
		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			u.Text(c, "文件").Width(40).Shrink(0).FontSize(typeLabel).TextColor(p.TextMuted)
			u.TextInput(c, &a.file.local).Grow(1).Basis(0).Height(28)
		})
		u.Row(c).Height(30).Shrink(0).FillWidth().Children(func() {
			if b := u.Button(c, "下载").Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.download()
			}
			if b := u.Button(c, "上传").Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.upload()
			}
			if b := u.Button(c, "重试").Shrink(0); b.Clicked() && !a.file.busy {
				a.file.busy = true
				go a.retryFile()
			}
		})
		u.Text(c, "下载把「文件」当文件名，留空按 IOA 和时间生成；上传把「文件」当完整路径。").
			FontSize(typeLabel).TextColor(p.TextMuted).SingleLine().Ellipsis("…")

		if msg := a.file.msg; msg != "" {
			u.Text(c, msg).FontSize(typeLabel).TextColor(p.Warning).SingleLine().Ellipsis("…")
		}

		progress := a.files.Progress()
		u.Row(c).Height(18).Shrink(0).FillWidth().Children(func() {
			u.Text(c, progress.Phase.String()).FontSize(typeLabel).Bold().TextColor(p.TextMuted)
			if progress.Total > 0 {
				u.Text(c, fmt.Sprintf(" · %d 字节", progress.Bytes)).FontSize(typeLabel).TextColor(p.TextMuted)
			}
			if progress.Path != "" {
				u.Text(c, " · "+filepath.Base(progress.Path)).FontSize(typeLabel).
					TextColor(p.TextMuted).Shrink(0).SingleLine().Ellipsis("…")
			}
		})
		u.Text(c, "g60870 的传主 API 整文件返回，因此这里只有阶段与字节数，没有百分比；单文件上限 "+
			byteSize(a.files.Limit())+"。").FontSize(typeLabel).TextColor(p.TextMuted).
			SingleLine().Ellipsis("…")

		a.fileResults(c, p)
	})
}

// fileListing draws the directory the station answered. An entry is a button:
// choosing it sets the address the download will select.
func (a *App) fileListing(c *u.Context, p palette) {
	if len(a.file.entries) == 0 {
		u.Text(c, "还没有目录：先按 IOA 列一次。").FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	u.Scroll(c).Height(110).Shrink(0).FillWidth().Children(func() {
		u.Column(c).FillWidth().Children(func() {
			for _, e := range a.file.entries {
				entry := e
				btn := u.ButtonBase(c).Height(22).Shrink(0).FillWidth().Padding(0, 4).Children(func() {
					a.dataCell(c, p, entry.String(), inspectorWide-24)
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
	rows := a.files.Results()
	if len(rows) == 0 {
		u.Text(c, "还没有传输：一次目录、下载或上传各留一条结果。").
			FontSize(typeLabel).TextColor(p.TextMuted)
		return
	}
	if len(rows) > fileResultShown {
		rows = rows[len(rows)-fileResultShown:]
	}
	u.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		u.Text(c, "结果").FontSize(typeLabel).Bold().TextColor(p.TextMuted)
		for _, r := range rows {
			u.Row(c).Height(22).Shrink(0).FillWidth().Children(func() {
				u.Text(c, r.At.Format("15:04:05")).Width(70).Shrink(0).Font("monospace").
					FontSize(typeData).TextColor(p.TextMuted)
				u.Text(c, r.Op).Width(36).Shrink(0).FontSize(typeLabel).TextColor(p.Text)
				u.Text(c, r.Out.String()).Width(60).Shrink(0).FontSize(typeLabel).Bold().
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

// byteSize renders a byte count the way the pane says a limit.
func byteSize(n int) string {
	switch {
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MiB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KiB", n>>10)
	default:
		return fmt.Sprintf("%d 字节", n)
	}
}

// fileIOA parses the address field. Its callers hold the lock: it reads the text
// the frame draws and writes the refusal the frame shows.
func (a *App) fileIOA() (uint32, bool) {
	n, err := strconv.ParseUint(a.file.ioa, 10, 32)
	if err != nil {
		a.file.msg = "IOA 需要整数"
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
		a.file.entries = entries
		a.file.msg = fmt.Sprintf("%d 个文件", len(entries))
		if len(entries) == 0 {
			a.file.msg = "目录是空的：站端答了 NO_DATA"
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
	a.fileNotice(fmt.Sprintf("已下载 %d 字节 → %s", saved.Bytes, saved.Path))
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
		a.fileNotice("上传需要一个本地文件路径")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), fileTimeout)
	defer cancel()

	if err := a.fileClient().Upload(ctx, filetransfer.UploadRequest{IOA: ioa, Path: path}); err != nil {
		a.fileNotice(err.Error())
		return
	}
	a.fileNotice("已上传 " + filepath.Base(path))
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
	a.fileNotice("重试完成")
}
