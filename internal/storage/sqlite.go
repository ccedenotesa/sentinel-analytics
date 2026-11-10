package storage

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"sentinel-analytics/internal/models"
)

// Store wraps SQLite with WAL mode, batch inserts, and prepared statements.
// WAL mode allows concurrent readers while writing — a major improvement over
// Python's sqlite3 which serializes all access due to the GIL.
type Store struct {
	db         *sql.DB
	insertStmt *sql.Stmt
	offsetStmt *sql.Stmt
	batch      []*models.SecurityEvent
	batchSize  int
	timeout    time.Duration
	mu         sync.Mutex
	done       chan struct{}
}

// New opens (or creates) the SQLite database with optimized settings.
func New(dbPath string, batchSize int, batchTimeout time.Duration) (*Store, error) {
	// Enable WAL mode and other performance pragmas via connection string
	restrictDBPerms(dbPath)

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
		(timestamp, ip_origin, username, result, event_type, severity, country, city, latitude, longitude, raw_line, source_file, source_inode, source_offset, dst_port, protocol)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		db.Close()
		return nil, err
	}

	// Read position per file, upserted in the same transaction as the events
	offsetStmt, err := db.Prepare(`
		INSERT INTO ingest_offsets (source_file, inode, byte_offset, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(source_file) DO UPDATE SET
			inode = excluded.inode,
			byte_offset = excluded.byte_offset,
			updated_at = excluded.updated_at
	`)
	if err != nil {
		stmt.Close()
		db.Close()
		return nil, err
	}

	s := &Store{
		db:         db,
		insertStmt: stmt,
		offsetStmt: offsetStmt,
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

		CREATE TABLE IF NOT EXISTS ingest_offsets (
			source_file TEXT PRIMARY KEY,
			inode INTEGER NOT NULL DEFAULT 0,
			byte_offset INTEGER NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL
		);
	`)
	if err != nil {
		return err
	}

	// v2.2: ingestion position per event. Legacy rows keep NULL, which
	// SQLite treats as distinct in UNIQUE indexes, so they never conflict.
	for _, col := range []string{"source_inode", "source_offset"} {
		exists, err := columnExists(db, "security_events", col)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.Exec(fmt.Sprintf("ALTER TABLE security_events ADD COLUMN %s INTEGER", col)); err != nil {
				return err
			}
		}
	}

	// v2.3: firewall events (UFW) carry destination port and protocol.
	for col, def := range map[string]string{
		"dst_port": "INTEGER NOT NULL DEFAULT 0",
		"protocol": "TEXT NOT NULL DEFAULT ''",
	} {
		exists, err := columnExists(db, "security_events", col)
		if err != nil {
			return err
		}
		if !exists {
			if _, err := db.Exec(fmt.Sprintf("ALTER TABLE security_events ADD COLUMN %s %s", col, def)); err != nil {
				return err
			}
		}
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_event_type ON security_events(event_type)`); err != nil {
		return err
	}

	// Safety net: the same line of the same file can only be stored once,
	// even if an offset is lost. INSERT OR IGNORE skips the repeat.
	_, err = db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_source_position
		ON security_events(source_file, source_inode, source_offset)
	`)
	return err
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid       int
			name      string
			ctype     string
			notnull   int
			dfltValue sql.NullString
			pk        int
		)
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// LoadOffsets returns the persisted read position of every ingested file.
func (s *Store) LoadOffsets() (map[string]models.FileOffset, error) {
	rows, err := s.db.Query(`SELECT source_file, inode, byte_offset FROM ingest_offsets`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	offsets := make(map[string]models.FileOffset)
	for rows.Next() {
		var (
			path  string
			inode int64
			off   int64
		)
		if err := rows.Scan(&path, &inode, &off); err != nil {
			return nil, err
		}
		offsets[path] = models.FileOffset{Inode: uint64(inode), Offset: off}
	}
	return offsets, rows.Err()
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
	// Last position per file in this batch (events arrive in file order)
	positions := make(map[string]models.FileOffset)
	var inserted, skipped int
	for _, ev := range batch {
		var inode, offset any
		if ev.SourceFile != "" && ev.SourceOffset > 0 {
			inode, offset = int64(ev.SourceInode), ev.SourceOffset
			positions[ev.SourceFile] = models.FileOffset{Inode: ev.SourceInode, Offset: ev.SourceOffset}
		}
		res, err := stmt.Exec(
			// Stored in UTC so string comparisons on timestamp stay ordered.
			ev.Timestamp.UTC().Format(time.RFC3339),
			ev.IPOrigin, ev.Username, ev.Result, ev.EventType,
			ev.Severity, ev.Country, ev.City, ev.Latitude, ev.Longitude,
			ev.RawLine, ev.SourceFile, inode, offset, ev.DstPort, ev.Protocol,
		)
		if err != nil {
			log.Printf("[storage] insert error: %v", err)
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			skipped++
		} else {
			inserted++
		}
	}

	// Persist read positions atomically with the events: after a crash the
	// watcher resumes exactly after the last committed line.
	offStmt := tx.Stmt(s.offsetStmt)
	now := time.Now().UTC().Format(time.RFC3339)
	for path, pos := range positions {
		if _, err := offStmt.Exec(path, int64(pos.Inode), pos.Offset, now); err != nil {
			// Keep the events: on restart the unique index skips any line
			// re-read because this offset was not saved.
			log.Printf("[storage] offset update error for %s: %v", path, err)
		}
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[storage] commit error: %v", err)
		tx.Rollback()
		return
	}
	if skipped > 0 {
		log.Printf("[storage] flushed %d events (%d duplicates skipped)", inserted, skipped)
	} else {
		log.Printf("[storage] flushed %d events", inserted)
	}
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
	s.offsetStmt.Close()
	return s.db.Close()
}

// restrictDBPerms tightens an existing database (and its WAL/SHM companions)
// to 0600: it stores IPs and usernames (personal data under LOPDP). New files
// get the same mode from the process umask; SQLite copies the main file's
// mode to -wal/-shm. Best effort: a file owned by another user is only logged.
func restrictDBPerms(dbPath string) {
	if dbPath == "" || dbPath == ":memory:" || strings.HasPrefix(dbPath, "file:") {
		return
	}
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm() == 0o600 {
			continue
		}
		if err := os.Chmod(p, 0o600); err != nil {
			log.Printf("[storage] warning: cannot restrict permissions of %s (%v); run scripts/fix-perms.sh", p, err)
		}
	}
}
