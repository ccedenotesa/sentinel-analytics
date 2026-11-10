package enrichment

import (
	"sync"
	"time"

	"sentinel-analytics/internal/models"
)

// SeverityEngine classifies event severity using a sliding window approach.
// It tracks failed attempts per IP within a time window to detect brute-force patterns.
type SeverityEngine struct {
	threshold int           // failed attempts per window to trigger critical
	window    time.Duration // sliding window size
	tracker   map[string][]time.Time
	mu        sync.Mutex
}

// NewSeverityEngine creates a severity classifier.
// threshold: max failed attempts before escalating to critical (plan default: 5)
// window: time window for counting attempts (plan default: 1 minute)
func NewSeverityEngine(threshold int, window time.Duration) *SeverityEngine {
	return &SeverityEngine{
		threshold: threshold,
		window:    window,
		tracker:   make(map[string][]time.Time),
	}
}

// Classify sets the severity on an event based on accumulated context.
// Rules:
//   - SSH failed + >threshold attempts/window from same IP = CRITICAL
//   - SSH failed with invalid user = HIGH
//   - SSH failed (normal) = MEDIUM
//   - Sudo/su events = MEDIUM
//   - Successful login = LOW
//   - Successful login outside business hours = MEDIUM
func (s *SeverityEngine) Classify(event *models.SecurityEvent, offHoursStart, offHoursEnd int) {
	// Track failed attempts for brute-force detection
	if event.Result == models.ResultFail && event.EventType == models.EventTypeSSH && event.IPOrigin != "" {
		s.mu.Lock()
		now := event.Timestamp
		if now.IsZero() {
			now = time.Now()
		}

		// Prune old entries outside the window
		key := event.IPOrigin
		var recent []time.Time
		for _, t := range s.tracker[key] {
			if now.Sub(t) <= s.window {
				recent = append(recent, t)
			}
		}
		recent = append(recent, now)
		s.tracker[key] = recent
		count := len(recent)
		s.mu.Unlock()

		if count >= s.threshold {
			event.Severity = models.SeverityCritical
			return
		}
	}

	// Off-hours check for successful logins
	if event.Result == models.ResultSuccess {
		hour := event.Timestamp.Hour()
		weekday := event.Timestamp.Weekday()
		isWeekend := weekday == time.Saturday || weekday == time.Sunday
		isOffHours := hour < offHoursStart || hour >= offHoursEnd

		if isWeekend || isOffHours {
			event.Severity = models.SeverityMedium
			return
		}
	}

	// Default: keep the severity set by the parser
}
