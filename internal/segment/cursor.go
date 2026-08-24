package segment

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

// ErrOpenSegment is returned when a resume operation needs a sealed previous
// segment but the camera still has an open one.
var ErrOpenSegment = errors.New("segment: previous segment still open")

// Cursor tracks the next segment sequence per camera and derives it from the
// real storage state when a camera reconnects.
type Cursor struct {
	mu      sync.Mutex
	store   *Store
	path    string
	current map[string]int
}

// NewCursor loads or creates the per-camera cursor file.
func NewCursor(store *Store, path string) (*Cursor, error) {
	c := &Cursor{
		store:   store,
		path:    path,
		current: map[string]int{},
	}
	if err := c.load(); err != nil {
		return nil, err
	}
	return c, nil
}

// Next returns the next segment sequence for a camera, advancing the cursor.
func (c *Cursor) Next(cameraID string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	seq := c.current[cameraID] + 1
	if seq < 1 {
		seq = 1
	}
	c.current[cameraID] = seq
	if err := c.save(); err != nil {
		c.current[cameraID] = seq - 1
		return 0, err
	}
	return seq, nil
}

// Max returns the highest sequence stored for the camera without changing
// the cursor.
func (c *Cursor) Max(cameraID string) (int, error) {
	return c.store.MaxSeq(cameraID)
}

// Rebuild reconciles the write cursor for a camera against the segments
// actually on disk and persists the result. A reconnect (or a process
// restart, a save failure or a retention sweep) can leave the in-memory
// cursor behind the real storage state; without this rebuild the next
// allocated sequence could land on a number already stored and overwrite the
// existing recording file. It stores and returns the highest sequence seen.
func (c *Cursor) Rebuild(cameraID string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	max, err := c.store.MaxSeq(cameraID)
	if err != nil {
		return 0, err
	}
	prev := c.current[cameraID]
	c.current[cameraID] = max
	if err := c.save(); err != nil {
		// Roll back so the in-memory cursor stays consistent with what is
		// persisted; the caller surfaces the error rather than writing with a
		// cursor that may not have been durably repaired.
		c.current[cameraID] = prev
		return 0, err
	}
	return max, nil
}

// Resume reconciles the write cursor for a camera after a reconnect: it
// refuses to advance while a previous segment is still open, then rebuilds the
// cursor from storage so the next allocated sequence follows the current
// maximum. It returns that maximum; Allocator.Next is what advances it by one
// to produce the next sequence to write.
func (c *Cursor) Resume(cameraID string) (int, error) {
	open, err := c.store.meta.OpenSegment(cameraID)
	if err != nil {
		return 0, err
	}
	if open != nil {
		return 0, fmt.Errorf("%w: seq %d", ErrOpenSegment, open.Seq)
	}
	return c.Rebuild(cameraID)
}

func (c *Cursor) save() error {
	data, err := json.MarshalIndent(c.current, "", "  ")
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
}

func (c *Cursor) load() error {
	data, err := os.ReadFile(c.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return json.Unmarshal(data, &c.current)
}
