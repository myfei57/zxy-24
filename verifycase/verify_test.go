package verifycase

import (
	"path/filepath"
	"testing"
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
	"videosentry/internal/stats"
)

// TestStatsPublishedAfterSegmentFinalize verifies that published duration
// only reflects sealed footage and never open-segment estimates.
func TestStatsPublishedAfterSegmentFinalize(t *testing.T) {
	root := t.TempDir()
	store := segment.NewStore(filepath.Join(root, "segments"))
	idx, err := index.NewIndex(filepath.Join(root, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	ledger := stats.NewLedger(filepath.Join(root, "stats.json"))
	finalizer := segment.NewFinalizer(store, idx, ledger)
	now := time.Now().UTC()
	sealedSeg, err := store.Create("camA", 1, now.Add(-20*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(sealedSeg, []byte("sealed")); err != nil {
		t.Fatal(err)
	}
	sealedSeg, err = finalizer.Finalize(sealedSeg)
	if err != nil {
		t.Fatal(err)
	}
	open, err := store.Create("camA", 2, now.Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Append(open, []byte("live")); err != nil {
		t.Fatal(err)
	}
	publisher := stats.NewPublisher(ledger, store, idx)
	published, err := publisher.Publish("camA", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	expected := int64(sealedSeg.Duration().Seconds())
	if published.TotalSeconds != expected {
		t.Fatalf("published duration must reflect sealed footage only: got %d want %d", published.TotalSeconds, expected)
	}
	if published.SealedSeconds != expected {
		t.Fatalf("sealed duration mismatch: got %d want %d", published.SealedSeconds, expected)
	}
}
