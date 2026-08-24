// Package audit keeps the append-only event log covering recording, alarm
// and retention operations. Events must be durable before the state changes
// they confirm become visible.
package audit

import (
	"time"

	"github.com/google/uuid"
)

// Event is one append-only audit record.
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	CameraID  string    `json:"camera_id,omitempty"`
	AlarmID   string    `json:"alarm_id,omitempty"`
	Detail    string    `json:"detail"`
	At        time.Time `json:"at"`
}

// Event types recorded by the platform.
const (
	TypeCameraRegistered = "camera.registered"
	TypeCameraHeartbeat  = "camera.heartbeat"
	TypeCameraReconnect  = "camera.reconnect"
	TypeCameraResume     = "camera.resume"
	TypeSegmentSealed    = "segment.sealed"
	TypeSegmentDeleted   = "segment.deleted"
	TypeAlarmRaised      = "alarm.raised"
	TypeAlarmAcknowledged = "alarm.acknowledged"
	TypeAlarmClosed      = "alarm.closed"
	TypeRetentionRun     = "retention.run"
)

// NewEvent builds an audit event with a fresh identifier.
func NewEvent(eventType, cameraID, alarmID, detail string, at time.Time) Event {
	return Event{
		ID:       uuid.NewString(),
		Type:     eventType,
		CameraID: cameraID,
		AlarmID:  alarmID,
		Detail:   detail,
		At:       at.UTC(),
	}
}
