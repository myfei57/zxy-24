package playback

import (
	"time"

	"github.com/google/uuid"
)

// Session is one live replay session.
type Session struct {
	ID        string    `json:"id"`
	CameraID  string    `json:"camera_id"`
	Position  int       `json:"position"`
	StartedAt time.Time `json:"started_at"`
	stopped   bool
	gaps      []Gap
}

// NewSession builds a replay session starting before the given sequence.
func NewSession(cameraID string, position int) *Session {
	return &Session{
		ID:        uuid.NewString(),
		CameraID:  cameraID,
		Position:  position,
		StartedAt: time.Now().UTC(),
	}
}

// Stopped reports whether the session halted (end of footage or a gap).
func (s *Session) Stopped() bool {
	return s.stopped
}

// Gaps returns the gaps recorded so far in play order.
func (s *Session) Gaps() []Gap {
	out := make([]Gap, len(s.gaps))
	copy(out, s.gaps)
	return out
}

// advance moves the play position after a segment was confirmed present.
func (s *Session) advance(seq int) {
	s.Position = seq
}

// stop records a gap at the missing sequence and halts the session.
func (s *Session) stop(cameraID string, missingSeq int) Gap {
	gap := Gap{
		CameraID:   cameraID,
		MissingSeq: missingSeq,
		At:         time.Now().UTC(),
	}
	s.gaps = append(s.gaps, gap)
	s.stopped = true
	return gap
}

// halt stops the session at the end of footage without a gap.
func (s *Session) halt() {
	s.stopped = true
}
