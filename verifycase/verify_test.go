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

// TestRetentionSkipsActiveSegment verifies that retention never deletes an
// active unsealed segment while a camera is recording.
func TestRetentionSkipsActiveSegment(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	finalizer := segment.NewFinalizer(store, idx, nil)
	pb := playback.New(store, idx)
	rt := retention.New(store, idx, pb, retention.Policy{MaxAge: 2 * time.Hour, MaxSegmentsPerCamera: 100})
	active, err := store.Create("camA", 1, time.Now().UTC().Add(-3*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(active, []byte("live")); err != nil {
		t.Fatal(err)
	}
	old, err := store.Create("camA", 2, time.Now().UTC().Add(-10*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(old, []byte("old")); err != nil {
		t.Fatal(err)
	}
	if _, err := finalizer.Finalize(old); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Run(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if !store.Exists(active) {
		t.Fatal("retention deleted an active unsealed segment")
	}
}
