package snapshot

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// List returns all snapshots in the gallery ordered by taken time.
func (s *Saver) List() ([]Snapshot, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Snapshot
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") || entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.root, name))
		if err != nil {
			return nil, err
		}
		var snap Snapshot
		if err := json.Unmarshal(data, &snap); err != nil {
			continue
		}
		out = append(out, snap)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TakenAt.Before(out[j].TakenAt) })
	return out, nil
}

// Get returns the snapshot record by identifier.
func (s *Saver) Get(id string) (*Snapshot, error) {
	data, err := os.ReadFile(s.metaPath(id))
	if err != nil {
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// Read returns the payload bytes of a snapshot.
func (s *Saver) Read(id string) ([]byte, error) {
	snap, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(snap.Path)
}

// Exists reports whether a snapshot record and its file are present.
func (s *Saver) Exists(id string) bool {
	snap, err := s.Get(id)
	if err != nil {
		return false
	}
	info, err := os.Stat(snap.Path)
	return err == nil && !info.IsDir()
}

// Remove deletes a snapshot payload and its metadata.
func (s *Saver) Remove(id string) error {
	snap, err := s.Get(id)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if err := os.Remove(snap.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Remove(s.metaPath(id))
}
