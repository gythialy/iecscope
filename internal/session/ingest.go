package session

import "github.com/gythialy/g60870/capture"

// Ingest feeds one recorded frame through the tap the live recorder drains into.
//
// It exists so a replay is not a second path: a replayed frame becomes the same
// ledger row, folds into the same object table and raises the same repaint as a
// frame that arrived on the wire. It is the only entry a replay needs, and it
// needs no connection — the session may be idle while a file plays.
func (s *Session) Ingest(e capture.Entry) { s.tap(e) }
