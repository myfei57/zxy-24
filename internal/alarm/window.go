package alarm

import (
	"errors"
	"fmt"
	"time"

	"videosentry/internal/index"
)

// Window returns the segment keys linked to an alarm.
func (r *Registry) Window(alarmID string) ([]string, error) {
	alarmValue, err := r.Get(alarmID)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(alarmValue.Window))
	copy(out, alarmValue.Window)
	return out, nil
}

// WindowRefs computes the sealed recording window overlapping the trigger
// time. Only segments already sealed are linked, so a later seal failure can
// never leave the alarm pointing at an empty window.
func (r *Registry) WindowRefs(cameraID string, at time.Time) ([]string, error) {
	from := at.Add(-5 * time.Minute)
	to := at.Add(5 * time.Minute)
	segs, err := r.store.Meta().WindowRefs(cameraID, from, to)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, seg := range segs {
		sealed, err := r.store.Meta().Sealed(cameraID, seg.Seq)
		if err != nil {
			return nil, err
		}
		if !sealed {
			continue
		}
		out = append(out, fmt.Sprintf("%s/%05d", cameraID, seg.Seq))
	}
	return out, nil
}

// ResolveWindow maps alarm window keys to index entries for the console.
func (r *Registry) ResolveWindow(alarmID string) ([]index.Entry, error) {
	keys, err := r.Window(alarmID)
	if err != nil {
		return nil, err
	}
	var out []index.Entry
	for _, key := range keys {
		cameraID, seq, err := parseWindowKey(key)
		if err != nil {
			continue
		}
		entry, ok := r.index.Lookup(cameraID, seq)
		if !ok {
			continue
		}
		out = append(out, entry)
	}
	return out, nil
}

func parseWindowKey(key string) (string, int, error) {
	var cameraID string
	var seq int
	if _, err := fmt.Sscanf(key, "%s/%d", &cameraID, &seq); err != nil {
		return "", 0, errors.New("alarm: malformed window key")
	}
	return cameraID, seq, nil
}
