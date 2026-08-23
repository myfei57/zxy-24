package stats

import (
	"time"

	"videosentry/internal/index"
	"videosentry/internal/segment"
)

// Publisher computes the published duration of a camera from its sealed,
// indexed segments only.
type Publisher struct {
	ledger *Ledger
	store  *segment.Store
	index  *index.Index
}

// NewPublisher wires the publisher to the ledger, segment store and index.
func NewPublisher(ledger *Ledger, store *segment.Store, idx *index.Index) *Publisher {
	return &Publisher{
		ledger: ledger,
		store:  store,
		index:  idx,
	}
}

// Publish computes and records the sealed duration of one camera.
func (p *Publisher) Publish(cameraID string, now time.Time) (Published, error) {
	total := p.sealedSeconds(cameraID)
	p.ledger.SetPublished(cameraID, total)
	return Published{
		CameraID:      cameraID,
		SealedSeconds: total,
		TotalSeconds:  total,
		PublishedAt:   now.UTC(),
	}, nil
}

// PublishAll recomputes every camera known to the ledger.
func (p *Publisher) PublishAll(now time.Time) (map[string]Published, error) {
	out := map[string]Published{}
	for _, cameraID := range p.ledger.Cameras() {
		published, err := p.Publish(cameraID, now)
		if err != nil {
			return nil, err
		}
		out[cameraID] = published
	}
	return out, nil
}

// Ledger exposes the underlying duration ledger for reporting.
func (p *Publisher) Ledger() *Ledger {
	return p.ledger
}

// sealedSeconds sums the durations of the sealed, indexed segments of a
// camera. Open segments are never included.
func (p *Publisher) sealedSeconds(cameraID string) int64 {
	var total int64
	for _, e := range p.index.Live(cameraID) {
		if e.EndAt.IsZero() || e.StartAt.IsZero() || e.EndAt.Before(e.StartAt) {
			continue
		}
		total += int64(e.EndAt.Sub(e.StartAt).Seconds())
	}
	return total
}
