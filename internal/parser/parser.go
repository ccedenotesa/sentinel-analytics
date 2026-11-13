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
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd(?:-session)?\[\d+\]:\s+Failed password for (invalid user )?(.+?) from ([\d.]+) port (\d+)`,
	)

	// SSH accepted password: "Accepted password for user from 1.2.3.4 port 22 ssh2"
	reSSHAccepted = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd(?:-session)?\[\d+\]:\s+Accepted \w+ for (.+?) from ([\d.]+) port (\d+)`,
	)

	// Sudo command: "user : TTY=pts/0 ; PWD=/home/user ; USER=root ; COMMAND=/bin/ls"
	reSudo = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sudo:\s+(.+?) :.*COMMAND=(.+)`,
	)

	// Invalid user attempt: "Invalid user admin from 1.2.3.4 port 22"
	reInvalidUser = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+sshd(?:-session)?\[\d+\]:\s+Invalid user (.+?) from ([\d.]+)`,
	)

	// su session: "su: (to root) user on pts/0" or "su: pam_unix(su:session): session opened for user root"
	reSu = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+su[:\[].*(?:to |user )(.+?)(?:\s+on|\s+by|$)`,
	)

	// UFW block (kernel facility), with or without the "[uptime]" prefix:
	// "kernel: [123.45] [UFW BLOCK] IN=ens33 ... SRC=1.2.3.4 DST=... PROTO=TCP SPT=40000 DPT=22 ..."
	// ICMP has no DPT.
	reUFW = regexp.MustCompile(
		`(\w+\s+\d+\s+[\d:]+)\s+\S+\s+kernel:.*\[UFW BLOCK\].*?\sSRC=([0-9A-Fa-f.:]+)\s.*?\sPROTO=(\w+)(?:\s.*?\sDPT=(\d+))?`,
	)
)

// location is the timezone of the syslog timestamps; set it with SetLocation
// before ingesting. nowFunc is replaceable in tests.
var (
	location = time.UTC
	nowFunc  = time.Now
)

// SetLocation sets the timezone used to interpret syslog timestamps, which
// carry neither zone nor year. Call once at startup, before parsing.
func SetLocation(loc *time.Location) {
	if loc != nil {
		location = loc
	}
}

// ParseLine attempts to parse a single auth.log line into a SecurityEvent.
// Returns nil if the line does not match any known pattern.
// This function is safe for concurrent use — no shared mutable state.
func ParseLine(line string) *models.SecurityEvent {
	if ev := parseUFW(line); ev != nil {
		return ev
	}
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
		IPOrigin:  m[4],
		Username:  username,
		Result:    models.ResultFail,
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
		Timestamp: parseTimestamp(m[1]),
		IPOrigin:  m[3],
		Username:  m[2],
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
		Timestamp: parseTimestamp(m[1]),
		Username:  m[2],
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
		Timestamp: parseTimestamp(m[1]),
		IPOrigin:  m[3],
		Username:  m[2],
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
		Timestamp: parseTimestamp(m[1]),
		Username:  strings.TrimSpace(m[2]),
		Result:    models.ResultSuccess,
		EventType: models.EventTypeSu,
		Severity:  models.SeverityMedium,
		RawLine:   line,
	}
}

func parseUFW(line string) *models.SecurityEvent {
	if !strings.Contains(line, "[UFW BLOCK]") {
		return nil
	}
	m := reUFW.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	port := 0
	if m[4] != "" {
		port, _ = strconv.Atoi(m[4])
	}
	return &models.SecurityEvent{
		Timestamp: parseTimestamp(m[1]),
		IPOrigin:  m[2],
		Result:    models.ResultBlocked,
		EventType: models.EventTypeFirewall,
		Severity:  models.SeverityLow,
		DstPort:   port,
		Protocol:  strings.ToLower(m[3]),
		RawLine:   line,
	}
}

// parseTimestamp parses the syslog timestamp "Aug 31 14:22:01" in the
// configured location. The line has no year: it takes the current year, or
// the previous one when that would put the event more than a day in the
// future (a December line read in January).
func parseTimestamp(raw string) time.Time {
	// Normalize double spaces in single-digit days: "Aug  3" -> "Aug 3"
	normalized := strings.Join(strings.Fields(raw), " ")
	t, err := time.Parse("Jan 2 15:04:05", normalized)
	if err != nil {
		return time.Time{}
	}
	now := nowFunc().In(location)
	ts := time.Date(now.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, location)
	if ts.After(now.Add(24 * time.Hour)) {
		ts = ts.AddDate(-1, 0, 0)
	}
	return ts
}
