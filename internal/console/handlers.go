package console

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"videosentry/internal/alarm"
	"videosentry/internal/audit"
	"videosentry/internal/playback"
	"videosentry/internal/stats"
)

type requestBody map[string]any

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readBody(r *http.Request) (requestBody, error) {
	var body requestBody
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return nil, err
	}
	return body, nil
}

func strField(body requestBody, key string) string {
	value, _ := body[key].(string)
	return value
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": s.now()})
}

func (s *Server) handleListNamespaces(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"namespaces": s.deps.NS.ListNamespaces()})
}

func (s *Server) handleCreateNamespace(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.deps.NS.AddNamespace(strField(body, "code"), strField(body, "name"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleListChannels(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"channels": s.deps.NS.ListChannels()})
}

func (s *Server) handleCreateChannel(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, err := s.deps.NS.AddChannel(
		strField(body, "namespace_id"),
		strField(body, "code"),
		strField(body, "name"),
		strField(body, "timezone"),
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleDisableChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	ch, err := s.deps.NS.DisableChannel(channelID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, ch)
}

func (s *Server) handleListCameras(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"cameras": s.deps.Cameras.List()})
}

func (s *Server) handleRegisterCamera(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	channelID := strField(body, "channel_id")
	if !s.channelEnabled(channelID) {
		writeError(w, http.StatusBadRequest, errors.New("channel is disabled or unknown"))
		return
	}
	cam, err := s.deps.Cameras.Register(channelID, strField(body, "name"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	_ = s.deps.Audit.Record(audit.NewEvent(audit.TypeCameraRegistered, cam.ID, "", cam.Name, s.now()))
	writeJSON(w, http.StatusCreated, cam)
}

func (s *Server) handleCameraHeartbeat(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	cam, err := s.deps.Cameras.Heartbeat(cameraID, s.now())
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	_ = s.deps.Audit.Record(audit.NewEvent(audit.TypeCameraHeartbeat, cam.ID, "", "heartbeat", s.now()))
	writeJSON(w, http.StatusOK, cam)
}

func (s *Server) handleCameraDrop(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	cam, err := s.deps.Cameras.Drop(cameraID, s.now())
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, cam)
}

func (s *Server) handleCameraReconnect(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	cam, err := s.deps.Cameras.Reconnect(cameraID, s.deps.Cursor)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	_ = s.deps.Audit.Record(audit.NewEvent(audit.TypeCameraReconnect, cam.ID, "", "cursor rebuilt", s.now()))
	writeJSON(w, http.StatusOK, cam)
}

func (s *Server) handleCameraResume(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	cam, err := s.deps.Cameras.ResumeAfterDrop(cameraID, s.deps.Finalizer, s.deps.Cursor)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	_ = s.deps.Audit.Record(audit.NewEvent(audit.TypeCameraResume, cam.ID, "", "open segment sealed", s.now()))
	writeJSON(w, http.StatusOK, cam)
}

func (s *Server) handleIngestFrames(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	at, err := parseTime(strField(body, "at"))
	if err != nil {
		at = s.now()
	}
	data, err := base64.StdEncoding.DecodeString(strField(body, "data_b64"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("bad data_b64: %w", err))
		return
	}
	result, err := s.deps.Ingest.IngestFrame(cameraID, at, data)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) handleFinalizeCamera(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	seg, err := s.deps.Ingest.Finalize(cameraID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	_ = s.deps.Audit.Record(audit.NewEvent(audit.TypeSegmentSealed, cameraID, "", seg.ID, s.now()))
	writeJSON(w, http.StatusOK, seg)
}

func (s *Server) handleListSegments(w http.ResponseWriter, r *http.Request) {
	cameraID := r.URL.Query().Get("camera")
	if cameraID == "" {
		writeError(w, http.StatusBadRequest, errors.New("camera query parameter required"))
		return
	}
	segs, err := s.deps.Segments.List(cameraID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"segments": segs})
}

func (s *Server) handleIndexTimeline(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	writeJSON(w, http.StatusOK, map[string]any{"entries": s.deps.Index.Timeline(cameraID)})
}

func (s *Server) handleStorageAudit(w http.ResponseWriter, _ *http.Request) {
	segs, err := s.deps.Segments.ListAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	type row struct {
		CameraID string `json:"camera_id"`
		Seq      int    `json:"seq"`
		State    string `json:"state"`
		OnDisk   bool   `json:"on_disk"`
		Indexed  bool   `json:"indexed"`
		Path     string `json:"path"`
	}
	rows := make([]row, 0, len(segs))
	for _, seg := range segs {
		_, indexed := s.deps.Index.Lookup(seg.CameraID, seg.Seq)
		rows = append(rows, row{
			CameraID: seg.CameraID,
			Seq:      seg.Seq,
			State:    string(seg.State),
			OnDisk:   s.deps.Segments.Exists(&seg),
			Indexed:  indexed,
			Path:     seg.Path,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

func (s *Server) handleOpenPlayback(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	from, err := parseTime(r.URL.Query().Get("from"))
	if err != nil {
		from = time.Time{}
	}
	var session *playback.Session
	if from.IsZero() {
		session, err = s.deps.Playback.Open(cameraID, 0)
	} else {
		session, err = s.deps.Playback.OpenRange(cameraID, from)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, session)
}

func (s *Server) handlePlaybackStep(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	sessionID := strField(body, "session_id")
	session, err := s.deps.Playback.Get(sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if session.CameraID != cameraID {
		writeError(w, http.StatusBadRequest, fmt.Errorf("session belongs to camera %s", session.CameraID))
		return
	}
	result, err := s.deps.Playback.Step(sessionID)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handlePlaybackGaps(w http.ResponseWriter, r *http.Request) {
	_ = chi.URLParam(r, "cameraID")
	sessionID := r.URL.Query().Get("session_id")
	session, err := s.deps.Playback.Get(sessionID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"gaps": playback.DescribeAll(session.Gaps())})
}

func (s *Server) handlePlaybackStitch(w http.ResponseWriter, r *http.Request) {
	cameraID := chi.URLParam(r, "cameraID")
	from, err := parseTime(r.URL.Query().Get("from"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("bad from: %w", err))
		return
	}
	to, err := parseTime(r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("bad to: %w", err))
		return
	}
	result, err := s.deps.Playback.Stitch(cameraID, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := playback.RequireFootage(result); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleEndPlayback(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	if err := s.deps.Playback.End(sessionID); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ended": sessionID})
}

func (s *Server) handleListAlarms(w http.ResponseWriter, _ *http.Request) {
	type alarmRow struct {
		alarm.Alarm
		HasSnapshot bool `json:"has_snapshot"`
		IsOpen      bool `json:"is_open"`
	}
	all := s.deps.Alarms.List()
	rows := make([]alarmRow, 0, len(all))
	for _, a := range all {
		rows = append(rows, alarmRow{Alarm: a, HasSnapshot: a.HasSnapshot(), IsOpen: a.IsOpen()})
	}
	writeJSON(w, http.StatusOK, map[string]any{"alarms": rows})
}

func (s *Server) handleRaiseAlarm(w http.ResponseWriter, r *http.Request) {
	body, err := readBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	at, err := parseTime(strField(body, "at"))
	if err != nil {
		at = s.now()
	}
	var still []byte
	if raw := strField(body, "still_b64"); raw != "" {
		still, err = base64.StdEncoding.DecodeString(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("bad still_b64: %w", err))
			return
		}
	}
	alarmValue, err := s.deps.Alarms.Raise(
		strField(body, "camera_id"),
		strField(body, "channel_code"),
		at,
		s.deps.Snapshots,
		still,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	_ = s.deps.Alarms.RecordRaisedEvent(alarmValue, s.deps.Audit, s.now())
	writeJSON(w, http.StatusCreated, alarmValue)
}

func (s *Server) handleAckAlarm(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	alarmValue, err := s.deps.Alarms.Ack(alarmID, s.now(), s.deps.Audit)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, alarmValue)
}

func (s *Server) handleCloseAlarm(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	alarmValue, err := s.deps.Alarms.Close(alarmID, s.now(), s.deps.Audit)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, alarmValue)
}

func (s *Server) handleAlarmWindow(w http.ResponseWriter, r *http.Request) {
	alarmID := chi.URLParam(r, "alarmID")
	entries, err := s.deps.Alarms.ResolveWindow(alarmID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"window": entries})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshotID := chi.URLParam(r, "snapshotID")
	if !s.deps.Snapshots.Exists(snapshotID) {
		writeError(w, http.StatusNotFound, errors.New("snapshot not found"))
		return
	}
	data, err := s.deps.Snapshots.Read(snapshotID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func (s *Server) handleListSnapshots(w http.ResponseWriter, _ *http.Request) {
	snapshots, err := s.deps.Snapshots.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snapshots": snapshots})
}

func (s *Server) handleDeleteSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshotID := chi.URLParam(r, "snapshotID")
	if err := s.deps.Snapshots.Remove(snapshotID); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": snapshotID})
}

func (s *Server) handleRetentionRun(w http.ResponseWriter, _ *http.Request) {
	result, err := s.deps.Retention.Run(s.now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	for i := 0; i < result.Deleted && i < len(result.Candidates); i++ {
		e := result.Candidates[i]
		_ = s.deps.Audit.Record(audit.NewEvent(
			audit.TypeSegmentDeleted,
			e.CameraID,
			"",
			fmt.Sprintf("segment %05d removed by retention", e.Seq),
			s.now(),
		))
	}
	_ = s.deps.Audit.Record(audit.NewEvent(
		audit.TypeRetentionRun,
		"",
		"",
		fmt.Sprintf("deleted %d segments", result.Deleted),
		s.now(),
	))
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) channelEnabled(channelID string) bool {
	ch, err := s.deps.NS.GetChannel(channelID)
	if err != nil {
		return false
	}
	return ch.Enabled
}

func (s *Server) handleStats(w http.ResponseWriter, _ *http.Request) {
	published, err := s.deps.Stats.PublishAll(s.now())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	ledger := s.deps.Stats.Ledger()
	rows := make([]stats.Report, 0, len(published))
	for _, cameraID := range ledger.Cameras() {
		rows = append(rows, stats.Summarize(cameraID, ledger.SealedTotal(cameraID), ledger.Published(cameraID)))
	}
	_ = ledger.Persist()
	writeJSON(w, http.StatusOK, map[string]any{"published": published, "reports": rows})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	events, err := s.deps.Audit.List(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, errors.New("empty time")
	}
	return time.Parse(time.RFC3339, value)
}
