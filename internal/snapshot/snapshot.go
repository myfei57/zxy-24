// Package snapshot persists alarm-triggered stills. A snapshot is only
// considered attached to an alarm after its file is durable on disk.
package snapshot

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Snapshot is one alarm-linked still image.
type Snapshot struct {
	ID       string    `json:"id"`
	AlarmID  string    `json:"alarm_id"`
	CameraID string    `json:"camera_id"`
	TakenAt  time.Time `json:"taken_at"`
	Path     string    `json:"path"`
	Bytes    int       `json:"bytes"`
}

// ErrNoPayload is returned when saving an empty still.
var ErrNoPayload = errors.New("snapshot: empty payload")

// NewSnapshot builds a snapshot record for an alarm still.
func NewSnapshot(alarmID, cameraID string, at time.Time, bytes int, path string) *Snapshot {
	return &Snapshot{
		ID:       uuid.NewString(),
		AlarmID:  alarmID,
		CameraID: cameraID,
		TakenAt:  at.UTC(),
		Path:     path,
		Bytes:    bytes,
	}
}
