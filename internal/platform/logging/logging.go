package logging

import (
	"io"
	"log/slog"
	"os"
)

// New khởi tạo logger chuẩn slog dạng văn bản gọn gàng, tuyệt đối không emoji.
func New(w io.Writer, debug bool) *slog.Logger {
	if w == nil {
		w = os.Stderr
	}
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: level,
	}))
}
