// Package alarm models the alarm lifecycle (triggered, acknowledged, closed)
// and the ordering rules around it: a snapshot marker is attached only after
// the still is durable, a confirmation event is durable before the alarm is
// acknowledged, and the linked recording window only contains sealed
// segments.
package alarm

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// State is the alarm lifecycle state.
type State string

const (
	// StateTriggered means the alarm is new and unhandled.
	StateTriggered State = "triggered"
	// StateAcknowledged means an operator confirmed the alarm.
	StateAcknowledged State = "acknowledged"
	// StateClosed means the alarm was fully handled.
	StateClosed State = "closed"
)

// Alarm is one motion-detection event with its linked snapshot and recording
// window.
type Alarm struct {
	ID          string     `json:"id"`
	CameraID    string     `json:"camera_id"`
	ChannelCode string     `json:"channel_code"`
	TriggeredAt time.Time  `json:"triggered_at"`
	State       State      `json:"state"`
	SnapshotID  string     `json:"snapshot_id,omitempty"`
	Window      []string   `json:"window,omitempty"`
	AckedAt     *time.Time `json:"acked_at,omitempty"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`
}

// NewAlarm builds a triggered alarm record.
func NewAlarm(cameraID, channelCode string, at time.Time) *Alarm {
	return &Alarm{
		ID:          uuid.NewString(),
		CameraID:    cameraID,
		ChannelCode: channelCode,
		TriggeredAt: at.UTC(),
		State:       StateTriggered,
	}
}

// HasSnapshot reports whether the alarm claims an attached still.
func (a *Alarm) HasSnapshot() bool {
	return a.SnapshotID != ""
}

// IsOpen reports whether the alarm still needs operator action.
func (a *Alarm) IsOpen() bool {
	return a.State == StateTriggered || a.State == StateAcknowledged
}

// ErrNotFound is returned for unknown alarm identifiers.
var ErrNotFound = errors.New("alarm: not found")

// ErrNotTriggered is returned when acknowledging or closing a non-triggered
// alarm.
var ErrNotTriggered = errors.New("alarm: alarm is not triggered")

// Registry persists alarms and links them to segment windows.
type Registry struct {
	mu     sync.RWMutex
	path   string
	store  *segment.Store
	index  *index.Index
	alarms map[string]*Alarm
}

// NewRegistry loads or initializes the alarm registry.
func NewRegistry(path string, store *segment.Store, idx *index.Index) (*Registry, error) {
	r := &Registry{
		path:   path,
		store:  store,
		index:  idx,
		alarms: map[string]*Alarm{},
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	return r, nil
}

// Get returns an alarm by identifier.
func (r *Registry) Get(id string) (*Alarm, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.alarms[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	copyValue := *a
	return &copyValue, nil
}

// List returns alarms ordered by trigger time, newest first.
func (r *Registry) List() []Alarm {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Alarm, 0, len(r.alarms))
	for _, a := range r.alarms {
		out = append(out, *a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TriggeredAt.After(out[j].TriggeredAt) })
	return out
}

func (r *Registry) persist(a *Alarm) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	prev, existed := r.alarms[a.ID]
	r.alarms[a.ID] = a
	if err := r.save(); err != nil {
		if existed {
			r.alarms[a.ID] = prev
		} else {
			delete(r.alarms, a.ID)
		}
		return err
	}
	return nil
}

func (r *Registry) save() error {
	data, err := json.MarshalIndent(r.alarms, "", "  ")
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
	return json.Unmarshal(data, &r.alarms)
}
