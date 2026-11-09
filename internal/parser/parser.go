package parser

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"sentinel-analytics/internal/models"
)

// Compiled regex patterns — compiled once at init, reused across all goroutines.
// This is the single biggest performance win vs Python's re.search() per line.
var (
	// SSH failed password: "Failed password for user from 1.2.3.4 port 22 ssh2"
	reSSHFailed = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd\[\d+\]:\s+Failed password for (invalid user )?(.+?) from ([\d.]+) port (\d+)`,
	)

	// SSH accepted password: "Accepted password for user from 1.2.3.4 port 22 ssh2"
	reSSHAccepted = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd\[\d+\]:\s+Accepted \w+ for (.+?) from ([\d.]+) port (\d+)`,
	)

	// Sudo command: "user : TTY=pts/0 ; PWD=/home/user ; USER=root ; COMMAND=/bin/ls"
	reSudo = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sudo:\s+(.+?) :.*COMMAND=(.+)`,
	)

	// Invalid user attempt: "Invalid user admin from 1.2.3.4 port 22"
	reInvalidUser = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd\[\d+\]:\s+Invalid user (.+?) from ([\d.]+)`,
	)

	// su session: "su: (to root) user on pts/0" or "su: pam_unix(su:session): session opened for user root"
	reSu = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+su[:\[].*(?:to |user )(.+?)(?:\s+on|\s+by|$)`,
	)
)

// currentYear caches the year for timestamp parsing (auth.log timestamps lack year).
var currentYear = time.Now().Year()

// ParseLine attempts to parse a single auth.log line into a SecurityEvent.
// Returns nil if the line does not match any known pattern.
// This function is safe for concurrent use — no shared mutable state.
func ParseLine(line string) *models.SecurityEvent {
	if ev := parseSSHFailed(line); ev != nil {
		return ev
	}
	if ev := parseSSHAccepted(line); ev != nil {
		return ev
	}
	if ev := parseSudo(line); ev != nil {
		return ev
	}
	if ev := parseInvalidUser(line); ev != nil {
		return ev
	}
	if ev := parseSu(line); ev != nil {
		return ev
	}
	return nil
}

func parseSSHFailed(line string) *models.SecurityEvent {
	m := reSSHFailed.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	ts := parseTimestamp(m[1])
	port, _ := strconv.Atoi(m[5])
	_ = port // available for future use

	username := m[3]
	if strings.HasPrefix(m[2], "invalid user") {
		// Already captured in m[3]
	}

	return &models.SecurityEvent{
		Timestamp: ts,
		IPOrigin: m[4],
		Username: username,
		Result:   models.ResultFail,
		EventType: models.EventTypeSSH,
		Severity:  models.SeverityMedium, // elevated later by enrichment if brute-force
		RawLine:   line,
	}
}

func parseSSHAccepted(line string) *models.SecurityEvent {
	m := reSSHAccepted.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return &models.SecurityEvent{
		Timestamp:  parseTimestamp(m[1]),
		IPOrigin:   m[3],
		Username:   m[2],
		Result:    models.ResultSuccess,
		EventType: models.EventTypeSSH,
		Severity:  models.SeverityLow,
		RawLine:   line,
	}
}

func parseSudo(line string) *models.SecurityEvent {
	m := reSudo.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return &models.SecurityEvent{
		Timestamp:  parseTimestamp(m[1]),
		Username:   m[2],
		Result:    models.ResultSuccess,
		EventType: models.EventTypeSudo,
		Severity:  models.SeverityMedium,
		RawLine:   line,
	}
}

func parseInvalidUser(line string) *models.SecurityEvent {
	m := reInvalidUser.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return &models.SecurityEvent{
		Timestamp:  parseTimestamp(m[1]),
		IPOrigin:   m[3],
		Username:   m[2],
		Result:    models.ResultFail,
		EventType: models.EventTypeSSH,
		Severity:  models.SeverityHigh,
		RawLine:   line,
	}
}

func parseSu(line string) *models.SecurityEvent {
	m := reSu.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	return &models.SecurityEvent{
		Timestamp:  parseTimestamp(m[1]),
		Username:   strings.TrimSpace(m[2]),
		Result:    models.ResultSuccess,
		EventType: models.EventTypeSu,
		Severity:  models.SeverityMedium,
		RawLine:   line,
	}
}

// parseTimestamp parses syslog timestamp format "Aug 31 14:22:01".
// auth.log does not include year, so we inject the current year.
func parseTimestamp(raw string) time.Time {
	// Normalize double spaces in single-digit days: "Aug  3" -> "Aug 3"
	normalized := strings.Join(strings.Fields(raw), " ")
	t, err := time.Parse("Jan 2 15:04:05", normalized)
	if err != nil {
		return time.Time{}
	}
	return t.AddDate(currentYear, 0, 0)
}
