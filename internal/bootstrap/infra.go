package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"needcode/content"
	"needcode/internal/curriculum/adapters/fsloader"
	curriculumuc "needcode/internal/curriculum/usecase"
	"needcode/internal/lsp"
	"needcode/internal/platform/config"
	"needcode/internal/platform/contentfs"
	"needcode/internal/platform/httpserver"
	"needcode/internal/platform/logging"
	platformsqlite "needcode/internal/platform/sqlite"
	progresssqlite "needcode/internal/progress/adapters/sqlite"
	progressuc "needcode/internal/progress/usecase"
	"needcode/internal/runner"
)

// Infra gom các thành phần hạ tầng và service đã khởi tạo.
type Infra struct {
	Config        config.Config
	Logger        *slog.Logger
	DB            *sql.DB
	ContentDir    string
	ContentSource string
	Curriculum    *curriculumuc.Service
	Progress      *progressuc.Service
	Runner        *runner.Service
	LSPBridge     *lsp.Bridge
}

// InitInfra khởi tạo toàn bộ tầng hạ tầng: logger, SQLite, content resolver, curriculum, progress, runner, LSP.
func InitInfra(ctx context.Context, cfg config.Config, clock func() time.Time, loc *time.Location) (*Infra, error) {
	if clock == nil {
		clock = time.Now
	}
	logger := logging.New(os.Stderr, false)

	cwd, _ := os.Getwd()
	contentDir, contentSource, err := contentfs.Resolve(cfg.ContentDir, cwd, cfg.DataDir, content.FS)
	if err != nil {
		return nil, fmt.Errorf("phân giải thư mục content thất bại: %w", err)
	}

	dbPath := filepath.Join(cfg.DataDir, "needcode.db")
	db, err := platformsqlite.Open(ctx, dbPath, clock)
	if err != nil {
		return nil, fmt.Errorf("khởi tạo SQLite thất bại: %w", err)
	}

	loader, err := fsloader.Load(contentDir)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("nạp nội dung curriculum thất bại: %w", err)
	}

	runnerSvc, err := runner.NewService(cfg.DataDir, contentDir, cfg.CompileTimeout)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("khởi tạo runner service thất bại: %w", err)
	}

	secCfg := httpserver.SecurityConfig{
		BindAddr:     cfg.BindAddr,
		AllowedHosts: cfg.AllowedHosts,
		AccessToken:  cfg.AccessToken,
		DevOrigin:    cfg.DevOrigin,
	}
	lspBridge := lsp.NewBridge(runnerSvc.WorkspaceRoot(), cfg.GoplsPath, httpserver.AllowedWSOriginPatterns(secCfg), logger)

	return &Infra{
		Config:        cfg,
		Logger:        logger,
		DB:            db,
		ContentDir:    contentDir,
		ContentSource: contentSource,
		Curriculum:    curriculumuc.NewService(loader),
		Progress:      progressuc.NewService(progresssqlite.NewRepository(db), clock, loc),
		Runner:        runnerSvc,
		LSPBridge:     lspBridge,
	}, nil
}

// Close đóng tài nguyên CSDL sạch sẽ.
func (i *Infra) Close() error {
	if i.DB != nil {
		return i.DB.Close()
	}
	return nil
}
