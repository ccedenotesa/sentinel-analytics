package parser

import (
	"fmt"
	"testing"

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
