package storage

import (
	"database/sql"
	"time"

	"sentinel-analytics/internal/models"
)

// QueryFailedByIP returns the top N IPs with the most failed attempts.
// Optimized with index on ip_origin and result.
func QueryFailedByIP(db *sql.DB, start, end time.Time, limit int) ([]models.StatsFailedByIP, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := db.Query(`
		SELECT ip_origin, country, COUNT(*) as cnt
		FROM security_events
		WHERE result = 'fail'
		  AND timestamp >= ? AND timestamp < ?
		GROUP BY ip_origin
		ORDER BY cnt DESC
		LIMIT ?
	`, start.Format(time.RFC3339), end.Format(time.RFC3339), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []models.StatsFailedByIP{}
	for rows.Next() {
		var s models.StatsFailedByIP
		if err := rows.Scan(&s.IPOrigin, &s.Country, &s.Count); err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	return results, rows.Err()
}

// QueryHeatmap returns event counts grouped by hour and weekday for the heatmap view.
func QueryHeatmap(db *sql.DB, start, end time.Time) ([]models.StatsHeatmapCell, error) {
	rows, err := db.Query(`
		SELECT
			CAST(strftime('%H', timestamp) AS INTEGER) as hour,
			CAST(strftime('%w', timestamp) AS INTEGER) as weekday,
			COUNT(*) as cnt
		FROM security_events
		WHERE timestamp >= ? AND timestamp < ?
		GROUP BY hour, weekday
		ORDER BY weekday, hour
	`, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []models.StatsHeatmapCell{}
	for rows.Next() {
		var c models.StatsHeatmapCell
		if err := rows.Scan(&c.Hour, &c.Weekday, &c.Count); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, rows.Err()
}

// eventWhere builds a parameterized WHERE clause shared by event queries.
func eventWhere(f models.EventFilter) (string, []interface{}) {
	clause := " WHERE 1=1"
	var args []interface{}

	if f.StartDate != nil {
		clause += " AND timestamp >= ?"
		args = append(args, f.StartDate.Format(time.RFC3339))
	}
	if f.EndDate != nil {
		clause += " AND timestamp < ?"
		args = append(args, f.EndDate.Format(time.RFC3339))
	}
	if f.IP != "" {
		clause += " AND ip_origin = ?"
		args = append(args, f.IP)
	}
	if f.Username != "" {
		clause += " AND username = ?"
		args = append(args, f.Username)
	}
	if f.Result != "" {
		clause += " AND result = ?"
		args = append(args, string(f.Result))
	}
	if f.Severity != "" {
		clause += " AND severity = ?"
		args = append(args, string(f.Severity))
	}
	if f.EventType != "" {
		clause += " AND event_type = ?"
		args = append(args, string(f.EventType))
	}
	if f.Search != "" {
		clause += " AND (ip_origin LIKE ? OR username LIKE ? OR country LIKE ? OR city LIKE ?)"
		search := "%" + f.Search + "%"
		args = append(args, search, search, search, search)
	}

	return clause, args
}

// CountEvents returns the exact number of events matching the filters.
func CountEvents(db *sql.DB, f models.EventFilter) (int64, error) {
	where, args := eventWhere(f)
	var total int64
	err := db.QueryRow("SELECT COUNT(*) FROM security_events"+where, args...).Scan(&total)
	return total, err
}

// QueryEvents returns events with optional filters, paginated.
func QueryEvents(db *sql.DB, f models.EventFilter) ([]models.SecurityEvent, error) {
	if f.Limit <= 0 {
		f.Limit = 50
	}

	where, args := eventWhere(f)
	query := `SELECT id, timestamp, ip_origin, username, result, event_type, severity,
	           country, city, latitude, longitude, raw_line, source_file
	           FROM security_events` + where + ` ORDER BY timestamp DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := []models.SecurityEvent{}
	for rows.Next() {
		var ev models.SecurityEvent
		var ts string
		err := rows.Scan(
			&ev.ID, &ts, &ev.IPOrigin, &ev.Username,
			&ev.Result, &ev.EventType, &ev.Severity,
			&ev.Country, &ev.City, &ev.Latitude, &ev.Longitude,
			&ev.RawLine, &ev.SourceFile,
		)
		if err != nil {
			return nil, err
		}
		ev.Timestamp, _ = time.Parse(time.RFC3339, ts)
		events = append(events, ev)
	}
	return events, rows.Err()
}

// QuerySummary returns exact dashboard aggregates for the given time window.
func QuerySummary(db *sql.DB, start, end time.Time) (models.StatsSummary, error) {
	summary := models.StatsSummary{
		Range:      models.SummaryRange{Start: start, End: end},
		ByType:     []models.StatsCount{},
		BySeverity: []models.StatsCount{},
	}

	var lastEvent sql.NullString
	err := db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN result = 'fail' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN severity = 'critical' THEN 1 ELSE 0 END), 0),
		       COUNT(DISTINCT CASE WHEN result = 'fail' THEN NULLIF(ip_origin, '') END),
		       MAX(timestamp)
		FROM security_events
		WHERE timestamp >= ? AND timestamp < ?
	`, start.Format(time.RFC3339), end.Format(time.RFC3339)).Scan(
		&summary.EventsTotal,
		&summary.FailedTotal,
		&summary.CriticalEvents,
		&summary.UniqueFailedIPs,
		&lastEvent,
	)
	if err != nil {
		return summary, err
	}

	if summary.EventsTotal > 0 {
		summary.FailedRate = float64(summary.FailedTotal) / float64(summary.EventsTotal)
	}
	if lastEvent.Valid && lastEvent.String != "" {
		if parsed, err := time.Parse(time.RFC3339, lastEvent.String); err == nil {
			summary.LastEventAt = &parsed
		}
	}

	if summary.ByType, err = queryStatsCounts(db, "event_type", start, end); err != nil {
		return summary, err
	}
	if summary.BySeverity, err = queryStatsCounts(db, "severity", start, end); err != nil {
		return summary, err
	}
	return summary, nil
}

func queryStatsCounts(db *sql.DB, column string, start, end time.Time) ([]models.StatsCount, error) {
	rows, err := db.Query(`
		SELECT `+column+`, COUNT(*)
		FROM security_events
		WHERE timestamp >= ? AND timestamp < ?
		GROUP BY `+column+`
		ORDER BY COUNT(*) DESC
	`, start.Format(time.RFC3339), end.Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []models.StatsCount{}
	for rows.Next() {
		var item models.StatsCount
		if err := rows.Scan(&item.Key, &item.Count); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, rows.Err()
}

// QueryRecentFailedCount returns the count of failed attempts in the last N minutes.
// Used by the alert engine for brute-force detection.
func QueryRecentFailedCount(db *sql.DB, minutes int) (int, error) {
	since := time.Now().Add(-time.Duration(minutes) * time.Minute)
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM security_events
		WHERE result = 'fail' AND timestamp >= ?
	`, since.Format(time.RFC3339)).Scan(&count)
	return count, err
}
