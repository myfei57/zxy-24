package index

import "time"

// Lookup returns the indexed entry for an exact camera and sequence.
func (idx *Index) Lookup(cameraID string, seq int) (Entry, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	e, ok := idx.entries[cameraID][seq]
	return e, ok
}

// LookupNext returns the first indexed entry after fromSeq together with the
// sequence numbers skipped to reach it. Playback uses the skipped list to
// stop at gaps instead of jumping over missing footage.
func (idx *Index) LookupNext(cameraID string, fromSeq int) (Entry, []int, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	bySeq := idx.entries[cameraID]
	max := maxIndexedSeq(bySeq)
	for next := fromSeq + 1; next <= max; next++ {
		e, ok := bySeq[next]
		if ok {
			skipped := make([]int, 0, next-fromSeq-1)
			for seq := fromSeq + 1; seq < next; seq++ {
				if _, present := bySeq[seq]; !present {
					skipped = append(skipped, seq)
				}
			}
			return e, skipped, true
		}
	}
	return Entry{}, nil, false
}

// Current returns the newest indexed entry of a camera.
func (idx *Index) Current(cameraID string) (Entry, bool) {
	entries := idx.Entries(cameraID)
	if len(entries) == 0 {
		return Entry{}, false
	}
	return entries[len(entries)-1], true
}

// IsExpired decides whether an indexed segment may be collected by
// retention: it must be sealed and its end time must be older than the
// retention window. Open or active segments are never expired.
func (idx *Index) IsExpired(e Entry, now time.Time, retention time.Duration) bool {
	if !e.Sealed {
		return false
	}
	if e.EndAt.IsZero() {
		return false
	}
	return now.Sub(e.EndAt) >= retention
}

func maxIndexedSeq(bySeq map[int]Entry) int {
	max := 0
	for seq := range bySeq {
		if seq > max {
			max = seq
		}
	}
	return max
}
