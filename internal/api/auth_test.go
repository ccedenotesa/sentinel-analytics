package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"sentinel-analytics/internal/alerts"
	"sentinel-analytics/internal/config"
)

func TestRequireToken(t *testing.T) {
	expectedToken := "test-secret-token-32-chars-long-abc"
	handler := RequireToken(expectedToken)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"success"}`))
	}))

	tests := []struct {
		name         string
		authHeader   string
		expectedCode int
	}{
		{
			name:         "sin header",
			authHeader:   "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "Basic auth en lugar de Bearer",
			authHeader:   "Basic dXNlcjpwYXNz",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "Bearer incorrecto",
			authHeader:   "Bearer wrong-token-32-chars-long-here-abc",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "Bearer correcto",
			authHeader:   "Bearer " + expectedToken,
			expectedCode: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/events", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.expectedCode {
				t.Fatalf("expected status %d, got %d", tt.expectedCode, rec.Code)
			}
		})
	}
}

func TestHealthEndpoint(t *testing.T) {
	srv := NewServerWithAuth(":0", nil, nil, "some-secret-token-32-chars-long", []string{"https://localhost:8443"})

	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()

	srv.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json body: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", body["status"])
	}
	if body["service"] != ServiceName {
		t.Errorf("expected service %q, got %v", ServiceName, body["service"])
	}
	if body["version"] != Version {
		t.Errorf("expected version %q, got %v", Version, body["version"])
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"token vacio", "", true},
		{"token < 32 chars", "short-token", true},
		{"token exactamente 31 chars", strings.Repeat("a", 31), true},
		{"token exactamente 32 chars", strings.Repeat("a", 32), false},
		{"token > 32 chars", strings.Repeat("a", 64), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{APIToken: tt.token}
			err := cfg.ValidateToken()
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckOrigin(t *testing.T) {
	allowed := "https://localhost:8443"
	srv := NewServerWithAuth(":0", nil, nil, "valid-token-32-chars-long-here-!", []string{allowed})

	tests := []struct {
		name    string
		origin  string
		allowed bool
	}{
		{"origen permitido", allowed, true},
		{"otro origen", "http://evil.com", false},
		{"vacio", "", false},
		{"null", "null", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/alerts/ws", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			ok := srv.originAllowed(req)
			if ok != tt.allowed {
				t.Errorf("originAllowed(%q) = %v, want %v", tt.origin, ok, tt.allowed)
			}
		})
	}
}

func TestNoCorsWildcard(t *testing.T) {
	srv := NewServerWithAuth(":0", nil, nil, "valid-token-32-chars-long-here-!", []string{"https://localhost:8443"})

	req := httptest.NewRequest("GET", "/api/health", nil)
	rec := httptest.NewRecorder()

	srv.mux.ServeHTTP(rec, req)

	if rec.Header().Get("Access-Control-Allow-Origin") == "*" {
		t.Errorf("Access-Control-Allow-Origin: * must NOT be present")
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("expected X-Content-Type-Options: nosniff")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("expected Cache-Control: no-store")
	}
}

func TestWebSocketAuthAndOrigin(t *testing.T) {
	token := "valid-token-32-chars-long-here-!"
	engine := alerts.NewEngine(nil)
	srv := NewServerWithAuth(":0", nil, engine, token, []string{"https://localhost:8443"})

	ts := httptest.NewServer(srv.mux)
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/api/alerts/ws"

	// 1. Sin token -> debe fallar handshake 401
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	_, resp, err := dialer.Dial(wsURL, nil)
	if err == nil {
		t.Fatalf("expected WS dial without token to fail")
	}
	if resp != nil && resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", resp.StatusCode)
	}

	// 2. Con token pero Origin no permitido -> debe fallar
	headerInvalidOrigin := http.Header{}
	headerInvalidOrigin.Set("Authorization", "Bearer "+token)
	headerInvalidOrigin.Set("Origin", "http://unauthorized.com")
	_, resp, err = dialer.Dial(wsURL, headerInvalidOrigin)
	if err == nil {
		t.Fatalf("expected WS dial with invalid origin to fail")
	}
	if resp != nil && resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected status 403 on origin rejected, got %d", resp.StatusCode)
	}

	// 3. Con token y Origin permitido -> conecta exitosamente
	headerValid := http.Header{}
	headerValid.Set("Authorization", "Bearer "+token)
	headerValid.Set("Origin", "https://localhost:8443")
	conn, resp, err := dialer.Dial(wsURL, headerValid)
	if err != nil {
		t.Fatalf("expected WS dial to succeed, got err: %v", err)
	}
	if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
		t.Errorf("expected 101, got %d", resp.StatusCode)
	}
	if conn != nil {
		conn.Close()
	}
}
