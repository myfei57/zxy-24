package alarm

import (
	"time"

	"videosentry/internal/audit"
	"videosentry/internal/snapshot"
)

// Raise creates a triggered alarm, links the recording window and optionally
// captures a still. The still is captured and fully durable on disk before the
// alarm is marked as carrying a snapshot: if the capture fails (quota, I/O, or
// an empty payload) the alarm is still raised but left unflagged, so a later
// capture can be attached rather than silently reporting a missing image.
func (r *Registry) Raise(cameraID, channelCode string, at time.Time, saver *snapshot.Saver, still []byte) (*Alarm, error) {
	alarmValue := NewAlarm(cameraID, channelCode, at)
	window, err := r.WindowRefs(cameraID, at)
	if err != nil {
		return nil, err
	}
	alarmValue.Window = window
	if len(still) > 0 && saver != nil {
		snap, snapErr := saver.Save(alarmValue.ID, cameraID, at, still)
		if snap != nil && snapErr == nil && snap.Path != "" {
			alarmValue.SnapshotID = snap.ID
		}
	}
	if err := r.persist(alarmValue); err != nil {
		return nil, err
	}
	return alarmValue, nil
}

// RecordRaisedEvent writes the alarm.raised audit event after the alarm
// record is persisted; used by the console for a complete audit trail.
func (r *Registry) RecordRaisedEvent(alarmValue *Alarm, events *audit.EventStore, at time.Time) error {
	return events.Record(audit.NewEvent(
		audit.TypeAlarmRaised,
		alarmValue.CameraID,
		alarmValue.ID,
		"alarm raised on "+alarmValue.ChannelCode,
		at,
	))
}
