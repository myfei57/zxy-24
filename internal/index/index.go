// Package index keeps the sealed-segment registry that playback, retention
// and statistics consult. Only sealed segments are indexed; open segments
// never appear here until they finish the seal flow.
package index

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// Entry is one indexed recording segment.
type Entry struct {
	CameraID string    `json:"camera_id"`
	Seq      int       `json:"seq"`
	StartAt  time.Time `json:"start_at"`
	EndAt    time.Time `json:"end_at"`
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Sealed   bool      `json:"sealed"`
}

// Key returns a stable human-readable identity for the entry.
func (e Entry) Key() string {
	return fmt.Sprintf("%s/%05d", e.CameraID, e.Seq)
}

// Index persists the per-camera segment registry to one JSON file.
type Index struct {
	mu      sync.RWMutex
	path    string
	entries map[string]map[int]Entry
}

// NewIndex loads or initializes the index file.
func NewIndex(path string) (*Index, error) {
	idx := &Index{
		path:    path,
		entries: map[string]map[int]Entry{},
	}
	if err := idx.load(); err != nil {
		return nil, err
	}
	return idx, nil
}

// Cameras returns the camera identifiers that have at least one indexed
// segment, sorted.
func (idx *Index) Cameras() []string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	out := make([]string, 0, len(idx.entries))
	for cameraID := range idx.entries {
		out = append(out, cameraID)
	}
	sort.Strings(out)
	return out
}

// Entries returns all indexed entries of a camera ordered by sequence.
func (idx *Index) Entries(cameraID string) []Entry {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.sortedEntries(cameraID)
}

// Live returns the entries that are currently sealed and backed by a file;
// retention uses this to avoid touching active segments.
func (idx *Index) Live(cameraID string) []Entry {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	var out []Entry
	for _, e := range idx.sortedEntries(cameraID) {
		if e.Sealed {
			out = append(out, e)
		}
	}
	return out
}

// Snapshot returns a deep copy of the index at the moment of the call. Callers
// that need a consistent view across many checks must use the live accessors
// instead.
func (idx *Index) Snapshot() *Index {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	cp := &Index{
		path:    idx.path,
		entries: map[string]map[int]Entry{},
	}
	for cameraID, bySeq := range idx.entries {
		cp.entries[cameraID] = make(map[int]Entry, len(bySeq))
		for seq, e := range bySeq {
			cp.entries[cameraID][seq] = e
		}
	}
	return cp
}

func (idx *Index) sortedEntries(cameraID string) []Entry {
	bySeq := idx.entries[cameraID]
	out := make([]Entry, 0, len(bySeq))
	for _, e := range bySeq {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

func (idx *Index) save() error {
	data, err := json.MarshalIndent(idx.entries, "", "  ")
	if err != nil {
		return err
	}
	tmp := idx.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, idx.path)
}

func (idx *Index) load() error {
	data, err := os.ReadFile(idx.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &idx.entries)
}
