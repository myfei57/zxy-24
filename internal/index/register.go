package index

// Register adds a segment entry to the index and persists the change.
func (idx *Index) Register(e Entry) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if idx.entries[e.CameraID] == nil {
		idx.entries[e.CameraID] = map[int]Entry{}
	}
	idx.entries[e.CameraID][e.Seq] = e
	if err := idx.save(); err != nil {
		delete(idx.entries[e.CameraID], e.Seq)
		return err
	}
	return nil
}
