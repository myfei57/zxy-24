package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/alarm"
	"videosentry/internal/index"
	"videosentry/internal/segment"
	"videosentry/internal/snapshot"
)

// TestAlarmSnapshotAttachedAfterDurable verifies that an alarm only claims a
// snapshot once the still is durable on disk.
func TestAlarmSnapshotAttachedAfterDurable(t *testing.T) {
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
	saver := snapshot.NewSaver(filepath.Join(root, "snapshots"))
	saver.SetQuota(4)
	a, err := reg.Raise("camA", "gate-1", time.Now().UTC(), saver, []byte("12345678"))
	if err != nil {
		t.Fatal(err)
	}
	if a.HasSnapshot() || a.SnapshotID != "" {
		t.Fatalf("alarm claims snapshot %q although the still never became durable", a.SnapshotID)
	}
}
