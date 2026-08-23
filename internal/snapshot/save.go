package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// ErrQuota is returned when a still would exceed the gallery quota.
var ErrQuota = errors.New("snapshot: gallery quota exceeded")

// Saver writes snapshot payloads to a gallery directory with a durable
// temp-file-then-rename sequence.
type Saver struct {
	root  string
	quota int64
}

// NewSaver creates a snapshot saver rooted at dir.
func NewSaver(dir string) *Saver {
	return &Saver{root: dir}
}

// Save persists a still and returns its record. The returned record is only
// non-nil when the file is fully durable on disk (synced, renamed, and its
// metadata written); any failure — quota, I/O, or otherwise — returns a nil
// record and an error, so callers can distinguish a real capture from a
// dropped one and never attach a non-existent still to an alarm.
func (s *Saver) Save(alarmID, cameraID string, at time.Time, data []byte) (*Snapshot, error) {
	if len(data) == 0 {
		return nil, ErrNoPayload
	}
	if s.quota > 0 && int64(len(data)) > s.quota {
		return nil, ErrQuota
	}
	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return nil, err
	}
	snap := NewSnapshot(alarmID, cameraID, at, len(data), "")
	snap.Path = s.pathFor(snap.ID)
	tmp := snap.Path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, snap.Path); err != nil {
		return nil, err
	}
	meta, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}
	metaPath := s.metaPath(snap.ID)
	if err := os.WriteFile(metaPath, meta, 0o644); err != nil {
		return nil, err
	}
	return snap, nil
}

// SetQuota caps the size of a single still in bytes; zero means unlimited.
func (s *Saver) SetQuota(bytes int64) {
	s.quota = bytes
}

func (s *Saver) pathFor(id string) string {
	return filepath.Join(s.root, id+".snap")
}

func (s *Saver) metaPath(id string) string {
	return filepath.Join(s.root, id+".json")
}
