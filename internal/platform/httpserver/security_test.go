package httpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newTestHandler(cfg SecurityConfig) http.Handler {
	apiMux := http.NewServeMux()
	RegisterAuthRoutes(apiMux, cfg.AccessToken)
	apiMux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	apiMux.HandleFunc("GET /api/today", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"items": []string{}})
	})
	apiMux.HandleFunc("POST /api/units/two-sum/run", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"passed": true})
	})
	return SecurityMiddleware(cfg, apiMux)
}

func TestHostWhitelist(t *testing.T) {
	h := newTestHandler(SecurityConfig{
		BindAddr:     "127.0.0.1:3333",
		AllowedHosts: []string{"localhost:3333", "needcode.internal:3333"},
	})

	for _, host := range []string{"localhost:3333", "needcode.internal:3333"} {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/today", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("Host %q got %d, want 200", host, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "http://evil.com:3333/api/today", nil)
	req.Host = "evil.com:3333"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("spoofed Host got %d, want 403", rec.Code)
	}
}

func TestCSRFContentTypeOriginAndSecFetchSite(t *testing.T) {
	h := newTestHandler(SecurityConfig{
		BindAddr:     "127.0.0.1:3333",
		AllowedHosts: []string{"localhost:3333", "needcode.internal:3333"},
	})

	// 1. no-cors text/plain -> 415
	req := httptest.NewRequest(http.MethodPost, "http://localhost:3333/api/units/two-sum/run", strings.NewReader(`{}`))
	req.Host = "localhost:3333"
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("text/plain POST got %d, want 415", rec.Code)
	}

	// 2. application/json; charset=utf-8 + Tailscale HTTPS Origin -> 200 (scheme-agnostic match)
	req = httptest.NewRequest(http.MethodPost, "http://needcode.internal:3333/api/units/two-sum/run", strings.NewReader(`{}`))
	req.Host = "needcode.internal:3333"
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("Origin", "https://needcode.internal:3333")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("Tailscale HTTPS Origin got %d, want 200", rec.Code)
	}

	// 3. Evil Origin -> 403
	req = httptest.NewRequest(http.MethodPost, "http://localhost:3333/api/units/two-sum/run", strings.NewReader(`{}`))
	req.Host = "localhost:3333"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.com")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("evil Origin got %d, want 403", rec.Code)
	}

	// 4. Sec-Fetch-Site: cross-site -> 403
	req = httptest.NewRequest(http.MethodPost, "http://localhost:3333/api/units/two-sum/run", strings.NewReader(`{}`))
	req.Host = "localhost:3333"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("Sec-Fetch-Site cross-site got %d, want 403", rec.Code)
	}
}

func TestAccessTokenGateAndUnlockCookie(t *testing.T) {
	h := newTestHandler(SecurityConfig{
		BindAddr:     "0.0.0.0:3333",
		AllowedHosts: []string{"localhost:3333"},
		AccessToken:  "topsecret",
	})

	// Unauthenticated GET /api/today -> 401
	req := httptest.NewRequest(http.MethodGet, "http://localhost:3333/api/today", nil)
	req.Host = "localhost:3333"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /api/today got %d, want 401", rec.Code)
	}

	// Exempt GET /api/health and GET /api/auth/status -> 200
	for _, path := range []string{"/api/health", "/api/auth/status"} {
		req := httptest.NewRequest(http.MethodGet, "http://localhost:3333"+path, nil)
		req.Host = "localhost:3333"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s got %d, want 200", path, rec.Code)
		}
		if path == "/api/auth/status" {
			var body struct {
				Locked bool `json:"locked"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if !body.Locked {
				t.Fatalf("expected locked=true before unlock")
			}
		}
	}

	// Wrong token -> 401
	req = httptest.NewRequest(http.MethodPost, "http://localhost:3333/api/auth/unlock", bytes.NewBufferString(`{"token":"wrong"}`))
	req.Host = "localhost:3333"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token unlock got %d, want 401", rec.Code)
	}

	// Correct token -> 200 + HttpOnly; SameSite=Strict cookie
	req = httptest.NewRequest(http.MethodPost, "http://localhost:3333/api/auth/unlock", bytes.NewBufferString(`{"token":"topsecret"}`))
	req.Host = "localhost:3333"
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("correct token unlock got %d, want 200", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie on unlock")
	}
	c := cookies[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie must be HttpOnly + SameSite=Strict, got %+v", c)
	}

	// Follow-up GET /api/today with cookie -> 200
	req = httptest.NewRequest(http.MethodGet, "http://localhost:3333/api/today", nil)
	req.Host = "localhost:3333"
	req.AddCookie(c)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated /api/today got %d, want 200", rec.Code)
	}
}

func TestNewServerUsesConfiguredBindAddr(t *testing.T) {
	cfg := SecurityConfig{
		BindAddr:     "0.0.0.0:3333",
		AllowedHosts: []string{"localhost:3333"},
		AccessToken:  "topsecret",
	}
	spa := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>spa</html>")},
	}
	srv := NewServer(cfg, http.NewServeMux(), spa, nil)
	if srv.Addr != "0.0.0.0:3333" {
		t.Fatalf("srv.Addr = %q, want 0.0.0.0:3333", srv.Addr)
	}
}
