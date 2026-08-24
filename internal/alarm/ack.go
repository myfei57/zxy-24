package alarm

import (
	"time"

	"videosentry/internal/audit"
)

// Ack confirms an alarm. The confirmation event must be durable before the
// alarm state flips to acknowledged, so a failed event write leaves the alarm
// triggered.
func (r *Registry) Ack(id string, at time.Time, events *audit.EventStore) (*Alarm, error) {
	alarmValue, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	if alarmValue.State != StateTriggered {
		return nil, ErrNotTriggered
	}
	if err := events.Record(audit.NewEvent(
		audit.TypeAlarmAcknowledged,
		alarmValue.CameraID,
		alarmValue.ID,
		"alarm acknowledged",
		at,
	)); err != nil {
		return nil, err
	}
	alarmValue.State = StateAcknowledged
	ackedAt := at.UTC()
	alarmValue.AckedAt = &ackedAt
	if err := r.persist(alarmValue); err != nil {
		return nil, err
	}
	return alarmValue, nil
}
