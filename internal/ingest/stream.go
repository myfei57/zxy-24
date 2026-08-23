package ingest

import (
	"time"

	"videosentry/internal/segment"
)

// Session tracks one open recording stream of a camera: the current segment,
// frame and byte counters, and the buffered writer.
type Session struct {
	CameraID  string
	StartedAt time.Time
	Frames    int
	Bytes     int64
	store     *segment.Store
	writer    *segment.Writer
}

// NewSession opens a stream session for a segment.
func NewSession(store *segment.Store, cameraID string, seg *segment.Segment, at time.Time) *Session {
	return &Session{
		CameraID:  cameraID,
		StartedAt: at.UTC(),
		store:     store,
		writer:    segment.NewWriter(store, seg),
	}
}

// Add buffers one frame into the session.
func (s *Session) Add(data []byte) error {
	n, err := s.writer.Write(data)
	if err != nil {
		return err
	}
	s.Frames++
	s.Bytes += int64(n)
	return nil
}

// Segment returns the segment the session is writing.
func (s *Session) Segment() *segment.Segment {
	return s.writer.Segment()
}

// ShouldRoll reports whether the session should start a new segment.
func (s *Session) ShouldRoll(sizeLimit int64, durationLimit time.Duration, now time.Time) bool {
	if s.Bytes >= sizeLimit {
		return true
	}
	return now.Sub(s.StartedAt) >= durationLimit
}

// Finalize flushes and seals the session segment.
func (s *Session) Finalize(finalizer *segment.Finalizer) (*segment.Segment, error) {
	if err := s.writer.Close(); err != nil {
		return nil, err
	}
	return finalizer.Finalize(s.Segment())
}
