package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"database/sql"

	_ "github.com/mattn/go-sqlite3"
	"sentinel-analytics/internal/models"
)

func newTestServer(t *testing.T) (*Server, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE security_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp DATETIME NOT NULL,
			ip_origin TEXT NOT NULL DEFAULT '',
			username TEXT NOT NULL DEFAULT '',
			result TEXT NOT NULL DEFAULT 'unknown',
			event_type TEXT NOT NULL DEFAULT 'ssh',
			severity TEXT NOT NULL DEFAULT 'low',
			country TEXT NOT NULL DEFAULT '',
			city TEXT NOT NULL DEFAULT '',
			latitude REAL NOT NULL DEFAULT 0,
			longitude REAL NOT NULL DEFAULT 0,
			raw_line TEXT NOT NULL DEFAULT '',
			source_file TEXT NOT NULL DEFAULT '',
			dst_port INTEGER NOT NULL DEFAULT 0,
			protocol TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	for _, row := range []struct {
		ts, ip, user, result, eventType, severity string
	}{
		{"2026-10-25T03:15:00Z", "203.0.113.10", "admin", "fail", "ssh", "critical"},
		{"2026-10-25T04:15:00Z", "203.0.113.10", "root", "fail", "ssh", "high"},
		{"2026-10-25T05:15:00Z", "192.168.1.5", "deploy", "success", "sudo", "low"},
	} {
		if _, err := db.Exec(
			`INSERT INTO security_events (timestamp, ip_origin, username, result, event_type, severity, raw_line)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			row.ts, row.ip, row.user, row.result, row.eventType, row.severity, "line for "+row.user,
		); err != nil {
			t.Fatalf("insert event: %v", err)
		}
	}

	return &Server{db: db}, db
}

func TestHandleEventsReturnsTotalAndFilters(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(
		"GET",
		"/api/events?result=fail&event_type=ssh&q=admin&start=2026-10-25T00:00:00Z&end=2026-10-26T00:00:00Z",
		nil,
	)
	rec := httptest.NewRecorder()

	srv.handleEvents(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Total-Count"); got != "1" {
		t.Fatalf("expected X-Total-Count 1, got %q", got)
	}

	var events []models.SecurityEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatalf("decode events: %v", err)
	}
	if len(events) != 1 || events[0].Username != "admin" {
		t.Fatalf("unexpected events: %+v", events)
	}
}

func TestHandleSummary(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest(
		"GET",
		"/api/stats/summary?start=2026-10-25T00:00:00Z&end=2026-10-26T00:00:00Z",
		nil,
	)
	rec := httptest.NewRecorder()

	srv.handleSummary(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var summary models.StatsSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summary.EventsTotal != 3 || summary.FailedTotal != 2 || summary.CriticalEvents != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.UniqueFailedIPs != 1 {
		t.Fatalf("expected 1 unique failed IP, got %d", summary.UniqueFailedIPs)
	}
}

func TestHandleExportCSV(t *testing.T) {
	srv, _ := newTestServer(t)
	req := httptest.NewRequest("GET", "/api/events/export?format=csv", nil)
	rec := httptest.NewRecorder()

	srv.handleExport(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Fatalf("expected CSV content type, got %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, ".csv") {
		t.Fatalf("expected CSV filename, got %q", cd)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "timestamp,ip_origin") {
		t.Fatalf("missing CSV header: %q", body)
	}
	if !strings.Contains(body, "203.0.113.10") {
		t.Fatalf("missing event row: %q", body)
	}
}

func TestParseQueryTime(t *testing.T) {
	got, err := parseQueryTime("2026-10-25T03:15:00Z", false)
	if err != nil {
		t.Fatalf("parse RFC3339: %v", err)
	}
	if !got.Equal(time.Date(2026, 10, 25, 3, 15, 0, 0, time.UTC)) {
		t.Fatalf("unexpected RFC3339 time: %v", got)
	}

	got, err = parseQueryTime("2026-10-25", true)
	if err != nil {
		t.Fatalf("parse date end: %v", err)
	}
	if !got.Equal(time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("expected inclusive end-of-day, got %v", got)
	}

	if _, err := parseQueryTime("not-a-date", false); err == nil {
		t.Fatal("expected invalid date error")
	}
}

func TestCSVSafe(t *testing.T) {
	if got := csvSafe("admin"); got != "admin" {
		t.Fatalf("unexpected normal value: %q", got)
	}
	if got := csvSafe("=cmd|' /C calc'!A0"); !strings.HasPrefix(got, "'") {
		t.Fatalf("expected formula prefix, got %q", got)
	}
}

func TestHandlePortTraffic(t *testing.T) {
	server, db := newTestServer(t)
	for _, row := range []struct {
		ip    string
		port  int
		proto string
	}{
		{"203.0.113.30", 22, "tcp"},
		{"203.0.113.30", 22, "tcp"},
		{"203.0.113.31", 22, "tcp"},
		{"203.0.113.30", 443, "tcp"},
	} {
		if _, err := db.Exec(
			`INSERT INTO security_events (timestamp, ip_origin, result, event_type, severity, dst_port, protocol)
			 VALUES ('2026-10-25T06:00:00Z', ?, 'blocked', 'firewall', 'low', ?, ?)`,
			row.ip, row.port, row.proto,
		); err != nil {
			t.Fatalf("insert firewall event: %v", err)
		}
	}

	req := httptest.NewRequest("GET", "/api/stats/port-traffic?start=2026-10-25&end=2026-10-25", nil)
	rec := httptest.NewRecorder()
	server.handlePortTraffic(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}

	var got []models.StatsPortTraffic
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("rows = %d, want 2: %+v", len(got), got)
	}
	if got[0].Port != 22 || got[0].Count != 3 || got[0].SourceIPs != 2 || got[0].Protocol != "tcp" {
		t.Errorf("first row = %+v, want port 22, 3 hits, 2 IPs", got[0])
	}
	if got[1].Port != 443 || got[1].Count != 1 {
		t.Errorf("second row = %+v", got[1])
	}
}

func TestParseEventFilterAcceptsFirewall(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/events?event_type=firewall&result=blocked", nil)
	f, err := parseEventFilter(req)
	if err != nil {
		t.Fatalf("parseEventFilter: %v", err)
	}
	if f.EventType != models.EventTypeFirewall || f.Result != models.ResultBlocked {
		t.Errorf("filter = %+v", f)
	}
}
