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

// TestReconnectNoOverlappingSegment verifies that resume seals the previous
// open segment first so the new segment never overlaps it.
func TestReconnectNoOverlappingSegment(t *testing.T) {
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
	cam, err := reg.Register("ch1", "三号通道枪机")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Now().UTC().Add(-30 * time.Minute)
	for i := 1; i <= 4; i++ {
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
	open, err := store.Create(cam.ID, 5, time.Now().UTC().Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(open, []byte("live")); err != nil {
		t.Fatal(err)
	}
	curs, err := segment.NewCursor(store, filepath.Join(root, "cursor.json"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		if _, err := curs.Next(cam.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := reg.Drop(cam.ID, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	got, err := reg.ResumeAfterDrop(cam.ID, finalizer, curs)
	if err != nil {
		t.Fatal(err)
	}
	if got.Cursor != 5 {
		t.Fatalf("resume cursor should point at the sealed max: got %d want 5", got.Cursor)
	}
	sealed, err := store.Meta().Sealed(cam.ID, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !sealed {
		t.Fatal("previous open segment was not sealed before the cursor resumed")
	}
	alloc := ingest.NewAllocator(curs)
	seq, err := alloc.Next(cam.ID)
	if err != nil {
		t.Fatal(err)
	}
	if seq != 6 {
		t.Fatalf("resume rewound onto the open segment: expected 6, got %d", seq)
	}
}
