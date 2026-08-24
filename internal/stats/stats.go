// Package stats maintains per-camera recording duration. Published totals
// are derived from sealed segments only; open-segment estimates must never
// leak into the ledger that the operator pages display.
package stats

import "time"

// Published is one published duration snapshot for a camera.
type Published struct {
	CameraID      string    `json:"camera_id"`
	SealedSeconds int64     `json:"sealed_seconds"`
	TotalSeconds  int64     `json:"total_seconds"`
	PublishedAt   time.Time `json:"published_at"`
}

// Report is the console-facing row for one camera.
type Report struct {
	CameraID     string `json:"camera_id"`
	Sealed       int64  `json:"sealed_seconds"`
	Published    int64  `json:"published_seconds"`
	Outstanding  int64  `json:"outstanding_seconds"`
}

// Summarize converts a ledger row and its published value into a report.
func Summarize(cameraID string, sealed, published int64) Report {
	outstanding := sealed - published
	if outstanding < 0 {
		outstanding = 0
	}
	return Report{
		CameraID:    cameraID,
		Sealed:      sealed,
		Published:   published,
		Outstanding: outstanding,
	}
}
