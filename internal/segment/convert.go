package segment

import "videosentry/internal/index"

// ToEntry converts a sealed segment into an index entry for registration.
func ToEntry(seg *Segment) index.Entry {
	return index.Entry{
		CameraID: seg.CameraID,
		Seq:      seg.Seq,
		StartAt:  seg.StartAt,
		EndAt:    seg.EndAt,
		Path:     seg.Path,
		Size:     seg.Size,
		Sealed:   seg.IsSealed(),
	}
}

// FromEntry converts an index entry back into a segment handle so storage
// operations can locate and read or delete the recording file.
func FromEntry(e index.Entry) *Segment {
	state := StateOpen
	if e.Sealed {
		state = StateSealed
	}
	return &Segment{
		CameraID: e.CameraID,
		Seq:      e.Seq,
		State:    state,
		StartAt:  e.StartAt,
		EndAt:    e.EndAt,
		Size:     e.Size,
		Path:     e.Path,
	}
}
