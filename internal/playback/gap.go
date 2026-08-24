package playback

import "time"

// Gap records a missing segment discovered during playback.
type Gap struct {
	CameraID   string    `json:"camera_id"`
	MissingSeq int       `json:"missing_seq"`
	At         time.Time `json:"at"`
}

// GapInfo is a display-oriented gap row used by the console.
type GapInfo struct {
	CameraID   string `json:"camera_id"`
	MissingSeq int    `json:"missing_seq"`
	At         string `json:"at"`
}

// Describe converts a gap into its display form.
func (g Gap) Describe() GapInfo {
	return GapInfo{
		CameraID:   g.CameraID,
		MissingSeq: g.MissingSeq,
		At:         g.At.Format(time.RFC3339),
	}
}

// DescribeAll converts a slice of gaps for display.
func DescribeAll(gaps []Gap) []GapInfo {
	out := make([]GapInfo, 0, len(gaps))
	for _, g := range gaps {
		out = append(out, g.Describe())
	}
	return out
}
