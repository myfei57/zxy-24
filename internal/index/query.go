package index

import "time"

// Range returns indexed entries of a camera overlapping [from, to] ordered by
// sequence; used by playback stitching and alarm window queries.
func (idx *Index) Range(cameraID string, from, to time.Time) []Entry {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	var out []Entry
	for _, e := range idx.sortedEntries(cameraID) {
		if e.EndAt.After(from) && e.StartAt.Before(to) {
			out = append(out, e)
		}
	}
	return out
}

// Timeline returns all indexed entries of a camera in play order.
func (idx *Index) Timeline(cameraID string) []Entry {
	return idx.Entries(cameraID)
}
