package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"needcode/internal/bootstrap"
	"needcode/internal/platform/config"
	"needcode/web"
)

func main() {
	cfg, err := config.Load(os.Args[1:], os.Getenv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lỗi cấu hình NeedCode: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		loc = time.Local
	}

	app, err := bootstrap.NewApp(ctx, cfg, web.DistFS(), time.Now, loc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Khởi tạo NeedCode thất bại: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	app.Infra.Logger.Info("NeedCode đang lắng nghe",
		"bind_addr", cfg.BindAddr,
		"content_source", app.Infra.ContentSource,
		"gopls_available", app.Infra.LSPBridge.Available(),
		"auth_required", cfg.AccessToken != "",
	)

	errCh := make(chan error, 1)
	go func() {
		if err := app.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = app.Server.Shutdown(shutdownCtx)
	case serveErr := <-errCh:
		if serveErr != nil {
			fmt.Fprintf(os.Stderr, "Máy chủ HTTP dừng với lỗi: %v\n", serveErr)
			os.Exit(1)
		}
	}
}
