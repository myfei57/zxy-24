package stats

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
)

// Ledger accumulates sealed durations and the last published total per
// camera. The sealed side is fed by the segment finalizer; the published side
// is written by the publisher.
type Ledger struct {
	mu        sync.Mutex
	path      string
	sealed    map[string]int64
	published map[string]int64
}

// NewLedger loads or initializes the duration ledger.
func NewLedger(path string) *Ledger {
	return &Ledger{
		path:      path,
		sealed:    map[string]int64{},
		published: map[string]int64{},
	}
}

// AddSealed folds the sealed duration of a camera into the ledger. The
// finalizer calls this only after the segment is durable and indexed.
func (l *Ledger) AddSealed(cameraID string, seconds int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sealed[cameraID] += seconds
}

// SealedTotal returns the accumulated sealed seconds for a camera.
func (l *Ledger) SealedTotal(cameraID string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sealed[cameraID]
}

// Published returns the last published total for a camera.
func (l *Ledger) Published(cameraID string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.published[cameraID]
}

// SetPublished records a newly published total.
func (l *Ledger) SetPublished(cameraID string, seconds int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.published[cameraID] = seconds
}

// Cameras returns the cameras present in the ledger, sorted.
func (l *Ledger) Cameras() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	seen := map[string]bool{}
	for id := range l.sealed {
		seen[id] = true
	}
	for id := range l.published {
		seen[id] = true
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Persist writes the ledger to disk.
func (l *Ledger) Persist() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	doc := struct {
		Sealed    map[string]int64 `json:"sealed"`
		Published map[string]int64 `json:"published"`
	}{
		Sealed:    l.sealed,
		Published: l.published,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}

// Load restores the ledger from disk.
func (l *Ledger) Load() error {
	data, err := os.ReadFile(l.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var doc struct {
		Sealed    map[string]int64 `json:"sealed"`
		Published map[string]int64 `json:"published"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	for id, v := range doc.Sealed {
		l.sealed[id] = v
	}
	for id, v := range doc.Published {
		l.published[id] = v
	}
	return nil
}
