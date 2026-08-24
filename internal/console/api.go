// Package console exposes the operator HTTP API and the four embedded pages
// (cameras, playback, alarms, audit) backed by every subsystem.
package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"videosentry/internal/alarm"
	"videosentry/internal/audit"
	"videosentry/internal/camera"
	"videosentry/internal/index"
	"videosentry/internal/ingest"
	"videosentry/internal/ns"
	"videosentry/internal/playback"
	"videosentry/internal/retention"
	"videosentry/internal/segment"
	"videosentry/internal/snapshot"
	"videosentry/internal/stats"
)

// Deps carries every subsystem the console wires together.
type Deps struct {
	NS        *ns.Registry
	Cameras   *camera.Registry
	Ingest    *ingest.Ingestor
	Segments  *segment.Store
	Cursor    *segment.Cursor
	Finalizer *segment.Finalizer
	Index     *index.Index
	Playback  *playback.Playback
	Alarms    *alarm.Registry
	Snapshots *snapshot.Saver
	Retention *retention.Retention
	Stats     *stats.Publisher
	Audit     *audit.EventStore
	Clock     func() time.Time
}

// Server is the console HTTP server.
type Server struct {
	deps   Deps
	router chi.Router
}

// New builds the console handler.
func New(deps Deps) http.Handler {
	if deps.Clock == nil {
		deps.Clock = time.Now
	}
	s := &Server{deps: deps}
	s.routes()
	return s.router
}

func (s *Server) now() time.Time {
	return s.deps.Clock().UTC()
}
