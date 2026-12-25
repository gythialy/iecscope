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
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"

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
// station answered, and the wording of the last local refusal. Guarded by
// fileMu: painters run inside drawFrame, which already holds a.mu, so the
// dedicated lock is the one every reader may take — drawFrame's comment says
// a pane helper never takes a.mu itself. busy alone lives under busyMu.
type fileForm struct {
	ioa     string
	local   string
	dir     string
	entries []filetransfer.Entry

	msg  string
	busy bool
}

// fileBusyNow reads the pane's busy flag under its own lock.
func (a *App) fileBusyNow() bool {
	a.busyMu.Lock()
	defer a.busyMu.Unlock()
	return a.file.busy
}

// setFileBusy writes the pane's busy flag under its own lock.
func (a *App) setFileBusy(v bool) {
	a.busyMu.Lock()
	a.file.busy = v
	a.busyMu.Unlock()
}

// fileMsgNow reads the pane's notice line under fileMu.
func (a *App) fileMsgNow() string {
	a.fileMu.Lock()
	defer a.fileMu.Unlock()
	return a.file.msg
}

// setFileMsg writes the pane's notice line under fileMu.
func (a *App) setFileMsg(msg string) {
	a.fileMu.Lock()
	a.file.msg = msg
	a.fileMu.Unlock()
}

// fileEntriesNow copies the answered directory under fileMu, so a painter
// iterating it cannot race the goroutine that replaces it.
func (a *App) fileEntriesNow() []filetransfer.Entry {
	a.fileMu.Lock()
	defer a.fileMu.Unlock()
	out := make([]filetransfer.Entry, len(a.file.entries))
	copy(out, a.file.entries)
	return out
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
	if m := a.link().Master(); m != nil {
		a.files.SetMaster(m)
	} else {
		a.files.SetMaster(nil)
	}
	return a.files
}

// fileSection is the file-transfer page: the card's head, the transfer form,
// the directory the station answered and one result line per operation.
//
// The whole column is one card (difference 6-1): the pane used to draw itself
// as a bare paneBody on the page ground, which is not what the board draws —
// Files-A is a card like the objects table's, so it takes the same shell
// (paneCard) and the same titled band as its head.
func (a *App) fileSection(p palette) {
	l := a.language()
	paneCard(p, s.Grow(1), s.Basis(0), s.MinHeight(0), s.MinWidth(0)).Children(func() {
		// 卡头: the transfer's name, its direction filter and the two actions
		// that act on the whole history — 导出 and 清空 stay at the head's right
		// edge as the compact .tb controls the boards draw them as.
		paneTitleBand(p,
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline),
			s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
		).Children(func() {
			u.Text(i18n.T(l, i18n.FilesTitle)).Style(
				s.FontSize(typeTitle), s.FontWeight(s.Bold), s.TextColor(p.Text))
			// 全部方向 is a filter, so it is a chip rather than a button: the
			// board draws it as the .pill every other filter criterion uses.
			// One press cycles the four states — a dropdown this toolkit does
			// not have would be three presses more for the same four.
			chipInk := p.TextMuted
			if a.fileDir != "" {
				chipInk = p.Accent
			}
			dir := pillButton(p, fileDirLabel(l, a.fileDir), chipInk, s.NoShrink(true))
			dir.OnClick(func() {
				a.mu.Lock()
				a.fileDir = nextFileDir(a.fileDir)
				a.mu.Unlock()
				a.redraw()
			})
			u.Row().Style(s.Grow(1), s.Basis(0))
			exp := tbButton(p, iconExport, i18n.T(l, i18n.FilesExport))
			exp.OnClick(func() { a.exportFileResults() })
			clr := tbButton(p, iconTrash, i18n.T(l, i18n.ActionClear))
			clr.OnClick(func() {
				a.files.Clear()
				a.redraw()
			})
		})

		// 传输表单行: the three fields and the three verbs of one transfer on
		// one line (difference 6-2). 列目录 / 下载 / 上传 belong to this row and
		// stay on it: they are what the form does, not what the head does.
		formRow(s.Width(s.Percent(100)), s.Padding(0, 12), s.Gap(8),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.Hairline)).Children(func() {
			fileFormField(p, "IOA", a.textCell(&a.file.ioa, "file.ioa"), false)
			fileFormField(p, i18n.T(l, i18n.FieldDirectory),
				a.textCell(&a.file.dir, "file.dir"), true)
			fileFormField(p, i18n.T(l, i18n.FieldFile),
				a.textCell(&a.file.local, "file.local"), true)
			list := btn(i18n.T(l, i18n.ActionListDir)).Style(s.NoShrink(true))
			list.OnClick(func() {
				if a.fileBusyNow() {
					return
				}
				a.setFileBusy(true)
				go a.listFiles()
			})
			down := btn(i18n.T(l, i18n.ActionDownload)).Style(s.NoShrink(true))
			down.OnClick(func() {
				if a.fileBusyNow() {
					return
				}
				a.setFileBusy(true)
				go a.download()
			})
			up := btn(i18n.T(l, i18n.ActionUpload)).Style(s.NoShrink(true))
			up.OnClick(func() {
				if a.fileBusyNow() {
					return
				}
				a.setFileBusy(true)
				go a.upload()
			})
		})

		u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
			s.Width(s.Percent(100)), s.Padding(12), s.Gap(6)).Children(func() {
			u.Text(i18n.T(l, i18n.FilesHint)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))

			a.fileListing(p)

			if msg := a.fileMsgNow(); msg != "" {
				u.Text(msg).Style(s.FontSize(typeLabel), s.TextColor(p.Warning),
					s.SingleLine(true), s.Ellipsis("…"))
			}

			// The progress reads the transfer as it stands now, on the frame
			// counter: keeping it in filesBodyKey remade the pane body on every
			// chunk, which drops a press that lands between two of them.
			meterLine().Children(func() {
				u.Text(func() string {
					_ = a.tick.Get()
					return transferPhase(l, a.files.Progress().Phase)
				}).Style(s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
				u.Text(func() string {
					_ = a.tick.Get()
					if p := a.files.Progress(); p.Total > 0 {
						return " " + i18n.Tf(l, i18n.FilesBytes, p.Bytes)
					}
					return ""
				}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted))
				u.Text(func() string {
					_ = a.tick.Get()
					if p := a.files.Progress(); p.Path != "" {
						return " · " + filepath.Base(p.Path)
					}
					return ""
				}).Style(s.FontSize(typeLabel), s.TextColor(p.TextMuted),
					s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"))
			})

			a.fileResults(p)
		})
	})
}

// fileFormField is one labelled field of the transfer row: the label the board
// writes inline in front of the input (.field-inline) and the field itself.
// grow says which side of the pair takes the row's slack — a directory and a
// file name are long and fill it, the address is short and keeps its width.
func fileFormField(p palette, label string, cell *u.Signal[string], grow bool) {
	rowAttrs := []s.Attr{s.Gap(6), s.Align(s.Center)}
	inAttrs := []s.Attr{s.Width(110)}
	if grow {
		rowAttrs = append(rowAttrs, s.Grow(1), s.Basis(0), s.MinWidth(0))
		inAttrs = []s.Attr{s.Grow(1), s.Basis(0), s.MinWidth(0)}
	} else {
		rowAttrs = append(rowAttrs, s.NoShrink(true))
	}
	u.Row().Style(rowAttrs...).Children(func() {
		u.Text(label).Style(s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		fieldInput(cell, inAttrs...)
	})
}

// fileListing draws the directory the station answered. An entry is a button:
// choosing it sets the address the download will select.
func (a *App) fileListing(p palette) {
	l := a.language()
	entries := a.fileEntriesNow()
	if len(entries) == 0 {
		// With no master the listing cannot start, so the line names the
		// connection. An empty directory under a master needs no second word:
		// the List action records its own result line.
		if a.link().Master() == nil {
			u.Text(i18n.T(l, i18n.ErrFileNoMaster)).Style(
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
		}
		return
	}
	listBox().Children(func() {
		u.Column().Style(s.Width(s.Percent(100))).Children(func() {
			for i, e := range entries {
				entry := e
				btn := entryRow(s.Padding(0, 4))
				// The first entry carries Files.Entry.1; the newest
				// carries Files.Entry.New. The ids ride the button, not
				// the text inside it: a run inside a button is folded
				// into the button's name and its own description is
				// never read. Each call adds a line: on a one-entry
				// listing both ids are read, as the contract's two
				// steps name the same row.
				if i == 0 {
					btn.Description(ObsFilesEntry1)
				}
				if i == len(entries)-1 {
					btn.Description(ObsFilesEntryNew)
				}
				btn.Children(func() {
					// The text is the entry's name: with no Label of its
					// own, the button reads its children's text as its
					// name — which is what the steps ask for.
					u.Text(fileEntry(l, entry)).Style(
						s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
						s.Width(inspectorWide-24), s.NoShrink(true), s.SingleLine(true), s.Ellipsis("…"))
				})
				btn.OnClick(func() {
					a.file.ioa = strconv.FormatUint(uint64(entry.IOA), 10)
					a.textCell(&a.file.ioa, "file.ioa").Set(a.file.ioa)
				})
			}
		})
	})
}

// fileResults draws the client's result lines, newest last.
func (a *App) fileResults(p palette) {
	l := a.language()
	all := a.files.Results()
	rows := all
	if a.fileDir != "" {
		rows = nil
		for _, r := range all {
			// Op is the direction: the client records 目录/下载/上传 for it.
			if r.Op == a.fileDir {
				rows = append(rows, r)
			}
		}
	}
	// No early return on an empty list: the board draws the table's header and the
	// 传输参数 block whether or not a transfer has run, and an empty screen is a
	// screen with no columns — the operator cannot tell "nothing yet" from "this
	// window cannot do it". The empty sentence goes in the body instead.
	if len(rows) > fileResultShown {
		rows = rows[len(rows)-fileResultShown:]
	}
	u.Column().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100))).Children(func() {
		// The board's seven columns. 文件 / 大小 / 向 / 状态 / 进度 / 对端 / 备注 —
		// the four that were missing are the ones that say which transfer this was:
		// without them the list is a log of outcomes with no subjects.
		headBand(p, s.Padding(0, 8)).Children(func() {
			u.Text(i18n.T(l, i18n.FilesColFile)).Style(
				s.Width(140), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.FilesColSize)).Style(
				s.Width(64), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.ColDir)).Style(
				s.Width(32), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.ColResult)).Style(
				s.Width(60), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.FilesColProgress)).Style(
				s.Width(60), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.FilesColPeer)).Style(
				s.Width(120), s.NoShrink(true), s.FontSize(typeLabel),
				s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
			u.Text(i18n.T(l, i18n.FilesColNote)).Style(
				s.FontSize(typeLabel), s.FontWeight(s.Bold),
				s.TextColor(p.TextMuted), s.Grow(1), s.Basis(0), s.MinWidth(0))
		})
		for _, r := range rows {
			a.fileResultRow(p, l, r)
		}

		// The board's summary: how many transfers the history holds, how many
		// finished and how many did not. 排队 is not modelled (the client has no
		// queue), so it is not invented; 传输中 is the one in flight.
		done, failed := 0, 0
		for _, r := range all {
			if r.Out == filetransfer.OK {
				done++
			} else {
				failed++
			}
		}
		line := i18n.Tf(l, i18n.FilesSummary, len(all), done, failed)
		if _, ok := lastFailed(all); ok {
			line += i18n.T(l, i18n.FilesRetryable)
		}
		if a.fileBusyNow() {
			line += i18n.Tf(l, i18n.FilesTransferring, 1)
		}
		u.Text(line).Style(s.Padding(6, 8), s.FontSize(typeLabel),
			s.TextColor(p.TextMuted), s.SingleLine(true), s.Ellipsis("…"))
	})
}

// fileCard is one card of the file screen's rail: a caption and the readings
// under it (the boards' .sec / .sec-h). The three cards are the rail's whole
// content, top to bottom: 传输参数, 当前失败, 回放.
func fileCard(p palette, title string, rows func()) {
	surfaceCard(p, s.Width(s.Percent(100)), s.NoShrink(true),
		s.Padding(12), s.Gap(8)).Children(func() {
		u.Text(title).Style(
			s.FontSize(typeLabel), s.FontWeight(s.Bold), s.TextColor(p.TextMuted))
		rows()
	})
}

// fileParamsCard is the rail's 传输参数 card. The protocol exposes one number
// here, the file size limit, and that is what it shows: 块大小 and 校验 are the
// frame's own constants in g60870's file transfer, not values this window chose,
// so a card that printed them would be reciting the library rather than
// reporting a setting the operator can change. The card is drawn with the limit
// and says so, instead of inventing two rows to match the picture.
func (a *App) fileParamsCard(p palette, l i18n.Lang) {
	fileCard(p, i18n.T(l, i18n.FilesParams), func() {
		// 目录 is the one the operator set: in this window a transfer addresses a
		// file by IOA, and the directory is where a download lands.
		u.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			u.Text(i18n.T(l, i18n.FieldDirectory)).Style(
				s.Width(72), s.NoShrink(true),
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Text(a.file.dir).Style(
				s.Grow(1), s.Basis(0), s.MinWidth(0),
				s.FontSize(typeData), s.TextColor(p.Text),
				s.SingleLine(true), s.Ellipsis("…"))
		})
		u.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			u.Text(i18n.T(l, i18n.FilesColSize)).Style(
				s.Width(72), s.NoShrink(true),
				s.FontSize(typeLabel), s.TextColor(p.TextMuted))
			u.Text(byteSize(l, a.files.Limit())).Style(
				s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text))
		})
	})
}

// fileFailureCard is the rail's 当前失败 card: the newest transfer that did not
// succeed, why, and the one action that belongs to that row.
//
// 重试该段 lives here rather than on the form row (difference 6-1): it re-issues
// the last request, so it is the failed row's verb, not the screen's. The card
// is always drawn — the rail is three cards — and the action stands even when
// there is nothing to retry, which is a refusal the client itself records
// (ErrNothingToRetry) rather than a control that comes and goes.
func (a *App) fileFailureCard(p palette, l i18n.Lang) {
	fileCard(p, i18n.T(l, i18n.FilesCurrentFailure), func() {
		if last, ok := lastFailed(a.files.Results()); ok {
			u.Text(last.Target+" · "+a.fileResultDetail(last.Detail)).Style(
				s.FontSize(typeLabel), s.TextColor(p.Danger),
				s.SingleLine(true), s.Ellipsis("…"))
		}
		// 重试该段: the master API re-issues the whole last request, segment
		// by segment, from the pane. The label is the board's (Files-A says
		// 「可点该行重试，不必重传整个文件」); the granularity a segment could
		// want is the library's, which retries the operation, not one frame.
		retry := btn(i18n.T(l, i18n.FilesRetrySegment)).Style(s.NoShrink(true))
		retry.OnClick(func() {
			if a.fileBusyNow() {
				return
			}
			a.setFileBusy(true)
			go a.retryFile()
		})
	})
}

// fileReplayCard is the rail's 回放 card: a recording, its speed, the control
// that plays it and how many frames it replayed. Replay used to live on the
// ledger's filter bar, which the canvas keeps for CA/IOA and the pause; it is
// this card now.
func (a *App) fileReplayCard(p palette, l i18n.Lang) {
	fileCard(p, i18n.T(l, i18n.ReplayTitle), func() {
		a.replayControls(p)
		if a.replay.msg != "" {
			u.Text(a.replay.msg).Style(s.FontSize(typeLabel),
				s.TextColor(p.Warning), s.SingleLine(true), s.Ellipsis("…"))
		}
		if a.replay.done {
			u.Text(observableText(l, ObsReplayFrameCount, a.replay.frames)).Description(ObsReplayFrameCount).Style(
				s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
				s.SingleLine(true), s.Ellipsis("…"))
		}
	})
}

// fileDirOrder is the cycle of the direction filter: every operation, then each
// one the client records. The empty string is 全部方向.
var fileDirOrder = []string{"", filetransfer.OpDownload, filetransfer.OpUpload, filetransfer.OpDirectory}

// nextFileDir is the next state of the filter.
func nextFileDir(dir string) string {
	for i, d := range fileDirOrder {
		if d == dir {
			return fileDirOrder[(i+1)%len(fileDirOrder)]
		}
	}
	return ""
}

// fileDirLabel names a filter state, the board's 全部方向 for the resting one.
func fileDirLabel(l i18n.Lang, dir string) string {
	switch dir {
	case filetransfer.OpDownload:
		return i18n.T(l, i18n.ActionDownload)
	case filetransfer.OpUpload:
		return i18n.T(l, i18n.ActionUpload)
	case filetransfer.OpDirectory:
		return i18n.T(l, i18n.ActionListDir)
	}
	return i18n.T(l, i18n.FilesDirAll)
}

// lastFailed is the newest result that did not succeed, and whether there was
// one. The history is oldest-first, so the scan runs backwards.
func lastFailed(rows []filetransfer.Result) (filetransfer.Result, bool) {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Out != filetransfer.OK {
			return rows[i], true
		}
	}
	return filetransfer.Result{}, false
}

// fileOutcomeInk colours one result line by what it says. A checksum failure
// and a refusal are errors; a timeout is a warning, because the link is usually
// still there.
func fileOutcomeInk(o filetransfer.Outcome, p palette) s.Color {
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

// fileIOA parses the address field. Its callers hold a.mu (the ioa text is
// the frame's); the refusal itself is written under fileMu, the msg guard.
func (a *App) fileIOA() (uint32, bool) {
	n, err := strconv.ParseUint(a.file.ioa, 10, 32)
	if err != nil {
		a.setFileMsg(i18n.T(a.language(), i18n.ErrIOA))
		return 0, false
	}
	return uint32(n), true
}

// endFile clears the pane's busy flag and asks for the frame that shows what the
// operation found. Every transfer goroutine ends here, so the one write that says
// "not busy any more" happens in one place, under the lock.
func (a *App) endFile() {
	a.setFileBusy(false)
	a.redraw()
}

// fileErrText maps a transfer error onto the pane's wording: the
// no-connected-master refusal is the one case every operation shares, and
// its raw engine sentence must not reach the screen untranslated.
// fileResultDetail localizes a stored result detail for display: the
// record keeps the engine's raw sentence (CSV export, tests), the pane
// shows the mapped wording for the one shared refusal.
func (a *App) fileResultDetail(detail string) string {
	if detail == filetransfer.ErrNoMaster.Error() {
		return i18n.T(a.language(), i18n.ErrFileNoMaster)
	}
	return detail
}

func (a *App) fileErrText(err error) string {
	if errors.Is(err, filetransfer.ErrNoMaster) {
		return i18n.T(a.language(), i18n.ErrFileNoMaster)
	}
	return err.Error()
}

// fileNotice puts one line of wording on the pane, under fileMu.
func (a *App) fileNotice(msg string) {
	a.setFileMsg(msg)
}

// fileNoticef is fileNotice for a catalogue message. The wording is made
// under fileMu, so a switch mid-transfer cannot race the stored line.
func (a *App) fileNoticef(k i18n.Key, args ...any) {
	a.fileMu.Lock()
	a.file.msg = i18n.Tf(a.language(), k, args...)
	a.fileMu.Unlock()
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

	a.fileMu.Lock()
	if err != nil {
		// A failed read leaves the listing on screen alone, but the failure
		// is still recorded: Directory already noted it (note/do), so the
		// result row, failure block and CSV carry it — only the notice is
		// set here, never a second row. (The earlier e2e claim that List
		// "already noted" hid that the UI wrote msg only; the client did
		// record — both halves now stand in code, not in a ledger claim.)
		a.file.msg = a.fileErrText(err)
	} else {
		l := a.language()
		a.file.entries = entries
		a.file.msg = i18n.Tf(l, i18n.FilesCount, len(entries))
		if len(entries) == 0 {
			a.file.msg = i18n.T(l, i18n.FilesEmpty)
		}
	}
	a.fileMu.Unlock()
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
		a.fileNotice(a.fileErrText(err))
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
		a.fileNotice(a.fileErrText(err))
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
		a.fileNotice(a.fileErrText(err))
		return
	}
	a.fileNoticef(i18n.NoticeRetried)
}

// exportFileResults writes the transfer history as CSV beside the home
// directory and says where. The header is fixed so a column can be read by
// name; the outcome is the client's own word for it.
func (a *App) exportFileResults() {
	rows := a.files.Results()
	if len(rows) == 0 {
		// An empty history writes no file: the results table already counts the
		// zero, so a second line would only repeat it.
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		a.fileNotice(a.fileErrText(err))
		a.redraw()
		return
	}
	path := filepath.Join(home, "iecscope-files-"+time.Now().Format("20060102-150405")+".csv")
	f, err := os.Create(path)
	if err != nil {
		a.fileNotice(a.fileErrText(err))
		a.redraw()
		return
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"at", "op", "target", "outcome", "detail", "took"})
	for _, r := range rows {
		_ = w.Write([]string{
			r.At.UTC().Format(time.RFC3339Nano), r.Op, r.Target,
			r.Out.String(), r.Detail, r.Took.String(),
		})
	}
	w.Flush()
	flushErr := w.Error()
	closeErr := f.Close()
	if flushErr == nil {
		flushErr = closeErr
	}
	if flushErr != nil {
		a.fileNotice(flushErr.Error())
	} else {
		a.fileNoticef(i18n.NoticeExport, path)
	}
	a.redraw()
}

// filesPanel is the rail's file-transfer page: the transfer card fills the
// pane, and the three cards of the board's .fside stand beside it —
// 传输参数, 当前失败, 回放. Replay used to live on the ledger's filter bar,
// which the canvas keeps for CA/IOA and the pause.
func (a *App) filesPanel(p palette) {
	l := a.language()
	u.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0),
		s.Width(s.Percent(100)), s.Padding(12), s.Gap(12)).Children(func() {
		a.fileSection(p)
		// The rail keeps no fill of its own: the cards are the surface, and the
		// page ground shows between them (paneFill lets the surface behind it
		// through).
		paneFill(s.Width(inspectorWide), s.NoShrink(true), s.MinHeight(0),
			s.Gap(12)).Children(func() {
			a.fileParamsCard(p, l)
			a.fileFailureCard(p, l)
			a.fileReplayCard(p, l)
		})
	})
}

// fileResultRow is one transfer in the board's seven columns.
//
// 进度 is one value for a finished transfer — 100 % for an OK, — for a failure —
// because the API reports a file as one operation: the frames carry a whole file,
// and a percentage while it runs would be invented. What is honest is the outcome
// and how long it took, which is what the note carries.
func (a *App) fileResultRow(p palette, l i18n.Lang, r filetransfer.Result) {
	progress := "—"
	if r.Out == filetransfer.OK {
		progress = "100 %"
	}
	listRow(s.Width(s.Percent(100)), s.Padding(0, 8),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(p.Hairline)).Children(func() {
		u.Text(r.Target).Style(s.Width(140), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.Text),
			s.SingleLine(true), s.Ellipsis("…"))
		// The size is the byte count the transfer moved, from its detail line:
		// the result carries no separate size field, and a column of dashes would
		// be a column nobody can use.
		u.Text(sizeOfResult(r)).Style(s.Width(64), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
		u.Text(r.Op).Style(s.Width(32), s.NoShrink(true),
			s.FontSize(typeLabel), s.TextColor(p.Text))
		outcome := u.Text(fileOutcome(l, r.Out)).Style(
			s.Width(60), s.NoShrink(true), s.FontSize(typeLabel),
			s.FontWeight(s.Bold), s.TextColor(fileOutcomeInk(r.Out, p)))
		// The newest row of its kind carries the flow's id: a download's
		// checksum word (S24.2) and an upload's refusal (S24.3). Older rows
		// keep their own words only, so one screen never announces two
		// verdicts for the same operation.
		if newest := a.files.Results(); len(newest) > 0 {
			last := newest[len(newest)-1]
			if r.Op == filetransfer.OpDownload && r.Out == filetransfer.OK &&
				r.At.Equal(last.At) && r.Target == last.Target {
				outcome.Description(ObsFilesChecksum)
			}
			if r.Op == filetransfer.OpUpload && r.Out == filetransfer.Refused &&
				r.At.Equal(last.At) && r.Target == last.Target {
				outcome.Description(ObsFilesUploadResult)
			}
		}
		u.Text(progress).Style(s.Width(60), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted))
		u.Text(peerOfResult(r)).Style(s.Width(120), s.NoShrink(true),
			s.Font("monospace"), s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.SingleLine(true), s.Ellipsis("…"))
		u.Text(a.fileResultDetail(r.Detail)).Style(
			s.FontSize(typeData), s.TextColor(p.TextMuted),
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	})
}

// sizeOfResult is the transfer's size, when its detail line names one.
//
// The result has no size field: the transfer's detail is where the byte count is
// written ("512 B", "4.2 KB", "—"). Reading it back is a scan of the one string
// the operation already produced, which is better than a column that never fills.
func sizeOfResult(r filetransfer.Result) string {
	for _, f := range strings.Fields(r.Detail) {
		if strings.HasSuffix(f, "B") && f != "B" {
			return f
		}
	}
	return "—"
}

// peerOfResult is who the transfer went to, when the note names it.
func peerOfResult(r filetransfer.Result) string {
	if r.Target != "" {
		return r.Target
	}
	return "—"
}
