package storage

import (
	"database/sql"
	"fmt"
	"time"

	"sentinel-analytics/internal/models"
)

// ts formats a time bound like stored timestamps (RFC3339, UTC).
func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// displayLocation is the timezone for hour/weekday aggregates (heatmap).
var displayLocation = time.UTC

// SetDisplayLocation sets the timezone used to bucket the heatmap. Call once
// at startup with the same location as the parser.
func SetDisplayLocation(loc *time.Location) {
	if loc != nil {
		displayLocation = loc
	}
}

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
	`, ts(start), ts(end), limit)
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
	// Timestamps are stored in UTC; shift them to local time before taking
	// hour/weekday. Uses the zone's current offset (exact for zones without
	// DST such as America/Guayaquil).
	_, offset := time.Now().In(displayLocation).Zone()
	shift := fmt.Sprintf("%+d seconds", offset)
	rows, err := db.Query(`
		SELECT
			CAST(strftime('%H', timestamp, ?) AS INTEGER) as hour,
			CAST(strftime('%w', timestamp, ?) AS INTEGER) as weekday,
			COUNT(*) as cnt
		FROM security_events
		WHERE timestamp >= ? AND timestamp < ?
		GROUP BY hour, weekday
		ORDER BY weekday, hour
	`, shift, shift, ts(start), ts(end))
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
		args = append(args, ts(*f.StartDate))
	}
	if f.EndDate != nil {
		clause += " AND timestamp < ?"
		args = append(args, ts(*f.EndDate))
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
	           country, city, latitude, longitude, raw_line, source_file, dst_port, protocol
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
			&ev.RawLine, &ev.SourceFile, &ev.DstPort, &ev.Protocol,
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
	`, ts(start), ts(end)).Scan(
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
	`, ts(start), ts(end))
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
	`, ts(since)).Scan(&count)
	return count, err
}

// QueryPortTraffic returns firewall-blocked traffic grouped by destination
// port and protocol, busiest first.
func QueryPortTraffic(db *sql.DB, start, end time.Time, limit int) ([]models.StatsPortTraffic, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.Query(`
		SELECT dst_port, protocol, MAX(severity), COUNT(*) AS cnt, COUNT(DISTINCT ip_origin)
		FROM security_events
		WHERE event_type = 'firewall'
		  AND timestamp >= ? AND timestamp < ?
		GROUP BY dst_port, protocol
		ORDER BY cnt DESC, dst_port
		LIMIT ?
	`, ts(start), ts(end), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := []models.StatsPortTraffic{}
	for rows.Next() {
		var p models.StatsPortTraffic
		if err := rows.Scan(&p.Port, &p.Protocol, &p.Severity, &p.Count, &p.SourceIPs); err != nil {
			return nil, err
		}
		results = append(results, p)
	}
	return results, rows.Err()
}
