package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/camera"
	"videosentry/internal/index"
	"videosentry/internal/ingest"
	"videosentry/internal/segment"
)

// TestReconnectAppendAfterMaxSegment verifies that a reconnecting camera
// rebuilds its write cursor from the maximum stored segment.
func TestReconnectAppendAfterMaxSegment(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	finalizer := segment.NewFinalizer(store, idx, nil)
	reg, err := camera.NewRegistry(filepath.Join(root, "cameras.json"))
	if err != nil {
		t.Fatal(err)
	}
	cam, err := reg.Register("ch1", "东门球机")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Add(-30 * time.Minute)
	for i := 1; i <= 5; i++ {
		seg, err := store.Create(cam.ID, i, base.Add(time.Duration(i)*time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Append(seg, []byte("x")); err != nil {
			t.Fatal(err)
		}
		if _, err := finalizer.Finalize(seg); err != nil {
			t.Fatal(err)
		}
	}
	curs, err := segment.NewCursor(store, filepath.Join(root, "cursor.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := curs.Next(cam.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := reg.Drop(cam.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	reconnected, err := reg.Reconnect(cam.ID, curs)
	if err != nil {
		t.Fatal(err)
	}
	if reconnected.Cursor != 5 {
		t.Fatalf("reconnect did not rebuild the cursor from the max segment: got %d want 5", reconnected.Cursor)
	}
	alloc := ingest.NewAllocator(curs)
	seq, err := alloc.Next(cam.ID)
	if err != nil {
		t.Fatal(err)
	}
	if seq != 6 {
		t.Fatalf("new footage reused an existing segment number: expected 6, got %d", seq)
	}
}
