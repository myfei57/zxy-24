// Package retention applies the recording-retention policy. Only segments
// confirmed expired and unreferenced by active playback may be deleted, and
// the index is updated before the file is removed so playback never lists
// footage that no longer exists.
package retention

import (
	"videosentry/internal/index"
	"videosentry/internal/playback"
	"videosentry/internal/segment"
)

// Retention coordinates policy evaluation, candidate scanning and deletion.
type Retention struct {
	store    *segment.Store
	index    *index.Index
	playback *playback.Playback
	policy   Policy
}

// New wires retention to storage, the index and the playback registry.
func New(store *segment.Store, idx *index.Index, pb *playback.Playback, policy Policy) *Retention {
	return &Retention{
		store:    store,
		index:    idx,
		playback: pb,
		policy:   policy,
	}
}
