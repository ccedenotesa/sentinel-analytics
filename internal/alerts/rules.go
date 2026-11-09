package alerts

import (
	"fmt"
	"time"

	"sentinel-analytics/internal/models"
)

// Rule defines an alert condition that is evaluated against incoming events.
type Rule struct {
	Name        string
	Description string
	Severity    models.Severity
	Cooldown    time.Duration
	Evaluate    func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert
}

// RuleContext provides accumulated state for rule evaluation.
type RuleContext struct {
	RecentFailsByIP map[string]int
	LastAlertTime   map[string]time.Time
}

// NewRuleContext initializes a fresh rule evaluation context.
func NewRuleContext() *RuleContext {
	return &RuleContext{
		RecentFailsByIP: make(map[string]int),
		LastAlertTime:   make(map[string]time.Time),
	}
}

// DefaultRules returns the alert rules matching the project plan.
func DefaultRules(bruteForceThreshold int, offHoursStart, offHoursEnd int) []Rule {
	return []Rule{
		{
			Name:        "brute_force",
			Description: "Detects brute-force SSH attacks (>N failed attempts/min from same IP)",
			Severity:    models.SeverityCritical,
			Cooldown:    5 * time.Minute,
			Evaluate: func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert {
				if event.Result != models.ResultFail || event.IPOrigin == "" {
					return nil
				}
				ctx.RecentFailsByIP[event.IPOrigin]++
				count := ctx.RecentFailsByIP[event.IPOrigin]
				if count >= bruteForceThreshold {
					return &models.Alert{
						ID:       fmt.Sprintf("bf-%s-%d", event.IPOrigin, time.Now().Unix()),
						RuleName: "brute_force",
						Severity: models.SeverityCritical,
						Message:  fmt.Sprintf("ALERTA: Posible brute-force detectado desde %s (%d intentos fallidos)", event.IPOrigin, count),
						SourceIP: event.IPOrigin,
						Username: event.Username,
						Count:    count,
						Timestamp: time.Now(),
					}
				}
				return nil
			},
		},
		{
			Name:        "off_hours_access",
			Description: "Detects successful logins outside business hours (08:00-18:00 Mon-Fri)",
			Severity:    models.SeverityMedium,
			Cooldown:    15 * time.Minute,
			Evaluate: func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert {
				if event.Result != models.ResultSuccess {
					return nil
				}
				hour := event.Timestamp.Hour()
				weekday := event.Timestamp.Weekday()
				isWeekend := weekday == time.Saturday || weekday == time.Sunday
				isOffHours := hour < offHoursStart || hour >= offHoursEnd

				if isWeekend || isOffHours {
					return &models.Alert{
						ID:        fmt.Sprintf("oh-%s-%d", event.IPOrigin, time.Now().Unix()),
						RuleName:  "off_hours_access",
						Severity:  models.SeverityMedium,
						Message:   fmt.Sprintf("Acceso fuera de horario: %s desde %s a las %s", event.Username, event.IPOrigin, event.Timestamp.Format("15:04")),
						SourceIP:  event.IPOrigin,
						Username:  event.Username,
						Count:     1,
						Timestamp: time.Now(),
					}
				}
				return nil
			},
		},
		{
			Name:        "invalid_user",
			Description: "Detects login attempts with non-existent usernames",
			Severity:    models.SeverityHigh,
			Cooldown:    5 * time.Minute,
			Evaluate: func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert {
				if event.Severity != models.SeverityHigh || event.Result != models.ResultFail {
					return nil
				}
				return &models.Alert{
					ID:        fmt.Sprintf("iu-%s-%d", event.IPOrigin, time.Now().Unix()),
					RuleName:  "invalid_user",
					Severity:  models.SeverityHigh,
					Message:   fmt.Sprintf("Intento con usuario inexistente '%s' desde %s", event.Username, event.IPOrigin),
					SourceIP:  event.IPOrigin,
					Username:  event.Username,
					Count:     1,
					Timestamp: time.Now(),
				}
			},
		},
	}
}
