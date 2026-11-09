package storage

import (
	"database/sql"
	"log"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"sentinel-analytics/internal/models"
)

// Store wraps SQLite with WAL mode, batch inserts, and prepared statements.
// WAL mode allows concurrent readers while writing — a major improvement over
// Python's sqlite3 which serializes all access due to the GIL.
type Store struct {
	db        *sql.DB
	insertStmt *sql.Stmt
	batch     []*models.SecurityEvent
	batchSize int
	timeout   time.Duration
	mu        sync.Mutex
	done      chan struct{}
}

// New opens (or creates) the SQLite database with optimized settings.
func New(dbPath string, batchSize int, batchTimeout time.Duration) (*Store, error) {
	// Enable WAL mode and other performance pragmas via connection string
	dsn := dbPath + "?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=5000&_cache_size=-20000"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}

	// Run migrations
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	// Prepare the insert statement once — reused for all batch inserts
	stmt, err := db.Prepare(`
		INSERT OR IGNORE INTO security_events
		(timestamp, ip_origin, username, result, event_type, severity, country, city, latitude, longitude, raw_line, source_file)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		db.Close()
		return nil, err
	}

	s := &Store{
		db:         db,
		insertStmt: stmt,
		batch:      make([]*models.SecurityEvent, 0, batchSize),
		batchSize:  batchSize,
		timeout:    batchTimeout,
		done:       make(chan struct{}),
	}

	// Start background flusher for incomplete batches
	go s.flushLoop()

	return s, nil
}

// migrate creates the schema if it doesn't exist.
func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS security_events (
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
		CREATE INDEX IF NOT EXISTS idx_timestamp ON security_events(timestamp);
		CREATE INDEX IF NOT EXISTS idx_ip_origin ON security_events(ip_origin);
		CREATE INDEX IF NOT EXISTS idx_result ON security_events(result);
		CREATE INDEX IF NOT EXISTS idx_severity ON security_events(severity);
	`)
	return err
}

// Insert adds an event to the batch. When the batch is full, it flushes to disk.
func (s *Store) Insert(event *models.SecurityEvent) {
	s.mu.Lock()
	s.batch = append(s.batch, event)
	if len(s.batch) >= s.batchSize {
		batch := s.batch
		s.batch = make([]*models.SecurityEvent, 0, s.batchSize)
		s.mu.Unlock()
		s.flush(batch)
		return
	}
	s.mu.Unlock()
}

// flush writes a batch of events to SQLite in a single transaction.
func (s *Store) flush(batch []*models.SecurityEvent) {
	if len(batch) == 0 {
		return
	}

	tx, err := s.db.Begin()
	if err != nil {
		log.Printf("[storage] tx begin error: %v", err)
		return
	}

	stmt := tx.Stmt(s.insertStmt)
	for _, ev := range batch {
		_, err := stmt.Exec(
			ev.Timestamp.Format(time.RFC3339),
			ev.IPOrigin, ev.Username, ev.Result, ev.EventType,
			ev.Severity, ev.Country, ev.City, ev.Latitude, ev.Longitude,
			ev.RawLine, ev.SourceFile,
		)
		if err != nil {
			log.Printf("[storage] insert error: %v", err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[storage] commit error: %v", err)
		tx.Rollback()
		return
	}
	log.Printf("[storage] flushed %d events", len(batch))
}

// flushLoop periodically flushes incomplete batches (handles low-traffic periods).
func (s *Store) flushLoop() {
	ticker := time.NewTicker(s.timeout)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			if len(s.batch) > 0 {
				batch := s.batch
				s.batch = make([]*models.SecurityEvent, 0, s.batchSize)
				s.mu.Unlock()
				s.flush(batch)
			} else {
				s.mu.Unlock()
			}
		case <-s.done:
			return
		}
	}
}

// DB exposes the underlying database for direct queries from the API layer.
func (s *Store) DB() *sql.DB {
	return s.db
}

// Close flushes remaining events and closes the database.
func (s *Store) Close() error {
	close(s.done)

	// Flush remaining batch
	s.mu.Lock()
	remaining := s.batch
	s.batch = nil
	s.mu.Unlock()
	s.flush(remaining)

	s.insertStmt.Close()
	return s.db.Close()
}
