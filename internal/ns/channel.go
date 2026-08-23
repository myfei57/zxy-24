package ns

// DisableChannel turns a channel off so cameras attached to it stop being
// eligible for new recording sessions.
func (r *Registry) DisableChannel(id string) (*Channel, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch, ok := r.channels[id]
	if !ok {
		return nil, ErrNotFound
	}
	ch.Enabled = false
	if err := r.save(); err != nil {
		ch.Enabled = true
		return nil, err
	}
	copyValue := *ch
	return &copyValue, nil
}
