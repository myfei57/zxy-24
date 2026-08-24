// Package camera manages camera registration, heartbeat state and the
// reconnect paths that rebuild the recording cursor from stored segments.
package camera

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// State is the operational state of a camera.
type State string

const (
	// StateOffline means the camera has no active stream.
	StateOffline State = "offline"
	// StateOnline means the camera heartbeats but is not recording.
	StateOnline State = "online"
	// StateRecording means an ingest session is actively writing segments.
	StateRecording State = "recording"
)

// Camera is one registered video source attached to a channel.
type Camera struct {
	ID            string    `json:"id"`
	ChannelID     string    `json:"channel_id"`
	Name          string    `json:"name"`
	State         State     `json:"state"`
	Cursor        int       `json:"cursor"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	RegisteredAt  time.Time `json:"registered_at"`
	DropCount     int       `json:"drop_count"`
}

// NewCamera builds a registered camera record.
func NewCamera(channelID, name string, at time.Time) (*Camera, error) {
	if strings.TrimSpace(channelID) == "" {
		return nil, fmt.Errorf("camera: empty channel id")
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("camera: empty camera name")
	}
	return &Camera{
		ID:            uuid.NewString(),
		ChannelID:     channelID,
		Name:          strings.TrimSpace(name),
		State:         StateOffline,
		Cursor:        0,
		LastHeartbeat: at.UTC(),
		RegisteredAt:  at.UTC(),
	}, nil
}

// MarkOnline transitions the camera into the online state.
func (c *Camera) MarkOnline(at time.Time) {
	if c.State == StateOffline {
		c.DropCount++
	}
	c.State = StateOnline
	c.LastHeartbeat = at.UTC()
}

// MarkRecording transitions the camera into the recording state.
func (c *Camera) MarkRecording(at time.Time) {
	c.State = StateRecording
	c.LastHeartbeat = at.UTC()
}

// MarkOffline transitions the camera to offline, for example after a stream
// dropout.
func (c *Camera) MarkOffline(at time.Time) {
	c.State = StateOffline
	c.LastHeartbeat = at.UTC()
}
