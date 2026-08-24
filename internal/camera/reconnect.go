package camera

import (
	"time"

	"videosentry/internal/segment"
)

// Reconnect brings an offline camera back online.
func (r *Registry) Reconnect(id string, curs *segment.Cursor) (*Camera, error) {
	cam, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	max, err := curs.Resume(id)
	if err != nil {
		return nil, err
	}
	cam.Cursor = max
	cam.MarkRecording(time.Now().UTC())
	if err := r.Update(cam); err != nil {
		return nil, err
	}
	return cam, nil
}
