package lsp

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
)

// Bridge nối 1:1 giữa mỗi kết nối WebSocket /api/lsp với một tiến trình gopls serve độc lập.
type Bridge struct {
	workspaceRoot  string
	goplsPath      string
	logger         *slog.Logger

	mu             sync.Mutex
	allowedOrigins []string
	activeCancel   context.CancelFunc
	activeCount    int
}

// NewBridge khởi tạo cầu nối LSP tới gopls cục bộ.
func NewBridge(workspaceRoot, goplsPath string, allowedOrigins []string, logger *slog.Logger) *Bridge {
	if strings.TrimSpace(goplsPath) == "" {
		goplsPath = "gopls"
	}
	cp := make([]string, len(allowedOrigins))
	copy(cp, allowedOrigins)
	return &Bridge{
		workspaceRoot:  workspaceRoot,
		goplsPath:      goplsPath,
		allowedOrigins: cp,
		logger:         logger,
	}
}

// SetAllowedOrigins cập nhật danh sách OriginPatterns được phép (phục vụ kiểm thử hoặc đổi cấu hình động).
func (b *Bridge) SetAllowedOrigins(origins []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	cp := make([]string, len(origins))
	copy(cp, origins)
	b.allowedOrigins = cp
}

// Available kiểm tra binary gopls có sẵn trên hệ thống hay không.
func (b *Bridge) Available() bool {
	_, err := exec.LookPath(b.goplsPath)
	return err == nil
}

// ActiveSessions trả về số phiên gopls đang chạy (dùng kiểm chứng không rò rỉ tiến trình).
func (b *Bridge) ActiveSessions() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.activeCount
}

func cleanGoEnv(base []string) []string {
	out := make([]string, 0, len(base)+3)
	for _, kv := range base {
		if strings.HasPrefix(kv, "GOTOOLCHAIN=") ||
			strings.HasPrefix(kv, "GOPROXY=") ||
			strings.HasPrefix(kv, "GOWORK=") {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
	return out
}

func (b *Bridge) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	resolvedPath, err := exec.LookPath(b.goplsPath)
	if err != nil {
		http.Error(w, "gopls chưa được cài đặt trên máy chủ.", http.StatusServiceUnavailable)
		return
	}

	b.mu.Lock()
	origins := make([]string, len(b.allowedOrigins))
	copy(origins, b.allowedOrigins)
	b.mu.Unlock()

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: origins,
	})
	if err != nil {
		return
	}
	conn.SetReadLimit(4 << 20)
	defer conn.CloseNow()

	sessCtx, sessCancel := context.WithCancel(r.Context())
	defer sessCancel()

	// Thay thế sạch sẽ phiên gopls cũ nếu người dùng vừa reload trình duyệt.
	b.mu.Lock()
	if b.activeCancel != nil {
		b.activeCancel()
	}
	b.activeCancel = sessCancel
	b.activeCount++
	b.mu.Unlock()

	defer func() {
		b.mu.Lock()
		b.activeCount--
		b.mu.Unlock()
	}()

	cmd := exec.CommandContext(sessCtx, resolvedPath, "serve")
	cmd.Dir = b.workspaceRoot
	cmd.Env = cleanGoEnv(os.Environ())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return
	}
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		if b.logger != nil {
			b.logger.Warn("khởi chạy gopls thất bại", "error", err)
		}
		return
	}

	defer func() {
		sessCancel()
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		_ = cmd.Wait()
	}()

	errCh := make(chan error, 2)

	// Chiều 1: WebSocket -> gopls stdin (đóng khung Content-Length chuẩn LSP).
	go func() {
		for {
			_, data, err := conn.Read(sessCtx)
			if err != nil {
				errCh <- err
				return
			}
			header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(data))
			if _, err := io.WriteString(stdin, header); err != nil {
				errCh <- err
				return
			}
			if _, err := stdin.Write(data); err != nil {
				errCh <- err
				return
			}
		}
	}()

	// Chiều 2: gopls stdout -> WebSocket (đọc Content-Length chuẩn LSP).
	go func() {
		br := bufio.NewReaderSize(stdout, 64*1024)
		for {
			msg, err := readLSPMessage(br)
			if err != nil {
				errCh <- err
				return
			}
			if err := conn.Write(sessCtx, websocket.MessageText, msg); err != nil {
				errCh <- err
				return
			}
		}
	}()

	select {
	case <-sessCtx.Done():
	case <-errCh:
		sessCancel()
	}
}

func readLSPMessage(br *bufio.Reader) ([]byte, error) {
	contentLen := -1
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "content-length:") {
			val := strings.TrimSpace(trimmed[len("content-length:"):])
			n, err := strconv.Atoi(val)
			if err != nil || n < 0 || n > 16<<20 {
				return nil, fmt.Errorf("Content-Length LSP không hợp lệ: %q", val)
			}
			contentLen = n
		}
	}
	if contentLen < 0 {
		return nil, fmt.Errorf("thiếu header Content-Length từ gopls")
	}
	buf := make([]byte, contentLen)
	if _, err := io.ReadFull(br, buf); err != nil {
		return nil, err
	}
	return buf, nil
}
