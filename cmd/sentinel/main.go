package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // embedded zoneinfo: SENTINEL_TZ works without OS tzdata

	"sentinel-analytics/internal/alerts"
	"sentinel-analytics/internal/api"
	"sentinel-analytics/internal/config"
	"sentinel-analytics/internal/enrichment"
	"sentinel-analytics/internal/parser"
	"sentinel-analytics/internal/storage"
	"sentinel-analytics/internal/watcher"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	restrictUmask()
	log.Printf("=== Sentinel Analytics EC v%s ===", api.Version)

	// Load configuration (env vars or defaults)
	cfg := config.Default()
	if err := cfg.ValidateToken(); err != nil {
		log.Fatalf("[config] fatal: invalid APIToken: %v", err)
	}
	log.Printf("[config] watch_dir=%s db=%s api=%s workers=%d tz=%s",
		cfg.LogWatchDir, cfg.DBPath, cfg.APIAddr, cfg.WorkerCount, cfg.Location)
	parser.SetLocation(cfg.Location)
	storage.SetDisplayLocation(cfg.Location)

	// ── Initialize Storage (SQLite with WAL mode) ──
	store, err := storage.New(cfg.DBPath, cfg.BatchSize, cfg.BatchTimeout)
	if err != nil {
		log.Fatalf("[storage] init failed: %v", err)
	}
	defer store.Close()
	log.Println("[storage] SQLite initialized (WAL mode)")

	// ── Initialize GeoIP Enrichment ──
	var geo *enrichment.GeoEnricher
	if _, err := os.Stat(cfg.GeoIPPath); err == nil {
		geo, err = enrichment.NewGeoEnricher(cfg.GeoIPPath)
		if err != nil {
			log.Printf("[geoip] warning: failed to load %s: %v (continuing without geolocation)", cfg.GeoIPPath, err)
		} else {
			defer geo.Close()
			log.Printf("[geoip] loaded %s", cfg.GeoIPPath)
		}
	} else {
		log.Printf("[geoip] database not found at %s (continuing without geolocation)", cfg.GeoIPPath)
	}

	// ── Initialize Severity Engine ──
	severityEngine := enrichment.NewSeverityEngine(cfg.BruteForceThreshold, 1*time.Minute)

	// ── Initialize Alert Engine ──
	rules := alerts.DefaultRules(cfg.BruteForceThreshold, cfg.OffHoursStart, cfg.OffHoursEnd, cfg.PortScanThreshold)
	alertEngine := alerts.NewEngine(rules)

	// Reset brute-force counters every minute
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			alertEngine.ResetCounters()
		}
	}()

	// ── Processing Pipeline ──
	// Line handler: parse -> enrich -> classify -> store -> alert
	handleLine := func(line string, sourcePath string, pos watcher.Position) {
		event := parser.ParseLine(line)
		if event == nil {
			return // unrecognized line, skip
		}
		event.SourceFile = sourcePath
		event.SourceInode = pos.Inode
		event.SourceOffset = pos.Offset

		// GeoIP enrichment
		if geo != nil {
			geo.Enrich(event)
		}

		// Severity classification (may escalate based on accumulated context)
		severityEngine.Classify(event, cfg.OffHoursStart, cfg.OffHoursEnd)

		// Persist to SQLite (batched)
		store.Insert(event)

		// Evaluate alert rules and push to WebSocket subscribers
		alertEngine.Evaluate(event)
	}

	// ── Start File Watcher ──
	w := watcher.New(cfg.LogWatchDir, handleLine)
	offsets, err := store.LoadOffsets()
	if err != nil {
		log.Fatalf("[storage] cannot load ingest offsets: %v", err)
	}
	w.SetOffsets(offsets)
	log.Printf("[watcher] resuming %d file(s) from persisted offsets", len(offsets))
	go func() {
		if err := w.Start(); err != nil {
			log.Fatalf("[watcher] error: %v", err)
		}
	}()

	// ── Start API Server ──
	srv := api.NewServerWithAuth(cfg.APIAddr, store.DB(), alertEngine, cfg.APIToken, cfg.AllowedOrigins)
	log.Println("[api] token authentication enabled")
	log.Printf("[api] websocket allowed origins: %v", cfg.AllowedOrigins)
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("[api] server error: %v", err)
		}
	}()

	// ── Graceful Shutdown ──
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[sentinel] shutting down...")
	w.Stop()
	log.Println("[sentinel] goodbye")
}
