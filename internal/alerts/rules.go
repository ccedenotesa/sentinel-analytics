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
	// PortsByIP holds the distinct "port/proto" pairs blocked per source IP
	// since the last reset (one minute window, see Engine.ResetCounters).
	PortsByIP     map[string]map[string]struct{}
	LastAlertTime map[string]time.Time
}

// NewRuleContext initializes a fresh rule evaluation context.
func NewRuleContext() *RuleContext {
	return &RuleContext{
		RecentFailsByIP: make(map[string]int),
		PortsByIP:       make(map[string]map[string]struct{}),
		LastAlertTime:   make(map[string]time.Time),
	}
}

// DefaultRules returns the alert rules matching the project plan.
func DefaultRules(bruteForceThreshold int, offHoursStart, offHoursEnd int, portScanThreshold int) []Rule {
	return []Rule{
		{
			Name:        "brute_force",
			Description: "Detects brute-force SSH attacks (>N failed attempts/min from same IP)",
			Severity:    models.SeverityCritical,
			Cooldown:    5 * time.Minute,
			Evaluate: func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert {
				if event.Result != models.ResultFail || event.EventType != models.EventTypeSSH || event.IPOrigin == "" {
					return nil
				}
				ctx.RecentFailsByIP[event.IPOrigin]++
				count := ctx.RecentFailsByIP[event.IPOrigin]
				if count >= bruteForceThreshold {
					return &models.Alert{
						ID:        fmt.Sprintf("bf-%s-%d", event.IPOrigin, time.Now().Unix()),
						RuleName:  "brute_force",
						Severity:  models.SeverityCritical,
						Message:   fmt.Sprintf("ALERTA: Posible brute-force detectado desde %s (%d intentos fallidos)", event.IPOrigin, count),
						SourceIP:  event.IPOrigin,
						Username:  event.Username,
						Count:     count,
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
					// sudo/su are local: they carry no source IP.
					origin := "desde " + event.IPOrigin
					idKey := event.IPOrigin
					if event.IPOrigin == "" {
						origin = fmt.Sprintf("(%s local)", event.EventType)
						idKey = "user-" + event.Username
					}
					return &models.Alert{
						ID:        fmt.Sprintf("oh-%s-%d", idKey, time.Now().Unix()),
						RuleName:  "off_hours_access",
						Severity:  models.SeverityMedium,
						Message:   fmt.Sprintf("Acceso fuera de horario: %s %s a las %s", event.Username, origin, event.Timestamp.Format("15:04")),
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
		{
			Name:        "port_scan",
			Description: "Detects port scans (>=N distinct ports blocked by the firewall per minute from the same IP)",
			Severity:    models.SeverityHigh,
			Cooldown:    5 * time.Minute,
			Evaluate: func(event *models.SecurityEvent, ctx *RuleContext) *models.Alert {
				if event.EventType != models.EventTypeFirewall || event.IPOrigin == "" || portScanThreshold <= 0 {
					return nil
				}
				ports := ctx.PortsByIP[event.IPOrigin]
				if ports == nil {
					ports = make(map[string]struct{})
					ctx.PortsByIP[event.IPOrigin] = ports
				}
				ports[fmt.Sprintf("%d/%s", event.DstPort, event.Protocol)] = struct{}{}
				if len(ports) < portScanThreshold {
					return nil
				}
				return &models.Alert{
					ID:        fmt.Sprintf("ps-%s-%d", event.IPOrigin, time.Now().Unix()),
					RuleName:  "port_scan",
					Severity:  models.SeverityHigh,
					Message:   fmt.Sprintf("Posible escaneo de puertos desde %s (%d puertos distintos bloqueados)", event.IPOrigin, len(ports)),
					SourceIP:  event.IPOrigin,
					Count:     len(ports),
					Timestamp: time.Now(),
				}
			},
		},
	}
}
