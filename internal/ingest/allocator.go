package ingest

import "videosentry/internal/segment"

// Allocator hands out segment sequences for a camera. It always reconciles
// against the highest sequence actually stored so a stale cursor can never
// reuse an existing segment number.
type Allocator struct {
	curs *segment.Cursor
}

// NewAllocator builds an allocator over the segment store and cursor.
func NewAllocator(curs *segment.Cursor) *Allocator {
	return &Allocator{curs: curs}
}

// Next returns the next unused segment sequence for a camera, repairing the
// cursor when storage contains a higher sequence than the cursor remembers.
func (a *Allocator) Next(cameraID string) (int, error) {
	seq, err := a.curs.Next(cameraID)
	if err != nil {
		return 0, err
	}
	max, err := a.curs.Max(cameraID)
	if err != nil {
		return 0, err
	}
	if seq <= max {
		if _, err := a.curs.Rebuild(cameraID); err != nil {
			return 0, err
		}
		return a.curs.Next(cameraID)
	}
	return seq, nil
}
