package camera

import "time"

// Heartbeat records a camera liveness signal. A camera that was offline moves
// back to online; the last heartbeat timestamp is always refreshed.
func (r *Registry) Heartbeat(id string, at time.Time) (*Camera, error) {
	cam, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	cam.MarkOnline(at)
	if err := r.Update(cam); err != nil {
		return nil, err
	}
	return cam, nil
}

// Drop marks a camera offline after a stream dropout.
func (r *Registry) Drop(id string, at time.Time) (*Camera, error) {
	cam, err := r.Get(id)
	if err != nil {
		return nil, err
	}
	cam.MarkOffline(at)
	if err := r.Update(cam); err != nil {
		return nil, err
	}
	return cam, nil
}
