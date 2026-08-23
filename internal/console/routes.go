package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) routes() {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Get("/", s.handleIndex)
	r.Get("/cameras", s.handleCamerasPage)
	r.Get("/playback", s.handlePlaybackPage)
	r.Get("/alarms", s.handleAlarmsPage)
	r.Get("/audit", s.handleAuditPage)
	r.Get("/assets/style.css", s.handleStyle)
	r.Get("/assets/app.js", s.handleAppJS)

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", s.handleHealth)

		api.Get("/namespaces", s.handleListNamespaces)
		api.Post("/namespaces", s.handleCreateNamespace)
		api.Get("/channels", s.handleListChannels)
		api.Post("/channels", s.handleCreateChannel)
		api.Post("/channels/{channelID}/disable", s.handleDisableChannel)

		api.Get("/cameras", s.handleListCameras)
		api.Post("/cameras", s.handleRegisterCamera)
		api.Post("/cameras/{cameraID}/heartbeat", s.handleCameraHeartbeat)
		api.Post("/cameras/{cameraID}/drop", s.handleCameraDrop)
		api.Post("/cameras/{cameraID}/reconnect", s.handleCameraReconnect)
		api.Post("/cameras/{cameraID}/resume", s.handleCameraResume)

		api.Post("/ingest/{cameraID}/frames", s.handleIngestFrames)
		api.Post("/segments/{cameraID}/finalize", s.handleFinalizeCamera)
		api.Get("/segments", s.handleListSegments)
		api.Get("/index/{cameraID}", s.handleIndexTimeline)
		api.Get("/storage/audit", s.handleStorageAudit)

		api.Post("/playback/{cameraID}/open", s.handleOpenPlayback)
		api.Post("/playback/{cameraID}/step", s.handlePlaybackStep)
		api.Get("/playback/{cameraID}/gaps", s.handlePlaybackGaps)
		api.Get("/playback/{cameraID}/stitch", s.handlePlaybackStitch)
		api.Post("/playback/{sessionID}/end", s.handleEndPlayback)

		api.Get("/alarms", s.handleListAlarms)
		api.Post("/alarms", s.handleRaiseAlarm)
		api.Post("/alarms/{alarmID}/ack", s.handleAckAlarm)
		api.Post("/alarms/{alarmID}/close", s.handleCloseAlarm)
		api.Get("/alarms/{alarmID}/window", s.handleAlarmWindow)
		api.Get("/snapshots", s.handleListSnapshots)
		api.Get("/snapshots/{snapshotID}", s.handleSnapshot)
		api.Delete("/snapshots/{snapshotID}", s.handleDeleteSnapshot)

		api.Post("/retention/run", s.handleRetentionRun)
		api.Get("/stats", s.handleStats)
		api.Get("/audit", s.handleAudit)
	})

	s.router = r
}

// handleIndex redirects the console root to the cameras page.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/cameras", http.StatusFound)
}
