package retention

import "time"

// Policy controls how long recordings are kept.
type Policy struct {
	MaxAge               time.Duration
	MaxSegmentsPerCamera int
}

// DefaultPolicy keeps three days of footage and at most two thousand
// segments per camera.
func DefaultPolicy() Policy {
	return Policy{
		MaxAge:               72 * time.Hour,
		MaxSegmentsPerCamera: 2000,
	}
}

// ExceedsCapacity reports whether a camera has more sealed segments than the
// policy allows.
func (p Policy) ExceedsCapacity(count int) bool {
	return p.MaxSegmentsPerCamera > 0 && count > p.MaxSegmentsPerCamera
}

// Overflow returns how many oldest segments must go to obey the capacity
// bound; zero when the camera is within limits.
func (p Policy) Overflow(count int) int {
	if !p.ExceedsCapacity(count) {
		return 0
	}
	return count - p.MaxSegmentsPerCamera
}
