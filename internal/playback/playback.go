// Package playback serves replay sessions: it looks up indexed segments,
// steps through them in order and stops at missing footage instead of
// jumping over gaps. Retention consults the active sessions before deleting
// anything.
package playback

import (
	"errors"
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// ErrSessionNotFound is returned when a session identifier is unknown.
var ErrSessionNotFound = errors.New("playback: session not found")

// ErrSessionStopped is returned when stepping a session that already stopped.
var ErrSessionStopped = errors.New("playback: session stopped")

// Playback owns replay sessions and stitch operations.
type Playback struct {
	store    *segment.Store
	index    *index.Index
	sessions map[string]*Session
}

// New wires playback to the segment store and index.
func New(store *segment.Store, idx *index.Index) *Playback {
	return &Playback{
		store:    store,
		index:    idx,
		sessions: map[string]*Session{},
	}
}

// Open starts a replay session for a camera at the given starting sequence.
func (p *Playback) Open(cameraID string, fromSeq int) (*Session, error) {
	if fromSeq < 0 {
		fromSeq = 0
	}
	s := NewSession(cameraID, fromSeq)
	p.sessions[s.ID] = s
	return s, nil
}

// Get returns a live session.
func (p *Playback) Get(sessionID string) (*Session, error) {
	s, ok := p.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	return s, nil
}

// End closes a session and releases its segment references.
func (p *Playback) End(sessionID string) error {
	if _, ok := p.sessions[sessionID]; !ok {
		return ErrSessionNotFound
	}
	delete(p.sessions, sessionID)
	return nil
}

// References reports whether any active session currently plays the given
// camera segment; retention must keep referenced footage.
func (p *Playback) References(cameraID string, seq int) bool {
	for _, s := range p.sessions {
		if s.CameraID == cameraID && s.Position == seq {
			return true
		}
	}
	return false
}

// OpenRange is a convenience used by the console to start replay at the
// first segment on or after a wall-clock time.
func (p *Playback) OpenRange(cameraID string, from time.Time) (*Session, error) {
	entries := p.index.Range(cameraID, from, from.Add(365*24*time.Hour))
	seq := 0
	if len(entries) > 0 {
		seq = entries[0].Seq
	}
	return p.Open(cameraID, seq)
}
