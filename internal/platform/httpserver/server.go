package httpserver

import (
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"
)

// NewServer lắp ghép máy chủ HTTP dùng đúng cfg.BindAddr, lớp bảo mật và SPA fallback.
func NewServer(cfg SecurityConfig, apiMux *http.ServeMux, spaFS fs.FS, logger *slog.Logger) *http.Server {
	rootMux := http.NewServeMux()
	if apiMux != nil {
		rootMux.Handle("/api/", apiMux)
	}
	if spaFS != nil {
		rootMux.Handle("/", spaHandler(spaFS))
	}

	var handler http.Handler = SecurityMiddleware(cfg, rootMux)
	if logger != nil {
		handler = requestLogMiddleware(logger, handler)
	}

	return &http.Server{
		Addr:              cfg.BindAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
}

func spaHandler(spaFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(spaFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			WriteError(w, http.StatusNotFound, "Không tìm thấy endpoint API.")
			return
		}
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" || clean == "." {
			serveIndexHTML(w, spaFS)
			return
		}
		if f, err := spaFS.Open(clean); err == nil {
			info, statErr := f.Stat()
			_ = f.Close()
			if statErr == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		// Nếu yêu cầu một file tài nguyên có đuôi rõ ràng nhưng không tồn tại thì trả 404.
		if strings.Contains(path.Base(clean), ".") {
			http.NotFound(w, r)
			return
		}
		// Fallback về index.html cho React Router SPA routes (/roadmap, /groups/:slug, /units/:slug).
		serveIndexHTML(w, spaFS)
	})
}

func serveIndexHTML(w http.ResponseWriter, spaFS fs.FS) {
	data, err := fs.ReadFile(spaFS, "index.html")
	if err != nil {
		http.Error(w, "Không tìm thấy giao diện SPA.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func requestLogMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Không bọc WebSocket upgrade để giữ nguyên http.Hijacker.
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sr := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sr, r)
		logger.Debug("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sr.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
