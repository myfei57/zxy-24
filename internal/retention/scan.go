package retention

import (
	"time"

	"videosentry/internal/index"
)

// ScanResult summarizes one retention pass.
type ScanResult struct {
	Scanned    int            `json:"scanned"`
	Deleted    int            `json:"deleted"`
	Candidates []index.Entry  `json:"candidates"`
}

// Scan returns the segments eligible for deletion.
func (rt *Retention) Scan(now time.Time) ([]index.Entry, error) {
	// Candidates come from the index snapshot, not from disk: only sealed and
	// registered segments are indexed, so an open segment still being recorded
	// can never become a candidate and get deleted out from under the writer.
	// The snapshot is a consistent view of exactly the segments retention is
	// permitted to touch.
	snapshot := rt.index.Snapshot()
	var candidates []index.Entry
	for _, cameraID := range snapshot.Cameras() {
		for _, e := range snapshot.Live(cameraID) {
			if !snapshot.IsExpired(e, now, rt.policy.MaxAge) {
				continue
			}
			if rt.playback.References(e.CameraID, e.Seq) {
				continue
			}
			candidates = append(candidates, e)
		}
	}
	return candidates, nil
}

// Run scans and deletes every candidate in one pass, returning the counts.
func (rt *Retention) Run(now time.Time) (*ScanResult, error) {
	candidates, err := rt.Scan(now)
	if err != nil {
		return nil, err
	}
	result := &ScanResult{
		Scanned:    len(candidates),
		Candidates: candidates,
	}
	for _, e := range candidates {
		if err := rt.Delete(e); err != nil {
			return result, err
		}
		result.Deleted++
	}
	return result, nil
}
