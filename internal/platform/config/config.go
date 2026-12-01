package config

import (
	"flag"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// Config chứa toàn bộ cấu hình khởi động của máy chủ NeedCode.
type Config struct {
	BindAddr       string
	AllowedHosts   []string
	AccessToken    string
	DataDir        string
	ContentDir     string
	DevOrigin      string
	GoplsPath      string
	CompileTimeout time.Duration
}

// IsLoopbackHost kiểm tra host (không kèm cổng) có phải loopback nội bộ hay không.
func IsLoopbackHost(host string) bool {
	h := strings.TrimSpace(strings.ToLower(host))
	h = strings.TrimPrefix(h, "[")
	h = strings.TrimSuffix(h, "]")
	if h == "localhost" || h == "127.0.0.1" || h == "::1" {
		return true
	}
	if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func extractHost(hostport string) string {
	h, _, err := net.SplitHostPort(hostport)
	if err == nil {
		return h
	}
	return hostport
}

func parseHosts(csv string) []string {
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Load đọc cấu hình từ biến môi trường và cờ CLI, đồng thời ép bắt buộc ACCESS_TOKEN khi mở ngoài loopback.
func Load(args []string, getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}

	cfg := Config{
		BindAddr:       "127.0.0.1:3333",
		DataDir:        ".needcode",
		GoplsPath:      "gopls",
		CompileTimeout: 15 * time.Second,
	}

	if v := strings.TrimSpace(getenv("BIND_ADDR")); v != "" {
		cfg.BindAddr = v
	}
	if v := strings.TrimSpace(getenv("ACCESS_TOKEN")); v != "" {
		cfg.AccessToken = v
	}
	if v := strings.TrimSpace(getenv("DATA_DIR")); v != "" {
		cfg.DataDir = v
	}
	if v := strings.TrimSpace(getenv("CONTENT_DIR")); v != "" {
		cfg.ContentDir = v
	}
	if v := strings.TrimSpace(getenv("DEV_ORIGIN")); v != "" {
		cfg.DevOrigin = v
	}
	if v := strings.TrimSpace(getenv("GOPLS_PATH")); v != "" {
		cfg.GoplsPath = v
	}
	if v := strings.TrimSpace(getenv("COMPILE_TIMEOUT_S")); v != "" {
		secs, err := strconv.Atoi(v)
		if err != nil || secs <= 0 {
			return Config{}, fmt.Errorf("COMPILE_TIMEOUT_S không hợp lệ: %q", v)
		}
		cfg.CompileTimeout = time.Duration(secs) * time.Second
	}

	allowedHostsRaw := strings.TrimSpace(getenv("ALLOWED_HOSTS"))

	fs := flag.NewFlagSet("needcode", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.BindAddr, "bind-addr", cfg.BindAddr, "Địa chỉ lắng nghe (ví dụ 127.0.0.1:3333 hoặc 0.0.0.0:3333)")
	fs.StringVar(&allowedHostsRaw, "allowed-hosts", allowedHostsRaw, "Danh sách Host hợp lệ ngăn cách bởi dấu phẩy")
	fs.StringVar(&cfg.AccessToken, "access-token", cfg.AccessToken, "Mã truy cập bắt buộc khi không chạy loopback")
	fs.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "Thư mục lưu SQLite và workspace")
	fs.StringVar(&cfg.ContentDir, "content-dir", cfg.ContentDir, "Thư mục content tường minh")
	fs.StringVar(&cfg.DevOrigin, "dev-origin", cfg.DevOrigin, "Origin dev Vite (chỉ dùng phát triển)")
	fs.StringVar(&cfg.GoplsPath, "gopls-path", cfg.GoplsPath, "Đường dẫn thực thi gopls")
	if err := fs.Parse(args); err != nil {
		return Config{}, fmt.Errorf("cờ dòng lệnh không hợp lệ: %w", err)
	}

	bindHost, bindPort, err := net.SplitHostPort(cfg.BindAddr)
	if err != nil || bindPort == "" {
		return Config{}, fmt.Errorf("BIND_ADDR không hợp lệ (%q): phải có dạng host:port", cfg.BindAddr)
	}

	if allowedHostsRaw != "" {
		cfg.AllowedHosts = parseHosts(allowedHostsRaw)
	} else {
		cfg.AllowedHosts = []string{
			"localhost:" + bindPort,
			"127.0.0.1:" + bindPort,
		}
	}
	if len(cfg.AllowedHosts) == 0 {
		return Config{}, fmt.Errorf("ALLOWED_HOSTS không được rỗng")
	}

	// Chặn khởi động nếu BIND_ADDR không phải loopback HOẶC có bất kỳ host nào trong ALLOWED_HOSTS không phải loopback mà ACCESS_TOKEN rỗng.
	nonLoopback := !IsLoopbackHost(bindHost)
	for _, ah := range cfg.AllowedHosts {
		if !IsLoopbackHost(extractHost(ah)) {
			nonLoopback = true
			break
		}
	}
	if nonLoopback && strings.TrimSpace(cfg.AccessToken) == "" {
		return Config{}, fmt.Errorf("từ chối khởi động: bắt buộc đặt ACCESS_TOKEN khi BIND_ADDR (%s) hoặc ALLOWED_HOSTS (%s) mở ngoài loopback", cfg.BindAddr, strings.Join(cfg.AllowedHosts, ","))
	}

	return cfg, nil
}
