package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"sentinel-analytics/internal/models"
)

func newTestStore(t *testing.T, path string) *Store {
	t.Helper()
	// Long timeout: tests flush explicitly
	s, err := New(path, 100, time.Hour)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return s
}

func testEvent(file string, inode uint64, offset int64) *models.SecurityEvent {
	return &models.SecurityEvent{
		Timestamp:    time.Date(2026, 11, 9, 3, 15, 0, 0, time.UTC),
		IPOrigin:     "203.0.113.10",
		Username:     "admin",
		Result:       models.ResultFail,
		EventType:    models.EventTypeSSH,
		Severity:     models.SeverityHigh,
		RawLine:      "Failed password for admin from 203.0.113.10 port 22 ssh2",
		SourceFile:   file,
		SourceInode:  inode,
		SourceOffset: offset,
	}
}

func countEvents(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM security_events").Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// Identical text at different positions is a real repeated event (e.g. fast
// brute force); the same position re-ingested is a duplicate.
func TestFlushSkipsSamePositionButKeepsRepeatedLines(t *testing.T) {
	s := newTestStore(t, filepath.Join(t.TempDir(), "s.db"))
	defer s.Close()

	s.flush([]*models.SecurityEvent{
		testEvent("/app/logs/auth.log", 42, 60),
		testEvent("/app/logs/auth.log", 42, 120), // same text, next line
	})
	s.flush([]*models.SecurityEvent{
		testEvent("/app/logs/auth.log", 42, 60), // re-ingested
		testEvent("/app/logs/auth.log", 42, 120),
	})

	if got := countEvents(t, s.DB()); got != 2 {
		t.Fatalf("events = %d, want 2", got)
	}
}

func TestOffsetsPersistAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")

	s := newTestStore(t, path)
	s.flush([]*models.SecurityEvent{
		testEvent("/app/logs/auth.log", 42, 60),
		testEvent("/app/logs/auth.log", 42, 120),
		testEvent("/app/logs/other.log", 7, 30),
	})
	if err := s.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	s2 := newTestStore(t, path)
	defer s2.Close()
	offsets, err := s2.LoadOffsets()
	if err != nil {
		t.Fatalf("load offsets: %v", err)
	}

	want := map[string]models.FileOffset{
		"/app/logs/auth.log":  {Inode: 42, Offset: 120},
		"/app/logs/other.log": {Inode: 7, Offset: 30},
	}
	if len(offsets) != len(want) {
		t.Fatalf("offsets = %+v, want %+v", offsets, want)
	}
	for file, w := range want {
		if offsets[file] != w {
			t.Errorf("offset[%s] = %+v, want %+v", file, offsets[file], w)
		}
	}
}

// Databases created before v2.2 lack the position columns; migrate must add
// them and keep legacy rows readable.
func TestMigrateUpgradesLegacySchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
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
			source_file TEXT NOT NULL DEFAULT ''
		);
		INSERT INTO security_events (timestamp, raw_line, source_file) VALUES
			('2026-10-25T03:15:00Z', 'x', '/app/logs/auth.log'),
			('2026-10-25T03:15:00Z', 'x', '/app/logs/auth.log');
	`); err != nil {
		t.Fatalf("legacy schema: %v", err)
	}
	db.Close()

	s := newTestStore(t, path)
	defer s.Close()
	if got := countEvents(t, s.DB()); got != 2 {
		t.Fatalf("legacy rows = %d, want 2", got)
	}
	s.flush([]*models.SecurityEvent{testEvent("/app/logs/auth.log", 42, 60)})
	if got := countEvents(t, s.DB()); got != 3 {
		t.Fatalf("rows after insert = %d, want 3", got)
	}
}
