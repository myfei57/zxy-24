package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/index"
	"videosentry/internal/playback"
	"videosentry/internal/retention"
	"videosentry/internal/segment"
)

// TestIndexCleanAfterRetentionDelete verifies that the index is updated
// before the recording file is removed.
func TestIndexCleanAfterRetentionDelete(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	finalizer := segment.NewFinalizer(store, idx, nil)
	pb := playback.New(store, idx)
	seg, err := store.Create("camA", 1, time.Now().UTC().Add(-3*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(seg, []byte("old")); err != nil {
		t.Fatal(err)
	}
	if _, err := finalizer.Finalize(seg); err != nil {
		t.Fatal(err)
	}
	entry, ok := idx.Lookup("camA", 1)
	if !ok {
		t.Fatal("segment not indexed")
	}
	rt := retention.New(store, idx, pb, retention.Policy{MaxAge: 72 * time.Hour, MaxSegmentsPerCamera: 100})
	store.Acquire(seg)
	err = rt.Delete(entry)
	store.Release(seg)
	if err == nil {
		t.Fatal("expected the file deletion to fail while the segment is in use")
	}
	if _, ok := idx.Lookup("camA", 1); ok {
		t.Fatal("index still lists the segment after the delete was initiated")
	}
}
