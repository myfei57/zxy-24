package index

// Remove deletes an entry from the index and persists the change.
func (idx *Index) Remove(e Entry) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	bySeq, ok := idx.entries[e.CameraID]
	if !ok {
		return nil
	}
	delete(bySeq, e.Seq)
	if len(bySeq) == 0 {
		delete(idx.entries, e.CameraID)
	}
	if err := idx.save(); err != nil {
		idx.entries[e.CameraID][e.Seq] = e
		return err
	}
	return nil
}
