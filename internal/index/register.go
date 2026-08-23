package index

import "fmt"

// Register adds a segment entry to the index and persists the change. The
// caller must already have made the recording file durable; Register refuses
// entries that are not marked sealed.
func (idx *Index) Register(e Entry) error {
	if !e.Sealed {
		return fmt.Errorf("index: refusing to register unsealed entry %s", e.Key())
	}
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
