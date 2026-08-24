package audit

import (
	"encoding/json"
	"os"
)

// Record appends an event to the log and fsyncs it before returning, so a
// confirmed state change is never ahead of its durable event.
func (es *EventStore) Record(e Event) error {
	es.mu.Lock()
	defer es.mu.Unlock()
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if es.maxBytes > 0 {
		size := int64(0)
		if info, err := os.Stat(es.path); err == nil {
			size = info.Size()
		}
		if size+int64(len(data))+1 > es.maxBytes {
			return ErrLogFull
		}
	}
	f, err := os.OpenFile(es.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
