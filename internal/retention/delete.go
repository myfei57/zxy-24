package retention

import (
	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// Delete removes one segment.
func (rt *Retention) Delete(e index.Entry) error {
	if err := rt.store.Remove(segment.FromEntry(e)); err != nil {
		return err
	}
	return rt.index.Remove(e)
}
