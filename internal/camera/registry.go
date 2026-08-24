package camera

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a camera identifier is unknown.
var ErrNotFound = errors.New("camera: not found")

// Registry persists cameras to one JSON file and serves lookups for ingest,
// playback and the console.
type Registry struct {
	mu      sync.RWMutex
	path    string
	cameras map[string]*Camera
}

// NewRegistry loads or initializes the camera registry.
func NewRegistry(path string) (*Registry, error) {
	r := &Registry{
		path:    path,
		cameras: map[string]*Camera{},
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Register creates a camera and persists it.
func (r *Registry) Register(channelID, name string) (*Camera, error) {
	cam, err := NewCamera(channelID, name, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cameras[cam.ID] = cam
	if err := r.save(); err != nil {
		delete(r.cameras, cam.ID)
		return nil, err
	}
	return cam, nil
}

// Get returns a camera by identifier.
func (r *Registry) Get(id string) (*Camera, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cam, ok := r.cameras[id]
	if !ok {
		return nil, ErrNotFound
	}
	copyValue := *cam
	return &copyValue, nil
}

// List returns all cameras ordered by name.
func (r *Registry) List() []Camera {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Camera, 0, len(r.cameras))
	for _, cam := range r.cameras {
		out = append(out, *cam)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Update persists a changed camera record.
func (r *Registry) Update(cam *Camera) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.cameras[cam.ID]; !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, cam.ID)
	}
	prev := r.cameras[cam.ID]
	r.cameras[cam.ID] = cam
	if err := r.save(); err != nil {
		r.cameras[cam.ID] = prev
		return err
	}
	return nil
}

func (r *Registry) save() error {
	data, err := json.MarshalIndent(r.cameras, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}

func (r *Registry) load() error {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &r.cameras)
}
