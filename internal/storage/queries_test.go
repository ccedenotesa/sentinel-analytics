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

func TestQueryHeatmapUsesDisplayLocation(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	gye := time.FixedZone("ECT", -5*3600)
	SetDisplayLocation(gye)
	defer SetDisplayLocation(time.UTC)

	// Monday 2026-10-26 03:00 UTC = Sunday 22:00 in Guayaquil.
	if _, err := db.Exec(`INSERT INTO security_events (timestamp, result, event_type, severity)
		VALUES ('2026-10-26T03:00:00Z', 'success', 'ssh', 'low')`); err != nil {
		t.Fatalf("insert: %v", err)
	}
	cells, err := QueryHeatmap(db, time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC), time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("query heatmap: %v", err)
	}
	if len(cells) != 1 || cells[0].Weekday != 0 || cells[0].Hour != 22 {
		t.Fatalf("cells = %+v, want Sunday 22:00 local", cells)
	}
}

func TestFlushStoresUTCAndFirewallFields(t *testing.T) {
	store, err := New(t.TempDir()+"/t.db", 10, time.Hour)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	defer store.Close()

	gye := time.FixedZone("ECT", -5*3600)
	store.flush([]*models.SecurityEvent{{
		Timestamp: time.Date(2026, 11, 9, 22, 0, 0, 0, gye),
		IPOrigin:  "203.0.113.40", Result: models.ResultBlocked,
		EventType: models.EventTypeFirewall, Severity: models.SeverityLow,
		DstPort: 3306, Protocol: "tcp",
	}})

	var ts, proto string
	var port int
	if err := store.DB().QueryRow(`SELECT timestamp, dst_port, protocol FROM security_events`).Scan(&ts, &port, &proto); err != nil {
		t.Fatalf("select: %v", err)
	}
	if ts != "2026-11-10T03:00:00Z" {
		t.Errorf("timestamp = %q, want UTC 2026-11-10T03:00:00Z", ts)
	}
	if port != 3306 || proto != "tcp" {
		t.Errorf("port/proto = %d/%q", port, proto)
	}

	traffic, err := QueryPortTraffic(store.DB(), time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), 10)
	if err != nil || len(traffic) != 1 || traffic[0].Port != 3306 {
		t.Fatalf("port traffic = %+v, err %v", traffic, err)
	}
}
