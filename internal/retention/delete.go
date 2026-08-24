package retention

import (
	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// Delete removes one segment. The index entry is dropped first so playback
// can never list a segment whose file is gone, then the recording file is
// deleted.
func (rt *Retention) Delete(e index.Entry) error {
	if err := rt.index.Remove(e); err != nil {
		return err
	}
	return rt.store.Remove(segment.FromEntry(e))
}
