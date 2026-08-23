// Command videosentry starts the VideoSentry video surveillance recording and
// alarm retention platform. It wires every subsystem to one local data root
// and serves the operator console over HTTP.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"videosentry/internal/alarm"
	"videosentry/internal/audit"
	"videosentry/internal/camera"
	"videosentry/internal/console"
	"videosentry/internal/index"
	"videosentry/internal/ingest"
	"videosentry/internal/ns"
	"videosentry/internal/playback"
	"videosentry/internal/retention"
	"videosentry/internal/segment"
	"videosentry/internal/snapshot"
	"videosentry/internal/stats"
)

func main() {
	var (
		addr           = flag.String("addr", ":8080", "HTTP listen address")
		dataRoot       = flag.String("data", "data", "local data root")
		seed           = flag.Bool("demo", false, "seed demo namespaces, cameras and segments")
		storageQuota   = flag.Int64("storage-quota", 0, "per-segment byte quota (0 = unlimited)")
		snapshotQuota  = flag.Int64("snapshot-quota", 0, "per-still byte quota (0 = unlimited)")
		auditMaxBytes  = flag.Int64("audit-max-bytes", 0, "audit log size cap in bytes (0 = unlimited)")
	)
	flag.Parse()

	root, err := filepath.Abs(*dataRoot)
	if err != nil {
		log.Fatalf("resolve data root: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "segments"), 0o755); err != nil {
		log.Fatalf("create segments dir: %v", err)
	}
	for _, dir := range []string{"snapshots", "alarms", "audit", "index"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			log.Fatalf("create %s dir: %v", dir, err)
		}
	}

	nsRegistry, err := ns.NewRegistry(filepath.Join(root, "ns.json"))
	if err != nil {
		log.Fatalf("open namespace registry: %v", err)
	}
	cameraRegistry, err := camera.NewRegistry(filepath.Join(root, "cameras.json"))
	if err != nil {
		log.Fatalf("open camera registry: %v", err)
	}
	segments := segment.NewStore(filepath.Join(root, "segments"))
	segments.SetQuota(*storageQuota)
	idx, err := index.NewIndex(filepath.Join(root, "index", "index.json"))
	if err != nil {
		log.Fatalf("open segment index: %v", err)
	}
	cursor, err := segment.NewCursor(segments, filepath.Join(root, "index", "cursor.json"))
	if err != nil {
		log.Fatalf("open segment cursor: %v", err)
	}
	statsLedger := stats.NewLedger(filepath.Join(root, "stats.json"))
	if err := statsLedger.Load(); err != nil {
		log.Fatalf("open stats ledger: %v", err)
	}
	finalizer := segment.NewFinalizer(segments, idx, statsLedger)
	auditStore, err := audit.NewEventStore(filepath.Join(root, "audit", "events.jsonl"))
	if err != nil {
		log.Fatalf("open audit store: %v", err)
	}
	auditStore.SetMaxBytes(*auditMaxBytes)
	snapshotSaver := snapshot.NewSaver(filepath.Join(root, "snapshots"))
	snapshotSaver.SetQuota(*snapshotQuota)
	alarmRegistry, err := alarm.NewRegistry(filepath.Join(root, "alarms", "alarms.json"), segments, idx)
	if err != nil {
		log.Fatalf("open alarm registry: %v", err)
	}
	playbackSvc := playback.New(segments, idx)
	retentionSvc := retention.New(segments, idx, playbackSvc, retention.DefaultPolicy())
	publisher := stats.NewPublisher(statsLedger, segments, idx)
	allocator := ingest.NewAllocator(cursor)
	ingestor := ingest.NewIngestor(segments, finalizer, allocator)

	deps := console.Deps{
		NS:        nsRegistry,
		Cameras:   cameraRegistry,
		Ingest:    ingestor,
		Segments:  segments,
		Cursor:    cursor,
		Finalizer: finalizer,
		Index:     idx,
		Playback:  playbackSvc,
		Alarms:    alarmRegistry,
		Snapshots: snapshotSaver,
		Retention: retentionSvc,
		Stats:     publisher,
		Audit:     auditStore,
		Clock:     time.Now,
	}
	if *seed {
		if err := seedDemo(deps, root); err != nil {
			log.Fatalf("seed demo data: %v", err)
		}
	}

	handler := console.New(deps)
	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("videosentry listening on %s (data root %s)", *addr, root)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve: %v", err)
	}
}

// seedDemo loads a small park with two cameras and a handful of sealed
// segments so the operator pages show meaningful data on first start.
func seedDemo(deps console.Deps, root string) error {
	park, err := deps.NS.AddNamespace("park-east", "东园区")
	if err != nil {
		return err
	}
	gate, err := deps.NS.AddChannel(park.ID, "gate-1", "东门", "Asia/Shanghai")
	if err != nil {
		return err
	}
	yard, err := deps.NS.AddChannel(park.ID, "yard-3", "三号通道", "Asia/Shanghai")
	if err != nil {
		return err
	}
	now := deps.Clock()
	camA, err := deps.Cameras.Register(gate.ID, "东门球机")
	if err != nil {
		return err
	}
	camB, err := deps.Cameras.Register(yard.ID, "三号通道枪机")
	if err != nil {
		return err
	}
	for i := 0; i < 4; i++ {
		start := now.Add(-time.Duration(4-i) * 15 * time.Minute)
		seg, err := deps.Segments.Create(camA.ID, i+1, start)
		if err != nil {
			return err
		}
		if err := deps.Segments.Append(seg, frameBytes(i+1)); err != nil {
			return err
		}
		if _, err := deps.Finalizer.Finalize(seg); err != nil {
			return err
		}
	}
	if _, err := deps.Alarms.Raise(camB.ID, yard.Code, now.Add(-10*time.Minute), deps.Snapshots, []byte("demo-still-"+camB.ID)); err != nil {
		return err
	}
	return nil
}

// frameBytes returns a small deterministic recording payload for demo data.
func frameBytes(seq int) []byte {
	payload := make([]byte, 0, 8)
	for i := 0; i < 8; i++ {
		payload = append(payload, byte(seq+i))
	}
	return payload
}
