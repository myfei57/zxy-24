package segment

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MetaStore reads and writes segment metadata files and answers state
// queries used by alarms, playback and retention.
type MetaStore struct {
	root string
}

// NewMetaStore creates a metadata store rooted at dir.
func NewMetaStore(dir string) *MetaStore {
	return &MetaStore{root: dir}
}

// Write persists the segment metadata atomically.
func (m *MetaStore) Write(seg *Segment) error {
	data, err := json.MarshalIndent(seg, "", "  ")
	if err != nil {
		return err
	}
	path := m.path(seg.CameraID, seg.Seq)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Read loads the metadata of one segment.
func (m *MetaStore) Read(cameraID string, seq int) (*Segment, error) {
	data, err := os.ReadFile(m.path(cameraID, seq))
	if err != nil {
		return nil, err
	}
	var seg Segment
	if err := json.Unmarshal(data, &seg); err != nil {
		return nil, err
	}
	if seg.Path == "" {
		seg.Path = filepath.Join(m.root, cameraID, fmt.Sprintf("%05d.rec", seq))
	}
	return &seg, nil
}

// Sealed reports the seal state of a segment.
func (m *MetaStore) Sealed(cameraID string, seq int) (bool, error) {
	if _, err := m.Read(cameraID, seq); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// OpenSegment returns the newest segment of a camera that is not sealed, or
// nil when every segment is sealed.
func (m *MetaStore) OpenSegment(cameraID string) (*Segment, error) {
	entries, err := os.ReadDir(filepath.Join(m.root, cameraID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var best *Segment
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".meta.json") || entry.IsDir() {
			continue
		}
		seq, err := strconv.Atoi(strings.TrimSuffix(name, ".meta.json"))
		if err != nil {
			continue
		}
		seg, err := m.Read(cameraID, seq)
		if err != nil {
			return nil, err
		}
		if seg.IsSealed() {
			continue
		}
		if best == nil || seg.Seq > best.Seq {
			best = seg
		}
	}
	return best, nil
}

// WindowRefs returns segments of a camera overlapping [from, to], sealed or
// not, ordered by sequence; the alarm window code filters on sealed state.
func (m *MetaStore) WindowRefs(cameraID string, from, to time.Time) ([]Segment, error) {
	segs, err := m.ListWindow(cameraID, from, to)
	if err != nil {
		return nil, err
	}
	return segs, nil
}

// ListWindow returns segments of a camera whose start time falls inside the
// given window.
func (m *MetaStore) ListWindow(cameraID string, from, to time.Time) ([]Segment, error) {
	all, err := m.List(cameraID)
	if err != nil {
		return nil, err
	}
	var out []Segment
	for _, seg := range all {
		if seg.StartAt.Before(to) && (seg.EndAt.IsZero() || seg.EndAt.After(from)) {
			out = append(out, seg)
		}
	}
	return out, nil
}

// List returns all metadata segments of a camera ordered by sequence.
func (m *MetaStore) List(cameraID string) ([]Segment, error) {
	entries, err := os.ReadDir(filepath.Join(m.root, cameraID))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Segment
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".meta.json") || entry.IsDir() {
			continue
		}
		seq, err := strconv.Atoi(strings.TrimSuffix(name, ".meta.json"))
		if err != nil {
			continue
		}
		seg, err := m.Read(cameraID, seq)
		if err != nil {
			return nil, err
		}
		out = append(out, *seg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}

func (m *MetaStore) path(cameraID string, seq int) string {
	return filepath.Join(m.root, cameraID, fmt.Sprintf("%05d.meta.json", seq))
}
