// Package ingest accepts camera frames, allocates segment sequences and
// drives the recording-segment lifecycle through the segment package.
package ingest

import (
	"errors"
	"fmt"
	"time"

	"videosentry/internal/segment"
)

// Default limits for rolling a recording segment.
const (
	MaxSegmentBytes     = 256 * 1024
	MaxSegmentDuration  = 15 * time.Minute
)

// ErrCameraNotRecording is returned when a camera has no active ingest
// session.
var ErrCameraNotRecording = errors.New("ingest: camera is not recording")

// Result describes the outcome of one ingested frame.
type Result struct {
	CameraID string    `json:"camera_id"`
	Seq      int       `json:"seq"`
	Bytes    int       `json:"bytes"`
	Rolled   bool      `json:"rolled"`
	At       time.Time `json:"at"`
}

// Ingestor owns per-camera stream sessions and writes frames into segments.
type Ingestor struct {
	store     *segment.Store
	finalizer *segment.Finalizer
	alloc     *Allocator
	sessions  map[string]*Session
}

// NewIngestor wires an ingestor to the segment store, finalizer and
// allocator.
func NewIngestor(store *segment.Store, finalizer *segment.Finalizer, alloc *Allocator) *Ingestor {
	return &Ingestor{
		store:     store,
		finalizer: finalizer,
		alloc:     alloc,
		sessions:  map[string]*Session{},
	}
}

// IngestFrame writes one frame into the active session of a camera, starting
// a new segment when needed and rolling the current one once it reaches the
// size or duration limit.
func (in *Ingestor) IngestFrame(cameraID string, at time.Time, data []byte) (*Result, error) {
	if len(data) == 0 {
		return nil, errors.New("ingest: empty frame")
	}
	session, ok := in.sessions[cameraID]
	if !ok || session == nil {
		seq, err := in.alloc.Next(cameraID)
		if err != nil {
			return nil, err
		}
		seg, err := in.store.Create(cameraID, seq, at)
		if err != nil {
			return nil, err
		}
		session = NewSession(in.store, cameraID, seg, at)
		in.sessions[cameraID] = session
	}
	rolled := false
	if session.ShouldRoll(MaxSegmentBytes, MaxSegmentDuration, at) {
		if _, err := session.Finalize(in.finalizer); err != nil {
			return nil, err
		}
		seq, err := in.alloc.Next(cameraID)
		if err != nil {
			return nil, err
		}
		seg, err := in.store.Create(cameraID, seq, at)
		if err != nil {
			return nil, err
		}
		session = NewSession(in.store, cameraID, seg, at)
		in.sessions[cameraID] = session
		rolled = true
	}
	if err := session.Add(data); err != nil {
		return nil, err
	}
	return &Result{
		CameraID: cameraID,
		Seq:      session.Segment().Seq,
		Bytes:    len(data),
		Rolled:   rolled,
		At:       at.UTC(),
	}, nil
}

// Finalize seals the active session of a camera, if any, and removes it from
// the active set.
func (in *Ingestor) Finalize(cameraID string) (*segment.Segment, error) {
	session, ok := in.sessions[cameraID]
	if !ok || session == nil {
		return nil, fmt.Errorf("%w: %s", ErrCameraNotRecording, cameraID)
	}
	seg, err := session.Finalize(in.finalizer)
	if err != nil {
		return nil, err
	}
	delete(in.sessions, cameraID)
	return seg, nil
}
