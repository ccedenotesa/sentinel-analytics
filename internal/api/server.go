package api

import (
	"database/sql"
	"log"
	"net/http"

	"sentinel-analytics/internal/alerts"
)

const (
	// ServiceName identifies this service in health and diagnostics.
	ServiceName = "sentinel-analytics"
	// Version is the application version exposed by /api/health.
	Version = "2.1.0"
)

// Server is the HTTP/WebSocket server that exposes the REST API
// and serves the alert WebSocket endpoint.
type Server struct {
	addr           string
	db             *sql.DB
	alertEngine    *alerts.Engine
	mux            *http.ServeMux
	token          string
	allowedOrigins map[string]struct{}
}

// NewServer creates a configured HTTP server.
func NewServer(addr string, db *sql.DB, alertEngine *alerts.Engine) *Server {
	return NewServerWithAuth(addr, db, alertEngine, "", nil)
}

// NewServerWithAuth creates a configured HTTP server with token authentication
// and an origin allowlist.
func NewServerWithAuth(addr string, db *sql.DB, alertEngine *alerts.Engine, token string, allowedOrigins []string) *Server {
	origins := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		if o != "" {
			origins[o] = struct{}{}
		}
	}
	s := &Server{
		addr:           addr,
		db:             db,
		alertEngine:    alertEngine,
		mux:            http.NewServeMux(),
		token:          token,
		allowedOrigins: origins,
	}
	s.routes()
	return s
}

// routes registers all API endpoints.
func (s *Server) routes() {
	requireAuth := RequireToken(s.token)

	// Security headers and standard response headers wrapper
	wrapAPI := func(h http.HandlerFunc) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			h(w, r)
		})
	}

	// Health endpoint: unauthenticated, only {"status":"ok"}
	s.mux.Handle("/api/health", wrapAPI(s.handleHealth))

	// Protected endpoints
	s.mux.Handle("/api/events", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleEvents)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/events/export", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleExport)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/stats/summary", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleSummary)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/stats/failed-by-ip", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleFailedByIP)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/stats/port-traffic", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handlePortTraffic)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/stats/heatmap", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleHeatmap)).ServeHTTP(w, r)
	}))
	s.mux.Handle("/api/alerts/ws", wrapAPI(func(w http.ResponseWriter, r *http.Request) {
		requireAuth(http.HandlerFunc(s.handleWebSocket)).ServeHTTP(w, r)
	}))
}

// Start begins listening for HTTP requests. Blocks until the server is closed.
func (s *Server) Start() error {
	log.Printf("[api] listening on %s", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

// originAllowed reports whether a WebSocket Origin header is permitted.
// Origin must be non-empty and present in the allowlist.
func (s *Server) originAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	_, ok := s.allowedOrigins[origin]
	return ok
}
