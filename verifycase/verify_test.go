package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/alarm"
	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// TestAlarmWindowAfterSegmentFinalize verifies that an alarm never points at
// a recording window whose segment failed to seal.
func TestAlarmWindowAfterSegmentFinalize(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := alarm.NewRegistry(filepath.Join(root, "alarms.json"), store, idx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	open, err := store.Create("camA", 1, now.Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(open, []byte("live")); err != nil {
		t.Fatal(err)
	}
	a, err := reg.Raise("camA", "gate-1", now, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	store.SetQuota(1)
	finalizer := segment.NewFinalizer(store, idx, nil)
	if _, err := finalizer.Finalize(open); err == nil {
		t.Fatal("expected the seal to fail")
	}
	window, err := reg.Window(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(window) != 0 {
		t.Fatalf("alarm window must stay empty after the linked segment failed to seal, got %v", window)
	}
}
