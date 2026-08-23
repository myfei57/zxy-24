package camera

import (
	"time"

	"videosentry/internal/segment"
)

// ResumeAfterDrop recovers a camera after a dropout by sealing the previous
// open segment first and only then resuming the write cursor, so the new
// segment never overlaps the still-open one.
func (r *Registry) ResumeAfterDrop(id string, finalizer *segment.Finalizer, curs *segment.Cursor) (*Camera, error) {
	cam, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	if _, err := finalizer.FinalizeOpen(id); err != nil {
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
