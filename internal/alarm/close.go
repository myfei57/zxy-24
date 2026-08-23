package alarm

import (
	"time"

	"videosentry/internal/audit"
)

// Close marks an acknowledged alarm as closed after the closing event is
// durable.
func (r *Registry) Close(id string, at time.Time, events *audit.EventStore) (*Alarm, error) {
	alarmValue, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	if alarmValue.State != StateAcknowledged {
		return nil, ErrNotTriggered
	}
	if err := events.Record(audit.NewEvent(
		audit.TypeAlarmClosed,
		alarmValue.CameraID,
		alarmValue.ID,
		"alarm closed",
		at,
	)); err != nil {
		return nil, err
	}
	alarmValue.State = StateClosed
	closedAt := at.UTC()
	alarmValue.ClosedAt = &closedAt
	if err := r.persist(alarmValue); err != nil {
		return nil, err
	}
	return alarmValue, nil
}
