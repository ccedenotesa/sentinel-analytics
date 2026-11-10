package api

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"sentinel-analytics/internal/alerts"
	"sentinel-analytics/internal/models"
	"sentinel-analytics/internal/storage"
)

const maxExportRows = 10000

var upgrader = websocket.Upgrader{
	// CheckOrigin is set per-connection in handleWebSocket using the
	// server's configured allowlist.
}

// handleHealth is the liveness check endpoint.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": ServiceName,
		"version": Version,
	})
}

// handleEvents returns paginated security events with optional filters.
// GET /api/events?start=2026-01-01T00:00:00Z&end=2026-12-31T23:59:59Z&limit=50&offset=0
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	filter, err := parseEventFilter(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	total, err := storage.CountEvents(s.db, filter)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	events, err := storage.QueryEvents(s.db, filter)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Total-Count", strconv.FormatInt(total, 10))
	json.NewEncoder(w).Encode(events)
}

// handleSummary returns exact dashboard aggregates for a range.
// GET /api/stats/summary?start=...&end=...
func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	start, end := defaultDateRange(r)
	summary, err := storage.QuerySummary(s.db, start, end)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// handleFailedByIP returns the top IPs by failed login attempts.
// GET /api/stats/failed-by-ip?start=2026-01-01&end=2026-12-31&limit=10
func (s *Server) handleFailedByIP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	start, end := defaultDateRange(r)
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, _ = strconv.Atoi(v)
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	stats, err := storage.QueryFailedByIP(s.db, start, end, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(stats)
}

// handlePortTraffic returns firewall-blocked traffic by destination port.
// GET /api/stats/port-traffic?start=...&end=...&limit=20
func (s *Server) handlePortTraffic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	start, end := defaultDateRange(r)
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, _ = strconv.Atoi(v)
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	stats, err := storage.QueryPortTraffic(s.db, start, end, limit)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(stats)
}

// handleHeatmap returns hour x weekday event counts for the heatmap view.
// GET /api/stats/heatmap?start=2026-01-01&end=2026-12-31
func (s *Server) handleHeatmap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	start, end := defaultDateRange(r)
	stats, err := storage.QueryHeatmap(s.db, start, end)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(stats)
}

// handleExport streams filtered events as CSV or JSON.
// GET /api/events/export?format=csv|json&...same filters as /api/events
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	filter, err := parseEventFilter(r)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "csv"
	}
	if format != "csv" && format != "json" {
		http.Error(w, `{"error":"format must be csv or json"}`, http.StatusBadRequest)
		return
	}

	filter.Limit = maxExportRows
	filter.Offset = 0
	events, err := storage.QueryEvents(s.db, filter)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("sentinel-eventos-%s.%s", time.Now().Format("20060102-150405"), format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	if format == "json" {
		payload, err := json.MarshalIndent(events, "", "  ")
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(payload)
		return
	}

	payload, err := eventsCSV(events)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Write(payload)
}

// parseEventFilter parses and validates the shared event query parameters.
func parseEventFilter(r *http.Request) (models.EventFilter, error) {
	q := r.URL.Query()
	filter := models.EventFilter{
		IP:        strings.TrimSpace(q.Get("ip")),
		Username:  strings.TrimSpace(q.Get("username")),
		Search:    strings.TrimSpace(q.Get("q")),
		EventType: models.EventType(strings.TrimSpace(q.Get("event_type"))),
	}

	if len(filter.Search) > 120 {
		filter.Search = filter.Search[:120]
	}

	if v := q.Get("result"); v != "" {
		filter.Result = models.EventResult(v)
		switch filter.Result {
		case models.ResultSuccess, models.ResultFail, models.ResultBlocked, models.ResultUnknown:
		default:
			return filter, fmt.Errorf("invalid result")
		}
	}
	if v := q.Get("severity"); v != "" {
		filter.Severity = models.Severity(v)
		switch filter.Severity {
		case models.SeverityLow, models.SeverityMedium, models.SeverityHigh, models.SeverityCritical:
		default:
			return filter, fmt.Errorf("invalid severity")
		}
	}
	switch filter.EventType {
	case "", models.EventTypeSSH, models.EventTypeSudo, models.EventTypeSu, models.EventTypeFirewall:
	default:
		return filter, fmt.Errorf("invalid event_type")
	}

	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return filter, fmt.Errorf("invalid limit")
		}
		filter.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return filter, fmt.Errorf("invalid offset")
		}
		filter.Offset = n
	}
	clampPagination(&filter.Limit, &filter.Offset)

	if v := q.Get("start"); v != "" {
		t, err := parseQueryTime(v, false)
		if err != nil {
			return filter, fmt.Errorf("invalid start")
		}
		filter.StartDate = &t
	}
	if v := q.Get("end"); v != "" {
		t, err := parseQueryTime(v, true)
		if err != nil {
			return filter, fmt.Errorf("invalid end")
		}
		filter.EndDate = &t
	}

	return filter, nil
}

// parseQueryTime accepts RFC3339 (sub-day ranges) and YYYY-MM-DD for legacy links.
func parseQueryTime(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		t = t.AddDate(0, 0, 1)
	}
	return t, nil
}

// handleWebSocket upgrades to WebSocket and streams alerts in real time.
// It is protected by RequireToken middleware. The Origin is validated
// against the server's allowlist.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Restrict WebSocket origins via the server's allowlist.
	upgrader.CheckOrigin = s.originAllowed

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[api] websocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Create subscriber
	subID := fmt.Sprintf("ws-%d", time.Now().UnixNano())
	sub := &alerts.Subscriber{
		ID:   subID,
		Chan: make(chan *models.Alert, 32),
	}
	s.alertEngine.Subscribe(sub)
	defer s.alertEngine.Unsubscribe(subID)

	// Send alerts as they arrive
	for alert := range sub.Chan {
		data, err := json.Marshal(alert)
		if err != nil {
			continue
		}
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("[api] websocket write error: %v", err)
			return
		}
	}
}

// defaultDateRange extracts start/end from query params or defaults to last 30 days.
func defaultDateRange(r *http.Request) (time.Time, time.Time) {
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now

	if v := r.URL.Query().Get("start"); v != "" {
		if t, err := parseQueryTime(v, false); err == nil {
			start = t
		}
	}
	if v := r.URL.Query().Get("end"); v != "" {
		if t, err := parseQueryTime(v, true); err == nil {
			end = t
		}
	}
	if start.After(end) {
		start, end = end, start
	}
	// Cap the range to 365 days to avoid full-table scans on unbounded queries.
	if end.Sub(start) > 365*24*time.Hour {
		start = end.AddDate(0, 0, -365)
	}
	return start, end
}

// clampPagination normalizes a limit/offset pair to safe bounds.
func clampPagination(limit, offset *int) {
	if *limit <= 0 {
		*limit = 50
	}
	if *limit > 500 {
		*limit = 500
	}
	if *offset < 0 {
		*offset = 0
	}
}

// eventsCSV renders events as an Excel-friendly UTF-8 CSV.
func eventsCSV(events []models.SecurityEvent) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM for Excel.

	writer := csv.NewWriter(&buf)
	if err := writer.Write([]string{
		"timestamp", "ip_origin", "username", "result", "event_type", "severity",
		"country", "city", "dst_port", "protocol", "source_file", "raw_line",
	}); err != nil {
		return nil, err
	}

	for _, event := range events {
		row := []string{
			event.Timestamp.Format(time.RFC3339),
			csvSafe(event.IPOrigin),
			csvSafe(event.Username),
			string(event.Result),
			string(event.EventType),
			string(event.Severity),
			csvSafe(event.Country),
			csvSafe(event.City),
			strconv.Itoa(event.DstPort),
			event.Protocol,
			csvSafe(event.SourceFile),
			csvSafe(event.RawLine),
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// csvSafe prevents spreadsheet formula injection without changing normal values.
func csvSafe(value string) string {
	if value == "" {
		return value
	}
	if strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}
