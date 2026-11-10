package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration for Sentinel Analytics.
// Values can be overridden via environment variables.
type Config struct {
	// LogWatchDir is the directory to monitor for new/updated log files.
	LogWatchDir string

	// DBPath is the file path for the SQLite database.
	DBPath string

	// GeoIPPath is the file path for the MaxMind GeoLite2 database.
	GeoIPPath string

	// APIAddr is the listen address for the HTTP/WebSocket server.
	APIAddr string

	// WorkerCount is the number of parallel parser goroutines.
	WorkerCount int

	// BatchSize is the number of events to accumulate before flushing to SQLite.
	BatchSize int

	// BatchTimeout is the max time to wait before flushing an incomplete batch.
	BatchTimeout time.Duration

	// AlertCooldown prevents repeated alerts for the same rule within this duration.
	AlertCooldown time.Duration

	// BruteForceThreshold is the number of failed attempts per minute that triggers a critical alert.
	BruteForceThreshold int

	// PortScanThreshold is the number of distinct destination ports blocked by
	// the firewall for one source IP within a minute that triggers port_scan.
	PortScanThreshold int

	// Location is the timezone of the monitored servers' syslog timestamps
	// (env SENTINEL_TZ, IANA name). auth.log lines carry neither zone nor year.
	Location *time.Location

	// OffHoursStart and OffHoursEnd define the normal business hours (events outside = suspicious).
	OffHoursStart int // e.g. 8 for 08:00
	OffHoursEnd   int // e.g. 18 for 18:00

	// APIToken is a bearer token required on all /api/* endpoints and the
	// WebSocket upgrade (env SENTINEL_API_TOKEN). Must be >= 32 chars in production.
	APIToken string

	// AllowedOrigins is the list of origins allowed for WebSocket connections
	// (env SENTINEL_ALLOWED_ORIGINS, CSV). Default: https://localhost:8443.
	AllowedOrigins []string
}

// ValidateToken checks that the API token meets minimum security requirements.
// Returns an error if the token is empty or shorter than 32 characters.
func (c *Config) ValidateToken() error {
	if c.APIToken == "" {
		return fmt.Errorf("SENTINEL_API_TOKEN is required but not set")
	}
	if len(c.APIToken) < 32 {
		return fmt.Errorf("SENTINEL_API_TOKEN must be at least 32 characters (got %d)", len(c.APIToken))
	}
	return nil
}

// Default returns a Config with sensible defaults matching the project plan.
func Default() *Config {
	allowedOrigins := envList("SENTINEL_ALLOWED_ORIGINS")
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"https://localhost:8443"}
	}
	return &Config{
		LogWatchDir:         envOrDefault("SENTINEL_LOG_DIR", "/var/log/remote"),
		DBPath:              envOrDefault("SENTINEL_DB_PATH", "sentinel.db"),
		GeoIPPath:           envOrDefault("SENTINEL_GEOIP_PATH", "data/GeoLite2-City.mmdb"),
		APIAddr:             envOrDefault("SENTINEL_API_ADDR", ":8080"),
		WorkerCount:         envOrDefaultInt("SENTINEL_WORKERS", 4),
		BatchSize:           envOrDefaultInt("SENTINEL_BATCH_SIZE", 100),
		BatchTimeout:        time.Duration(envOrDefaultInt("SENTINEL_BATCH_TIMEOUT_MS", 1000)) * time.Millisecond,
		AlertCooldown:       time.Duration(envOrDefaultInt("SENTINEL_ALERT_COOLDOWN_S", 300)) * time.Second,
		BruteForceThreshold: envOrDefaultInt("SENTINEL_BRUTE_THRESHOLD", 5),
		PortScanThreshold:   envOrDefaultInt("SENTINEL_PORTSCAN_THRESHOLD", 10),
		Location:            loadLocation(envOrDefault("SENTINEL_TZ", "America/Guayaquil")),
		OffHoursStart:       envOrDefaultInt("SENTINEL_OFFHOURS_START", 8),
		OffHoursEnd:         envOrDefaultInt("SENTINEL_OFFHOURS_END", 18),
		APIToken:            os.Getenv("SENTINEL_API_TOKEN"),
		AllowedOrigins:      allowedOrigins,
	}
}

// envList parses a comma-separated environment variable into a trimmed slice.
func envList(key string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrDefaultInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// loadLocation resolves an IANA timezone name, falling back to UTC with a
// warning so a typo never stops ingestion.
func loadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		log.Printf("[config] warning: invalid SENTINEL_TZ %q (%v); using UTC", name, err)
		return time.UTC
	}
	return loc
}
