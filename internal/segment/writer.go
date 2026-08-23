package segment

import "bytes"

const flushThreshold = 4 * 1024

// Writer buffers frame bytes and appends them to a segment recording file in
// batches. It implements io.Writer so ingest pipelines can stream frames.
type Writer struct {
	store   *Store
	seg     *Segment
	pending bytes.Buffer
}

// NewWriter creates a buffered writer bound to a segment.
func NewWriter(store *Store, seg *Segment) *Writer {
	store.Acquire(seg)
	return &Writer{store: store, seg: seg}
}

// Write buffers data, flushing to disk once the buffer exceeds the threshold.
func (w *Writer) Write(p []byte) (int, error) {
	if w.seg.IsSealed() {
		return 0, errSealedWrite
	}
	if w.seg.State == StateOpen {
		if err := w.seg.MarkWriting(); err != nil {
			return 0, err
		}
	}
	n, _ := w.pending.Write(p)
	if w.pending.Len() >= flushThreshold {
		if err := w.Flush(); err != nil {
			return n, err
		}
	}
	return n, nil
}

// Flush pushes buffered bytes into the recording file.
func (w *Writer) Flush() error {
	if w.pending.Len() == 0 {
		return nil
	}
	if err := w.store.Append(w.seg, w.pending.Bytes()); err != nil {
		return err
	}
	w.pending.Reset()
	return nil
}

// Segment returns the segment being written.
func (w *Writer) Segment() *Segment {
	return w.seg
}

// Close flushes remaining bytes; it does not seal the segment.
func (w *Writer) Close() error {
	err := w.Flush()
	w.store.Release(w.seg)
	return err
}
