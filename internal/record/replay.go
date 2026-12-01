package record

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gythialy/g60870/capture"
)

// maxGap caps how long a replay waits between two frames. A recording with an
// hour of silence in it must not hold the window for an hour: the gap is
// compressed, the frames stay in order and in count.
const maxGap = 5 * time.Second

// PlayOptions configures a replay.
type PlayOptions struct {
	// Path is a record file, or the directory one recording rotated its files
	// into; capture plays a directory in name order, which is time order.
	Path string
	// Speed multiplies the recorded pace: 2 replays twice as fast, 0.5 half as
	// fast. Zero or less writes every frame as fast as the file reads.
	Speed float64
}

// Played is what a finished replay reports.
type Played struct {
	// Path is what was replayed.
	Path string
	// Frames is how many records reached the sink.
	Frames uint64
	// Truncated reports that the file ended in the middle of a record, so the
	// replay stopped at the last complete frame instead of failing.
	Truncated bool
	// Warning explains a damaged tail: a record cut short, a failed checksum or
	// a sequence that does not increase. Empty for a complete replay.
	Warning string
}

// Player replays a recording into a capture.Sink.
//
// The sink is the seam a live session fills: a capture.Recorder drains live
// frames into one, and a replay writes recorded frames into the same place, so a
// replayed frame is not a second kind of row.
type Player struct {
	pl    *capture.Player
	path  string
	speed float64
}

// Open opens a recording for replay. It reads the header, so a file that is not
// a recording, or one written by another version, fails here instead of halfway
// through the replay.
func Open(opts PlayOptions) (*Player, error) {
	if strings.TrimSpace(opts.Path) == "" {
		return nil, errors.New("record: replay path is empty")
	}
	pl, err := capture.OpenPlayer(capture.PlayerOptions{Path: opts.Path})
	if err != nil {
		return nil, err
	}
	return &Player{pl: pl, path: opts.Path, speed: opts.Speed}, nil
}

// Header reports the recording's own metadata, which is what tells the operator
// which link it came from and how its payloads decode.
func (p *Player) Header() capture.Header { return p.pl.Header() }

// Files reports the files the replay reads, in order.
func (p *Player) Files() []string { return p.pl.Files() }

// Close releases the file being read.
func (p *Player) Close() error { return p.pl.Close() }

// Run feeds every record to sink, paced by the recorded timestamps divided by
// the speed. It returns when the recording ends, when ctx is cancelled, or when
// the file turns out to be damaged.
//
// A damaged tail is reported in the result rather than returned as an error: the
// frames before it have already been handed over, and those frames are why the
// operator opened the file. Only a failure to read at all is an error.
func (p *Player) Run(ctx context.Context, sink capture.Sink) (Played, error) {
	played := Played{Path: p.path}
	var last time.Time
	for {
		if err := ctx.Err(); err != nil {
			return played, err
		}
		e, err := p.pl.Next()
		switch {
		case errors.Is(err, io.EOF):
			return played, nil
		case err != nil:
			if warned(err) {
				played.Warning = err.Error()
				played.Truncated = errors.Is(err, capture.ErrTruncated)
				return played, nil
			}
			return played, err
		}
		if err := p.pace(ctx, last, e.Time); err != nil {
			return played, err
		}
		last = e.Time
		if err := sink.Write(e); err != nil {
			return played, fmt.Errorf("record: replay %s: %w", p.path, err)
		}
		played.Frames++
	}
}

// warned classifies a record error that ends a replay without failing it.
func warned(err error) bool {
	return errors.Is(err, capture.ErrTruncated) ||
		errors.Is(err, capture.ErrCorrupt) ||
		errors.Is(err, capture.ErrOutOfOrder)
}

// pace waits out the gap between two recorded frames, divided by the speed.
func (p *Player) pace(ctx context.Context, prev, at time.Time) error {
	if p.speed <= 0 || prev.IsZero() {
		return nil
	}
	gap := at.Sub(prev)
	if gap <= 0 {
		return nil
	}
	gap = min(time.Duration(float64(gap)/p.speed), maxGap)
	t := time.NewTimer(gap)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ParseSpeed reads the speed factor the replay controls hold. An empty field
// means one, and a factor must be positive: zero would be a pace nobody asked
// for and no one can follow.
func ParseSpeed(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 1, nil
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("record: speed %q is not a number", text)
	}
	if v <= 0 {
		return 0, fmt.Errorf("record: speed %q must be greater than zero", text)
	}
	return v, nil
}
