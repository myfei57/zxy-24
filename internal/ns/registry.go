package ns

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"
)

// Registry persists namespaces and channels to a single JSON file and serves
// all code lookups used by cameras, alarms and the console.
type Registry struct {
	mu        sync.RWMutex
	path      string
	namespaces map[string]*Namespace
	channels   map[string]*Channel
	byCode     map[string]string
}

// ErrNotFound is returned when a namespace or channel cannot be located.
var ErrNotFound = errors.New("ns: not found")

// ErrDuplicateCode is returned when a channel code is already registered in
// the same namespace.
var ErrDuplicateCode = errors.New("ns: duplicate channel code")

// NewRegistry loads or initializes the namespace registry at path.
func NewRegistry(path string) (*Registry, error) {
	r := &Registry{
		path:       path,
		namespaces: map[string]*Namespace{},
		channels:   map[string]*Channel{},
		byCode:     map[string]string{},
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// AddNamespace registers a new namespace and persists it.
func (r *Registry) AddNamespace(code, name string) (*Namespace, error) {
	nsValue, err := NewNamespace(code, name, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.namespaces {
		if existing.Code == nsValue.Code {
			return nil, fmt.Errorf("%w: %s", ErrDuplicateCode, nsValue.Code)
		}
	}
	r.namespaces[nsValue.ID] = nsValue
	if err := r.save(); err != nil {
		delete(r.namespaces, nsValue.ID)
		return nil, err
	}
	return nsValue, nil
}

// ListNamespaces returns all namespaces ordered by code.
func (r *Registry) ListNamespaces() []Namespace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Namespace, 0, len(r.namespaces))
	for _, nsValue := range r.namespaces {
		out = append(out, *nsValue)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// AddChannel registers a channel inside a namespace and persists it.
func (r *Registry) AddChannel(namespaceID, code, name, timezone string) (*Channel, error) {
	ch, err := NewChannel(namespaceID, code, name, timezone, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.namespaces[namespaceID]; !ok {
		return nil, fmt.Errorf("%w: namespace %s", ErrNotFound, namespaceID)
	}
	if _, ok := r.byCode[ch.Code]; ok {
		return nil, fmt.Errorf("%w: %s", ErrDuplicateCode, ch.Code)
	}
	r.channels[ch.ID] = ch
	r.byCode[ch.Code] = ch.ID
	if err := r.save(); err != nil {
		delete(r.channels, ch.ID)
		delete(r.byCode, ch.Code)
		return nil, err
	}
	return ch, nil
}

// GetChannel returns a channel by identifier.
func (r *Registry) GetChannel(id string) (*Channel, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ch, ok := r.channels[id]
	if !ok {
		return nil, ErrNotFound
	}
	copyValue := *ch
	return &copyValue, nil
}

// ListChannels returns channels ordered by code.
func (r *Registry) ListChannels() []Channel {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Channel, 0, len(r.channels))
	for _, ch := range r.channels {
		out = append(out, *ch)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// save writes the registry atomically via a temporary file and rename.
func (r *Registry) save() error {
	doc := struct {
		Namespaces map[string]*Namespace `json:"namespaces"`
		Channels   map[string]*Channel   `json:"channels"`
	}{
		Namespaces: r.namespaces,
		Channels:   r.channels,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}

// load reads a previously persisted registry, tolerating a missing file on
// first start.
func (r *Registry) load() error {
	data, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc struct {
		Namespaces map[string]*Namespace `json:"namespaces"`
		Channels   map[string]*Channel   `json:"channels"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	for id, nsValue := range doc.Namespaces {
		r.namespaces[id] = nsValue
	}
	for id, ch := range doc.Channels {
		r.channels[id] = ch
		r.byCode[ch.Code] = id
	}
	return nil
}
