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

// Scan returns the segments eligible for deletion: sealed, older than the
// policy window and not referenced by any active playback session.
func (rt *Retention) Scan(now time.Time) ([]index.Entry, error) {
	// One consistent snapshot per pass: every verdict in this scan shares the
	// same index state, and only sealed entries are ever considered.
	snapshot := rt.index.Snapshot()
	var candidates []index.Entry
	for _, cameraID := range snapshot.Cameras() {
		entries := snapshot.Live(cameraID)
		current, hasCurrent := snapshot.Current(cameraID)
		overflow := rt.policy.Overflow(len(entries))
		overflowSeen := 0
		for _, e := range entries {
			if hasCurrent && e.Seq == current.Seq {
				continue
			}
			if !snapshot.IsExpired(e, now, rt.policy.MaxAge) {
				if overflowSeen >= overflow {
					continue
				}
			}
			if rt.playback.References(cameraID, e.Seq) {
				continue
			}
			candidates = append(candidates, e)
			overflowSeen++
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
