package storage

import (
	"database/sql"
	"testing"
	"time"

	"sentinel-analytics/internal/models"
)

func TestQueryHeatmapGroupsByHourAndWeekday(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	events := []string{
		"2026-10-25T03:15:00Z",
		"2026-10-25T03:45:00Z",
		"2026-10-26T15:20:00Z",
	}
	for _, timestamp := range events {
		if _, err := db.Exec(
			`INSERT INTO security_events (timestamp, ip_origin, username, result, event_type, severity)
			 VALUES (?, '203.0.113.10', 'admin', 'fail', 'ssh', 'high')`,
			timestamp,
		); err != nil {
			t.Fatalf("insert event: %v", err)
		}
	}

	start := time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC)
	cells, err := QueryHeatmap(db, start, end)
	if err != nil {
		t.Fatalf("query heatmap: %v", err)
	}

	if len(cells) != 2 {
		t.Fatalf("expected 2 heatmap cells, got %d: %+v", len(cells), cells)
	}

	got := map[[2]int]int{}
	for _, cell := range cells {
		got[[2]int{cell.Weekday, cell.Hour}] = cell.Count
	}

	if got[[2]int{0, 3}] != 2 {
		t.Errorf("expected Sunday 03:00 count 2, got %d", got[[2]int{0, 3}])
	}
	if got[[2]int{1, 15}] != 1 {
		t.Errorf("expected Monday 15:00 count 1, got %d", got[[2]int{1, 15}])
	}
}

func TestCountEventsAndSummary(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	insert := func(ts, ip, user, result, eventType, severity string) {
		t.Helper()
		if _, err := db.Exec(
			`INSERT INTO security_events (timestamp, ip_origin, username, result, event_type, severity)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			ts, ip, user, result, eventType, severity,
		); err != nil {
			t.Fatalf("insert event: %v", err)
		}
	}

	insert("2026-10-25T03:15:00Z", "203.0.113.10", "admin", "fail", "ssh", "critical")
	insert("2026-10-25T04:15:00Z", "203.0.113.10", "root", "fail", "ssh", "high")
	insert("2026-10-25T05:15:00Z", "192.168.1.5", "deploy", "success", "ssh", "low")
	insert("2026-10-25T06:15:00Z", "192.168.1.5", "deploy", "success", "sudo", "medium")
	insert("2026-10-26T07:15:00Z", "198.51.100.9", "admin", "fail", "ssh", "critical")

	start := time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC)

	summary, err := QuerySummary(db, start, end)
	if err != nil {
		t.Fatalf("query summary: %v", err)
	}
	if summary.EventsTotal != 5 {
		t.Fatalf("expected 5 events, got %d", summary.EventsTotal)
	}
	if summary.FailedTotal != 3 {
		t.Fatalf("expected 3 failures, got %d", summary.FailedTotal)
	}
	if summary.CriticalEvents != 2 {
		t.Fatalf("expected 2 critical events, got %d", summary.CriticalEvents)
	}
	if summary.UniqueFailedIPs != 2 {
		t.Fatalf("expected 2 unique failed IPs, got %d", summary.UniqueFailedIPs)
	}
	if summary.LastEventAt == nil || !summary.LastEventAt.Equal(time.Date(2026, 10, 26, 7, 15, 0, 0, time.UTC)) {
		t.Fatalf("unexpected last event: %v", summary.LastEventAt)
	}
	if len(summary.ByType) != 2 || summary.ByType[0].Key != "ssh" || summary.ByType[0].Count != 4 {
		t.Fatalf("unexpected by_type: %+v", summary.ByType)
	}

	query := models.EventFilter{
		StartDate: &start,
		EndDate:   &end,
		Result:    models.ResultFail,
		EventType: models.EventTypeSSH,
		Search:    "admin",
		Limit:     10,
	}
	total, err := CountEvents(db, query)
	if err != nil {
		t.Fatalf("count events: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected 2 filtered events, got %d", total)
	}
	events, err := QueryEvents(db, query)
	if err != nil {
		t.Fatalf("query events: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
}
