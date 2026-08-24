package segment

import (
	"errors"
	"time"

	"videosentry/internal/index"
)

var errSealedWrite = errors.New("segment: write on sealed segment")

// DurationLedger receives sealed durations after a segment is durable and
// indexed. The stats package implements it; segment only depends on the
// interface so the dependency graph stays acyclic.
type DurationLedger interface {
	AddSealed(cameraID string, seconds int64)
}

// Finalizer seals segments and registers them in the index.
type Finalizer struct {
	store *Store
	index *index.Index
	stats DurationLedger
}

// NewFinalizer builds the finalizer with its storage, index and ledger
// dependencies.
func NewFinalizer(store *Store, idx *index.Index, ledger DurationLedger) *Finalizer {
	return &Finalizer{store: store, index: idx, stats: ledger}
}

// Finalize seals one segment and registers it in the index.
//
// The recording file is made durable before any sealed marker is written or
// the segment is advertised in the index. If durability fails the segment is
// left unsealed, so playback never indexes a sealed segment whose recording
// file is absent or incomplete.
func (f *Finalizer) Finalize(seg *Segment) (*Segment, error) {
	if seg.IsSealed() {
		return seg, nil
	}
	if err := f.store.Durable(seg); err != nil {
		return seg, err
	}
	if err := seg.MarkSealed(time.Now().UTC()); err != nil {
		return seg, err
	}
	if err := f.store.meta.Write(seg); err != nil {
		return seg, err
	}
	if err := f.index.Register(ToEntry(seg)); err != nil {
		return seg, err
	}
	if f.stats != nil {
		f.stats.AddSealed(seg.CameraID, int64(seg.Duration().Seconds()))
	}
	return seg, nil
}

// FinalizeOpen seals the newest open segment of a camera, if any, and returns
// it. Camera reconnects call this before resuming the write cursor.
func (f *Finalizer) FinalizeOpen(cameraID string) (*Segment, error) {
	open, err := f.store.meta.OpenSegment(cameraID)
	if err != nil {
		return nil, err
	}
	if open == nil {
		return nil, nil
	}
	return f.Finalize(open)
}
