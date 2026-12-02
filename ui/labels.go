package ui

import (
	"github.com/gythialy/iecscope/internal/filetransfer"
	"github.com/gythialy/iecscope/internal/i18n"
	"github.com/gythialy/iecscope/internal/session"
)

// The labels below turn an enum into words. They live here rather than on the
// type's String method because the same value is also written to a log, where
// one language is enough, and drawn in a window, where it is not.

// commandOutcome names what a command did.
func commandOutcome(l i18n.Lang, o session.Outcome) string {
	switch o {
	case session.Succeeded:
		return i18n.T(l, i18n.ResultSucceeded)
	case session.Refused:
		return i18n.T(l, i18n.ResultRefused)
	case session.TimedOut:
		return i18n.T(l, i18n.ResultTimedOut)
	}
	return i18n.T(l, i18n.ResultFailed)
}

// resultKind names a session result. Kinds the session does not name itself —
// the control commands — already arrive in the window's language and pass
// through.
func resultKind(l i18n.Lang, kind string) string {
	switch kind {
	case session.KindInterrogate:
		return i18n.T(l, i18n.ResultKindInterrogate)
	case session.KindRead:
		return i18n.T(l, i18n.ResultKindRead)
	case session.KindClockSync:
		return i18n.T(l, i18n.ResultKindClockSync)
	case session.KindBuildSend:
		return i18n.T(l, i18n.ResultKindBuildSend)
	case session.KindCounter:
		return i18n.T(l, i18n.ResultKindCounter)
	case session.KindParamRead:
		return i18n.T(l, i18n.ResultKindParamRead)
	case session.KindParamWrite:
		return i18n.T(l, i18n.ResultKindParamWrite)
	case session.KindParamActivate:
		return i18n.T(l, i18n.ResultKindParamActivate)
	}
	return kind
}

// fileOutcome names what a transfer did.
func fileOutcome(l i18n.Lang, o filetransfer.Outcome) string {
	switch o {
	case filetransfer.OK:
		return i18n.T(l, i18n.ResultSucceeded)
	case filetransfer.Refused:
		return i18n.T(l, i18n.ResultRefused)
	case filetransfer.TimedOut:
		return i18n.T(l, i18n.ResultTimedOut)
	case filetransfer.ChecksumFailed:
		return i18n.T(l, i18n.ResultChecksumFailed)
	}
	return i18n.T(l, i18n.ResultFailed)
}

// transferPhase names where a transfer is.
func transferPhase(l i18n.Lang, p filetransfer.Phase) string {
	switch p {
	case filetransfer.PhaseListing:
		return i18n.T(l, i18n.PhaseListing)
	case filetransfer.PhaseDownloading:
		return i18n.T(l, i18n.PhaseDownloading)
	case filetransfer.PhaseUploading:
		return i18n.T(l, i18n.PhaseUploading)
	case filetransfer.PhaseDone:
		return i18n.T(l, i18n.PhaseDone)
	case filetransfer.PhaseFailed:
		return i18n.T(l, i18n.PhaseFailed)
	}
	return i18n.T(l, i18n.PhaseIdle)
}

// fileEntry names one directory entry: number, size, address.
func fileEntry(l i18n.Lang, e filetransfer.Entry) string {
	return i18n.Tf(l, i18n.FileEntry, e.NOF, e.Size, e.IOA)
}
