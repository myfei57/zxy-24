package segment

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrQuota is returned when a write would exceed the storage quota.
var ErrQuota = errors.New("segment: storage quota exceeded")

// ErrSegmentInUse is returned when deleting a segment that a writer still
// holds open.
var ErrSegmentInUse = errors.New("segment: segment is in use")

// Store persists segment recording files and their metadata under one root.
// Recording files live in <root>/<camera>/<seq>.rec and metadata next to them
// as <seq>.meta.json.
type Store struct {
	root          string
	meta          *MetaStore
	quota         int64
	mu            sync.Mutex
	inUse         map[string]int
}

// NewStore creates a segment store rooted at dir.
func NewStore(dir string) *Store {
	s := &Store{root: dir, inUse: map[string]int{}}
	s.meta = NewMetaStore(dir)
	return s
}

// Meta exposes the metadata store backing the segment store.
func (s *Store) Meta() *MetaStore {
	return s.meta
}

// SetQuota configures the maximum total bytes a single segment may occupy.
// Zero means unlimited; the ingestor and retention respect the budget.
func (s *Store) SetQuota(bytes int64) {
	s.quota = bytes
}

// Acquire marks a segment as in use by a writer so retention cannot delete it
// mid-write.
func (s *Store) Acquire(seg *Segment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inUse[seg.CameraID+"/"+fmt.Sprintf("%05d", seg.Seq)]++
}

// Release unmarks a segment previously acquired by a writer.
func (s *Store) Release(seg *Segment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := seg.CameraID + "/" + fmt.Sprintf("%05d", seg.Seq)
	if s.inUse[key] > 1 {
		s.inUse[key]--
	} else {
		delete(s.inUse, key)
	}
}

// FilePath returns the recording file path for a camera and sequence.
func (s *Store) FilePath(cameraID string, seq int) string {
	return filepath.Join(s.root, cameraID, fmt.Sprintf("%05d.rec", seq))
}

// MetaPath returns the metadata path for a camera and sequence.
func (s *Store) MetaPath(cameraID string, seq int) string {
	return filepath.Join(s.root, cameraID, fmt.Sprintf("%05d.meta.json", seq))
}

// Create allocates a new open segment file and persists its metadata.
func (s *Store) Create(cameraID string, seq int, start time.Time) (*Segment, error) {
	if seq < 1 {
		return nil, fmt.Errorf("segment sequence must be positive: %d", seq)
	}
	dir := filepath.Join(s.root, cameraID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	seg := NewSegment(cameraID, seq, start, s.FilePath(cameraID, seq))
	if err := s.meta.Write(seg); err != nil {
		return nil, err
	}
	return seg, nil
}

// Append writes raw bytes to the segment recording file.
func (s *Store) Append(seg *Segment, data []byte) error {
	if seg.IsSealed() {
		return fmt.Errorf("segment %d of %s is sealed", seg.Seq, seg.CameraID)
	}
	if s.quota > 0 && seg.Size+int64(len(data)) > s.quota {
		return ErrQuota
	}
	f, err := os.OpenFile(seg.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	n, err := f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	seg.Size += int64(n)
	return s.meta.Write(seg)
}

// Durable ensures the recording file exists on disk and fsyncs it so its
// bytes survive a crash. A segment that never had bytes appended has no file
// yet; Durable creates an empty one so sealing never advertises a segment
// whose file is absent.
func (s *Store) Durable(seg *Segment) error {
	if s.quota > 0 && seg.Size > s.quota {
		return ErrQuota
	}
	f, err := os.OpenFile(seg.Path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// Exists reports whether the recording file is present on disk.
func (s *Store) Exists(seg *Segment) bool {
	info, err := os.Stat(seg.Path)
	return err == nil && !info.IsDir()
}

// Load reads the full recording file for a segment.
func (s *Store) Load(seg *Segment) ([]byte, error) {
	return os.ReadFile(seg.Path)
}

// Remove deletes the recording file; the metadata file is removed too so
// storage and metadata cannot drift.
func (s *Store) Remove(seg *Segment) error {
	s.mu.Lock()
	if s.inUse[seg.CameraID+"/"+fmt.Sprintf("%05d", seg.Seq)] > 0 {
		s.mu.Unlock()
		return fmt.Errorf("%w: %s/%05d", ErrSegmentInUse, seg.CameraID, seg.Seq)
	}
	s.mu.Unlock()
	if err := os.Remove(seg.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	metaPath := s.MetaPath(seg.CameraID, seg.Seq)
	if err := os.Remove(metaPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// List returns all segments of a camera ordered by sequence number, reading
// the metadata files (the recording files may be absent).
func (s *Store) List(cameraID string) ([]Segment, error) {
	entries, err := os.ReadDir(filepath.Join(s.root, cameraID))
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
		seg, err := s.meta.Read(cameraID, seq)
		if err != nil {
			return nil, err
		}
		out = append(out, *seg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}

// ListAll returns every segment of every camera ordered by camera then
// sequence; used by retention and statistics.
func (s *Store) ListAll() ([]Segment, error) {
	cameraDirs, err := os.ReadDir(s.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Segment
	for _, dir := range cameraDirs {
		if !dir.IsDir() {
			continue
		}
		segs, err := s.List(dir.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, segs...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CameraID != out[j].CameraID {
			return out[i].CameraID < out[j].CameraID
		}
		return out[i].Seq < out[j].Seq
	})
	return out, nil
}

// MaxSeq scans the camera directory and returns the highest sequence number
// seen, or zero when the camera has no segments.
func (s *Store) MaxSeq(cameraID string) (int, error) {
	segs, err := s.List(cameraID)
	if err != nil {
		return 0, err
	}
	max := 0
	for _, seg := range segs {
		if seg.Seq > max {
			max = seg.Seq
		}
	}
	return max, nil
}
