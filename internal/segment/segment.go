// Package segment owns the recording-segment lifecycle: an open segment is
// appended by the ingestor, becomes writing while buffered, and is sealed
// only after its recording file is durable. Playback, alarms, retention and
// statistics all read segment state through this package.
package segment

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// State is the lifecycle state of a recording segment.
type State string

const (
	// StateOpen means the segment was created but no frames were appended.
	StateOpen State = "open"
	// StateWriting means frames are being written into the segment file.
	StateWriting State = "writing"
	// StateSealed means the segment file is durable and the segment is
	// indexed and eligible for playback and retention.
	StateSealed State = "sealed"
)

// Segment describes one recording segment on disk.
type Segment struct {
	ID       string    `json:"id"`
	CameraID string    `json:"camera_id"`
	Seq      int       `json:"seq"`
	State    State     `json:"state"`
	StartAt  time.Time `json:"start_at"`
	EndAt    time.Time `json:"end_at"`
	Size     int64     `json:"size"`
	Path     string    `json:"path"`
}

// NewSegment builds an open segment with a fresh identifier.
func NewSegment(cameraID string, seq int, start time.Time, path string) *Segment {
	return &Segment{
		ID:       uuid.NewString(),
		CameraID: cameraID,
		Seq:      seq,
		State:    StateOpen,
		StartAt:  start.UTC(),
		Path:     path,
	}
}

// IsSealed reports whether the segment finished its lifecycle.
func (s *Segment) IsSealed() bool {
	return s.State == StateSealed
}

// Duration returns the sealed wall-clock length of the segment.
func (s *Segment) Duration() time.Duration {
	if s.EndAt.IsZero() {
		return 0
	}
	if s.EndAt.Before(s.StartAt) {
		return 0
	}
	return s.EndAt.Sub(s.StartAt)
}

// MarkWriting transitions an open segment into the writing state.
func (s *Segment) MarkWriting() error {
	if s.State != StateOpen {
		return fmt.Errorf("segment %s cannot become writing from %s", s.ID, s.State)
	}
	s.State = StateWriting
	return nil
}

// MarkSealed transitions the segment into the sealed state at the given end
// time, refusing to seal a segment that is not currently writing.
func (s *Segment) MarkSealed(end time.Time) error {
	if s.State != StateWriting && s.State != StateOpen {
		return fmt.Errorf("segment %s cannot be sealed from %s", s.ID, s.State)
	}
	s.State = StateSealed
	s.EndAt = end.UTC()
	return nil
}
