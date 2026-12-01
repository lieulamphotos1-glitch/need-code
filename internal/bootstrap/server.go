package bootstrap

import (
	"context"
	"io/fs"
	"net/http"
	"time"

	currhttp "needcode/internal/curriculum/adapters/httpapi"
	"needcode/internal/platform/config"
	"needcode/internal/platform/httpserver"
	proghttp "needcode/internal/progress/adapters/httpapi"
	"needcode/internal/runner"
)

// App là thực thể ứng dụng hoàn chỉnh sẵn sàng phục vụ HTTP/WebSocket.
type App struct {
	Infra  *Infra
	Server *http.Server
}

// NewApp khởi tạo toàn bộ hạ tầng, gắn các adapter HTTP/WS và trả về App sẵn sàng chạy.
func NewApp(ctx context.Context, cfg config.Config, spaFS fs.FS, clock func() time.Time, loc *time.Location) (*App, error) {
	infra, err := InitInfra(ctx, cfg, clock, loc)
	if err != nil {
		return nil, err
	}

	apiMux := http.NewServeMux()
	apiMux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		httpserver.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":              true,
			"gopls_available": infra.LSPBridge.Available(),
			"auth_required":   cfg.AccessToken != "",
			"content_source":  infra.ContentSource,
		})
	})

	httpserver.RegisterAuthRoutes(apiMux, cfg.AccessToken)
	currhttp.NewHandler(infra.Curriculum, infra.Progress).Register(apiMux)
	proghttp.NewHandler(infra.Curriculum, infra.Progress).Register(apiMux)
	runner.NewHTTPHandler(infra.Runner, infra.Curriculum, infra.Progress, clock).Register(apiMux)
	apiMux.Handle("GET /api/lsp", infra.LSPBridge)

	secCfg := httpserver.SecurityConfig{
		BindAddr:     cfg.BindAddr,
		AllowedHosts: cfg.AllowedHosts,
		AccessToken:  cfg.AccessToken,
		DevOrigin:    cfg.DevOrigin,
	}
	srv := httpserver.NewServer(secCfg, apiMux, spaFS, infra.Logger)

	return &App{
		Infra:  infra,
		Server: srv,
	}, nil
}

// Close giải phóng hạ tầng của App.
func (a *App) Close() error {
	if a.Infra != nil {
		return a.Infra.Close()
	}
	return nil
}
