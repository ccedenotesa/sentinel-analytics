package parser

import (
	"fmt"
	"testing"
	"time"

	"sentinel-analytics/internal/models"
)

// Test fixtures matching the plan: SSH successful login, brute-force (10 lines), sudo event.

func TestParseSSHFailed(t *testing.T) {
	line := "Aug 31 14:22:01 server sshd[1234]: Failed password for testuser from 192.168.1.100 port 22 ssh2"
	ev := ParseLine(line)
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Result != models.ResultFail {
		t.Errorf("expected ResultFail, got %s", ev.Result)
	}
	if ev.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", ev.Username)
	}
	if ev.IPOrigin != "192.168.1.100" {
		t.Errorf("expected IP '192.168.1.100', got '%s'", ev.IPOrigin)
	}
	if ev.EventType != models.EventTypeSSH {
		t.Errorf("expected EventTypeSSH, got %s", ev.EventType)
	}
}

func TestParseSSHAccepted(t *testing.T) {
	line := "Aug 31 14:25:00 server sshd[1235]: Accepted publickey for admin from 10.0.0.5 port 54321 ssh2"
	ev := ParseLine(line)
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Result != models.ResultSuccess {
		t.Errorf("expected ResultSuccess, got %s", ev.Result)
	}
	if ev.Username != "admin" {
		t.Errorf("expected username 'admin', got '%s'", ev.Username)
	}
}

func TestParseInvalidUser(t *testing.T) {
	line := "Aug 31 14:30:00 server sshd[1236]: Invalid user hacker from 203.0.113.50 port 22"
	ev := ParseLine(line)
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.Username != "hacker" {
		t.Errorf("expected username 'hacker', got '%s'", ev.Username)
	}
	if ev.Severity != models.SeverityHigh {
		t.Errorf("expected SeverityHigh, got %s", ev.Severity)
	}
}

// OpenSSH 9.8+ splits the daemon: session events are logged as
// "sshd-session[pid]" instead of "sshd[pid]". Lines taken from the VMware lab
// (pyme-srv, OpenSSH 10.2).
func TestParseSSHDSession(t *testing.T) {
	cases := []struct {
		name     string
		line     string
		result   models.EventResult
		username string
		severity models.Severity
	}{
		{
			name:     "failed password",
			line:     "Nov 10 01:28:04 pyme-srv sshd-session[21390]: Failed password for analista from 192.168.100.30 port 60560 ssh2",
			result:   models.ResultFail,
			username: "analista",
			severity: models.SeverityMedium,
		},
		{
			name:     "failed password, invalid user",
			line:     "Nov 10 01:28:05 pyme-srv sshd-session[21391]: Failed password for invalid user admin from 192.168.100.30 port 60562 ssh2",
			result:   models.ResultFail,
			username: "admin",
			severity: models.SeverityMedium,
		},
		{
			name:     "accepted password",
			line:     "Nov 10 01:30:00 pyme-srv sshd-session[21400]: Accepted password for analista from 192.168.100.30 port 60570 ssh2",
			result:   models.ResultSuccess,
			username: "analista",
			severity: models.SeverityLow,
		},
		{
			name:     "invalid user",
			line:     "Nov 10 01:28:05 pyme-srv sshd-session[21391]: Invalid user admin from 192.168.100.30 port 60562",
			result:   models.ResultFail,
			username: "admin",
			severity: models.SeverityHigh,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ev := ParseLine(c.line)
			if ev == nil {
				t.Fatal("expected event, got nil")
			}
			if ev.EventType != models.EventTypeSSH {
				t.Errorf("expected EventTypeSSH, got %s", ev.EventType)
			}
			if ev.Result != c.result {
				t.Errorf("expected result %s, got %s", c.result, ev.Result)
			}
			if ev.Username != c.username {
				t.Errorf("expected username %q, got %q", c.username, ev.Username)
			}
			if ev.IPOrigin != "192.168.100.30" {
				t.Errorf("expected IP '192.168.100.30', got %q", ev.IPOrigin)
			}
			if ev.Severity != c.severity {
				t.Errorf("expected severity %s, got %s", c.severity, ev.Severity)
			}
		})
	}
}

// Only "sshd" and "sshd-session" are accepted as process names.
func TestParseSSHDOtherProcessIgnored(t *testing.T) {
	for _, proc := range []string{"sshd-sessionx", "notsshd-other", "xsshd-fake"} {
		line := fmt.Sprintf("Nov 10 01:28:04 pyme-srv %s[21390]: Failed password for analista from 192.168.100.30 port 60560 ssh2", proc)
		if ev := ParseLine(line); ev != nil {
			t.Errorf("process %q should not be parsed, got %+v", proc, ev)
		}
	}
}

func TestParseSudo(t *testing.T) {
	line := "Aug 31 15:00:00 server sudo: admin : TTY=pts/0 ; PWD=/home/admin ; USER=root ; COMMAND=/bin/apt update"
	ev := ParseLine(line)
	if ev == nil {
		t.Fatal("expected event, got nil")
	}
	if ev.EventType != models.EventTypeSudo {
		t.Errorf("expected EventTypeSudo, got %s", ev.EventType)
	}
	if ev.Username != "admin" {
		t.Errorf("expected username 'admin', got '%s'", ev.Username)
	}
}

func TestParseBruteForceSimulation(t *testing.T) {
	// Simulate 10 rapid failed attempts (plan fixture: brute-force scenario)
	parsed := 0
	for i := 0; i < 10; i++ {
		line := fmt.Sprintf("Aug 31 14:22:%02d server sshd[%d]: Failed password for root from 45.33.32.156 port 22 ssh2", i, 1234+i)
		ev := ParseLine(line)
		if ev != nil {
			parsed++
			if ev.IPOrigin != "45.33.32.156" {
				t.Errorf("expected IP '45.33.32.156', got '%s'", ev.IPOrigin)
			}
		}
	}
	if parsed != 10 {
		t.Errorf("expected 10 parsed events from brute-force sim, got %d", parsed)
	}
}

func TestParseUnrecognizedLine(t *testing.T) {
	lines := []string{
		"Aug 31 14:00:00 server kernel: [12345.678] random kernel message",
		"just some random text",
		"",
	}
	for _, line := range lines {
		if ev := ParseLine(line); ev != nil {
			t.Errorf("expected nil for unrecognized line %q, got event", line)
		}
	}
}

// BenchmarkParseLine measures ns/op for the parser — key metric for the 50x claim.
func BenchmarkParseLine(b *testing.B) {
	line := "Aug 31 14:22:01 server sshd[1234]: Failed password for testuser from 192.168.1.100 port 22 ssh2"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ParseLine(line)
	}
}

func BenchmarkParseAccepted(b *testing.B) {
	line := "Aug 31 14:25:00 server sshd[1235]: Accepted publickey for admin from 10.0.0.5 port 54321 ssh2"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		ParseLine(line)
	}
}

func TestParseUFWBlock(t *testing.T) {
	cases := []struct {
		name, line, ip, proto string
		port                  int
	}{
		{"with uptime prefix",
			"Nov  9 22:10:01 pyme-srv kernel: [ 1234.567890] [UFW BLOCK] IN=ens33 OUT= MAC=00:0c:29:aa:bb:cc SRC=192.168.100.30 DST=192.168.100.20 LEN=44 TOS=0x00 PREC=0x00 TTL=42 ID=4321 PROTO=TCP SPT=51234 DPT=3306 WINDOW=1024 RES=0x00 SYN URGP=0",
			"192.168.100.30", "tcp", 3306},
		{"without uptime prefix (journald)",
			"Nov  9 22:10:02 192.168.100.20 kernel: [UFW BLOCK] IN=ens33 OUT= SRC=192.168.100.30 DST=192.168.100.20 LEN=40 PROTO=UDP SPT=40000 DPT=161 LEN=20",
			"192.168.100.30", "udp", 161},
		{"icmp has no port",
			"Nov  9 22:10:03 pyme-srv kernel: [UFW BLOCK] IN=ens33 OUT= SRC=192.168.100.30 DST=192.168.100.20 LEN=84 PROTO=ICMP TYPE=8 CODE=0 ID=1 SEQ=1",
			"192.168.100.30", "icmp", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ev := ParseLine(tc.line)
			if ev == nil {
				t.Fatal("expected event, got nil")
			}
			if ev.EventType != models.EventTypeFirewall || ev.Result != models.ResultBlocked {
				t.Errorf("type/result = %s/%s", ev.EventType, ev.Result)
			}
			if ev.IPOrigin != tc.ip || ev.Protocol != tc.proto || ev.DstPort != tc.port {
				t.Errorf("ip/proto/port = %s/%s/%d, want %s/%s/%d", ev.IPOrigin, ev.Protocol, ev.DstPort, tc.ip, tc.proto, tc.port)
			}
			if ev.Severity != models.SeverityLow || ev.Username != "" {
				t.Errorf("severity/user = %s/%q", ev.Severity, ev.Username)
			}
		})
	}

	// UFW ALLOW/AUDIT lines are not blocks.
	if ev := ParseLine("Nov  9 22:10:04 pyme-srv kernel: [UFW ALLOW] IN=ens33 SRC=192.168.100.30 PROTO=TCP DPT=22"); ev != nil {
		t.Errorf("UFW ALLOW must be ignored, got %+v", ev)
	}
}

func TestParseTimestampLocationAndYear(t *testing.T) {
	gye := time.FixedZone("ECT", -5*3600)
	SetLocation(gye)
	defer func() { location = time.UTC; nowFunc = time.Now }()

	nowFunc = func() time.Time { return time.Date(2026, 11, 9, 20, 0, 0, 0, gye) }
	ts := parseTimestamp("Nov  9 19:45:00")
	if want := time.Date(2026, 11, 9, 19, 45, 0, 0, gye); !ts.Equal(want) || ts.Hour() != 19 {
		t.Errorf("ts = %v, want %v (local hour 19)", ts, want)
	}
	if got := ts.UTC().Format(time.RFC3339); got != "2026-11-10T00:45:00Z" {
		t.Errorf("UTC = %s", got)
	}

	// A December line read on January 1st belongs to the previous year.
	nowFunc = func() time.Time { return time.Date(2027, 1, 1, 0, 5, 0, 0, gye) }
	if ts := parseTimestamp("Dec 31 23:59:00"); ts.Year() != 2026 {
		t.Errorf("year = %d, want 2026", ts.Year())
	}
	// Tomorrow (clock skew of the sender) stays in the current year.
	if ts := parseTimestamp("Jan  2 00:01:00"); ts.Year() != 2027 {
		t.Errorf("year = %d, want 2027", ts.Year())
	}
}
