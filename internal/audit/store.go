package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"sync"
)

// ErrLogFull is returned when appending would exceed the audit log cap.
var ErrLogFull = errors.New("audit: log size cap exceeded")

// EventStore appends events to a JSONL file and reads them back.
type EventStore struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
}

// NewEventStore opens the event log file for appending.
func NewEventStore(path string) (*EventStore, error) {
	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		return nil, err
	}
	return &EventStore{path: path}, nil
}

// List returns the most recent events, newest first, up to limit.
func (es *EventStore) List(limit int) ([]Event, error) {
	f, err := os.Open(es.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var out []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var e Event
		if err := json.Unmarshal(line, &e); err != nil {
			continue
		}
		out = append(out, e)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SetMaxBytes caps the audit log size in bytes; zero means unlimited. Once
// the cap is reached, new events are refused until the log is rotated.
func (es *EventStore) SetMaxBytes(max int64) {
	es.mu.Lock()
	defer es.mu.Unlock()
	es.maxBytes = max
}

func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return "."
}
