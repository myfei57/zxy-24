package playback

import (
	"errors"
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// StepResult is the outcome of advancing one segment in a replay session.
type StepResult struct {
	SessionID string    `json:"session_id"`
	Seq       int       `json:"seq"`
	Bytes     int       `json:"bytes"`
	Stopped   bool      `json:"stopped"`
	Gap       *Gap      `json:"gap,omitempty"`
	At        time.Time `json:"at"`
}

// Step advances the session to the next present segment. When the next
// segment is missing the session stops at the gap and records it instead of
// silently jumping over the missing footage.
func (p *Playback) Step(sessionID string) (*StepResult, error) {
	s, ok := p.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	if s.Stopped() {
		return nil, ErrSessionStopped
	}
	next, skipped, found := p.index.LookupNext(s.CameraID, s.Position)
	if !found {
		s.halt()
		return &StepResult{SessionID: sessionID, Stopped: true, At: time.Now().UTC()}, nil
	}
	if len(skipped) > 0 {
		gap := s.stop(s.CameraID, skipped[0])
		return &StepResult{
			SessionID: sessionID,
			Stopped:   true,
			Gap:       &gap,
			At:        time.Now().UTC(),
		}, nil
	}
	data, err := p.store.Load(segment.FromEntry(next))
	if err != nil {
		return nil, err
	}
	s.advance(next.Seq)
	return &StepResult{
		SessionID: sessionID,
		Seq:       next.Seq,
		Bytes:     len(data),
		At:        time.Now().UTC(),
	}, nil
}

// StitchResult is the concatenated footage of a time window together with
// any gaps found in the indexed sequence.
type StitchResult struct {
	CameraID  string        `json:"camera_id"`
	From      time.Time     `json:"from"`
	To        time.Time     `json:"to"`
	Segments  []index.Entry `json:"segments"`
	Frames    []byte        `json:"-"`
	FrameBytes int           `json:"frame_bytes"`
	Gaps      []Gap         `json:"gaps"`
}

// Stitch concatenates the indexed segments overlapping [from, to] in play
// order and reports any missing files as gaps.
func (p *Playback) Stitch(cameraID string, from, to time.Time) (*StitchResult, error) {
	entries := p.index.Range(cameraID, from, to)
	out := &StitchResult{
		CameraID: cameraID,
		From:     from.UTC(),
		To:       to.UTC(),
	}
	for _, entry := range entries {
		out.Segments = append(out.Segments, entry)
		if !p.store.Exists(segment.FromEntry(entry)) {
			out.Gaps = append(out.Gaps, Gap{
				CameraID:   cameraID,
				MissingSeq: entry.Seq,
				At:         time.Now().UTC(),
			})
			continue
		}
		data, err := p.store.Load(segment.FromEntry(entry))
		if err != nil {
			return nil, err
		}
		out.Frames = append(out.Frames, data...)
		out.FrameBytes += len(data)
	}
	return out, nil
}

var errNoFootage = errors.New("playback: no footage in window")

// RequireFootage fails when a stitch window contains no segments at all;
// the console maps this to a 404 for empty replay ranges.
func RequireFootage(result *StitchResult) error {
	if result == nil || len(result.Segments) == 0 {
		return errNoFootage
	}
	return nil
}
