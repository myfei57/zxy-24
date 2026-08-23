package retention

import (
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// ScanResult summarizes one retention pass.
type ScanResult struct {
	Scanned    int            `json:"scanned"`
	Deleted    int            `json:"deleted"`
	Candidates []index.Entry  `json:"candidates"`
}

// Scan returns the segments eligible for deletion.
func (rt *Retention) Scan(now time.Time) ([]index.Entry, error) {
	// The scan enumerates every recording file on disk and judges it against
	// a snapshot of the index taken before the pass.
	snapshot := rt.index.Snapshot()
	var candidates []index.Entry
	files, err := rt.store.ListAll()
	if err != nil {
		return nil, err
	}
	for _, seg := range files {
		e := segment.ToEntry(&seg)
		if !snapshot.IsExpired(e, now, rt.policy.MaxAge) {
			continue
		}
		if rt.playback.References(e.CameraID, e.Seq) {
			continue
		}
		candidates = append(candidates, e)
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
