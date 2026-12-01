package httpserver

import (
	"crypto/subtle"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

const sessionCookieName = "needcode_session"

// SecurityConfig cấu hình toàn bộ tầng phòng thủ HTTP/WebSocket cho NeedCode.
type SecurityConfig struct {
	BindAddr     string
	AllowedHosts []string
	AccessToken  string
	DevOrigin    string
}

func hostAllowed(host string, cfg SecurityConfig) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	for _, ah := range cfg.AllowedHosts {
		if strings.EqualFold(strings.TrimSpace(ah), h) {
			return true
		}
	}
	return false
}

func originAllowed(origin string, cfg SecurityConfig) bool {
	o := strings.TrimSpace(origin)
	if o == "" {
		return true
	}
	if cfg.DevOrigin != "" && strings.EqualFold(strings.TrimSpace(cfg.DevOrigin), o) {
		return true
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" {
		return false
	}
	// So khớp không phụ thuộc scheme (http/https) để tương thích Tailscale HTTPS reverse proxy.
	return hostAllowed(u.Host, cfg)
}

func constantTimeEquals(a, b string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func isRequestAuthorized(r *http.Request, accessToken string) bool {
	if accessToken == "" {
		return true
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && constantTimeEquals(c.Value, accessToken) {
		return true
	}
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(auth, "Bearer ") {
		if constantTimeEquals(strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")), accessToken) {
			return true
		}
	}
	if hdr := strings.TrimSpace(r.Header.Get("X-NeedCode-Token")); hdr != "" {
		if constantTimeEquals(hdr, accessToken) {
			return true
		}
	}
	return false
}

func isMutatingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func isAuthExemptPath(path string) bool {
	if !strings.HasPrefix(path, "/api/") {
		return true
	}
	return path == "/api/health" || path == "/api/auth/status" || path == "/api/auth/unlock"
}

// SecurityMiddleware chặn DNS rebinding, CSRF no-cors, cross-site request và ép ACCESS_TOKEN.
func SecurityMiddleware(cfg SecurityConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")

		// 1. Kiểm tra Host chống DNS rebinding.
		if !hostAllowed(r.Host, cfg) {
			WriteError(w, http.StatusForbidden, "Host không nằm trong danh sách được phép.")
			return
		}

		// 1b. Chặn path traversal trên các đường dẫn /api/ trước khi ServeMux chuẩn hóa redirect.
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.RawPath, "/api/") {
			rawCheck := strings.ToLower(r.URL.EscapedPath())
			if strings.Contains(rawCheck, "..") || strings.Contains(rawCheck, "%2f") || strings.Contains(rawCheck, "%5c") {
				WriteError(w, http.StatusBadRequest, "Đường dẫn chứa ký tự traversal không hợp lệ.")
				return
			}
		}

		// 2. Chống CSRF / no-cors cho mọi yêu cầu ghi đổi trạng thái.
		if isMutatingMethod(r.Method) {
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				WriteError(w, http.StatusUnsupportedMediaType, "Bắt buộc Content-Type: application/json cho thao tác ghi.")
				return
			}
			if sfs := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))); sfs != "" {
				if sfs != "same-origin" && sfs != "same-site" && sfs != "none" {
					WriteError(w, http.StatusForbidden, "Yêu cầu cross-site bị từ chối.")
					return
				}
			}
			if origin := r.Header.Get("Origin"); origin != "" && !originAllowed(origin, cfg) {
				WriteError(w, http.StatusForbidden, "Origin không hợp lệ.")
				return
			}
		}

		// 3. Kiểm tra khóa truy cập ACCESS_TOKEN (nếu được bật).
		if cfg.AccessToken != "" && !isAuthExemptPath(r.URL.Path) {
			if !isRequestAuthorized(r, cfg.AccessToken) {
				WriteError(w, http.StatusUnauthorized, "Phiên chưa mở khóa. Vui lòng nhập ACCESS_TOKEN.")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

// RegisterAuthRoutes đăng ký cặp endpoint kiểm tra và mở khóa phiên bằng ACCESS_TOKEN.
func RegisterAuthRoutes(mux *http.ServeMux, accessToken string) {
	mux.HandleFunc("GET /api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		locked := accessToken != "" && !isRequestAuthorized(r, accessToken)
		WriteJSON(w, http.StatusOK, map[string]bool{
			"locked": locked,
		})
	})

	mux.HandleFunc("POST /api/auth/unlock", func(w http.ResponseWriter, r *http.Request) {
		if accessToken == "" {
			WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
		var req struct {
			Token string `json:"token"`
		}
		if err := DecodeJSON(w, r, &req); err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		if !constantTimeEquals(req.Token, accessToken) {
			WriteError(w, http.StatusUnauthorized, "Mã truy cập không chính xác.")
			return
		}
		isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookieName,
			Value:    accessToken,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
			Secure:   isHTTPS,
			MaxAge:   86400 * 30,
		})
		WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
}

// AllowedWSOriginPatterns trả về danh sách host:port hợp lệ cho coder/websocket OriginPatterns.
func AllowedWSOriginPatterns(cfg SecurityConfig) []string {
	out := make([]string, 0, len(cfg.AllowedHosts)+1)
	seen := make(map[string]bool)
	for _, ah := range cfg.AllowedHosts {
		h := strings.TrimSpace(ah)
		if h != "" && !seen[strings.ToLower(h)] {
			seen[strings.ToLower(h)] = true
			out = append(out, h)
		}
	}
	if cfg.DevOrigin != "" {
		if u, err := url.Parse(strings.TrimSpace(cfg.DevOrigin)); err == nil && u.Host != "" {
			if !seen[strings.ToLower(u.Host)] {
				out = append(out, u.Host)
			}
		}
	}
	return out
}
