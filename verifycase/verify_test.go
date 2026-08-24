package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// TestSegmentFinalizeAfterFileDurable verifies that a segment is only marked
// sealed and indexed after its recording file is durable.
func TestSegmentFinalizeAfterFileDurable(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	store.SetQuota(1024)
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	finalizer := segment.NewFinalizer(store, idx, nil)
	seg, err := store.Create("camA", 1, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(seg, []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	store.SetQuota(5)
	if _, err := finalizer.Finalize(seg); err == nil {
		t.Fatal("finalize succeeded although the recording file was not durable")
	}
	if seg.IsSealed() {
		t.Fatal("segment marked sealed although the recording file was not durable")
	}
	if _, ok := idx.Lookup("camA", 1); ok {
		t.Fatal("segment indexed although the recording file was not durable")
	}
}
