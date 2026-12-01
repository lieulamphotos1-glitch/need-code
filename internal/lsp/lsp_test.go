package lsp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestWSOriginRejected(t *testing.T) {
	wsRoot := t.TempDir()
	b := NewBridge(wsRoot, "gopls", []string{"localhost:3333"}, nil)
	srv := httptest.NewServer(b)
	defer srv.Close()

	u := "ws" + strings.TrimPrefix(srv.URL, "http")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, resp, err := websocket.Dial(ctx, u, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"https://evil.com"}},
	})
	if err == nil {
		t.Fatalf("expected Origin rejection error, got nil")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		code := 0
		if resp != nil {
			code = resp.StatusCode
		}
		t.Fatalf("expected 403 Forbidden on evil Origin, got %d (err=%v)", code, err)
	}
}

func TestGracefulDegradeMissingGopls(t *testing.T) {
	b := NewBridge(t.TempDir(), "/nonexistent/path/to/gopls-missing", []string{"localhost:3333"}, nil)
	if b.Available() {
		t.Fatalf("expected Available() == false for missing gopls binary")
	}
	req := httptest.NewRequest(http.MethodGet, "http://localhost:3333/api/lsp", nil)
	rec := httptest.NewRecorder()
	b.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 Service Unavailable when gopls missing, got %d", rec.Code)
	}
}

func TestReloadSecondInitializeSucceeds(t *testing.T) {
	wsRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(wsRoot, "go.mod"), []byte("module testws\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(wsRoot, "demo")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	solPath := filepath.Join(pkgDir, "solution.go")
	solSrc := "package demo\n\nfunc Add(a, b int) int { return a + b }\n"
	if err := os.WriteFile(solPath, []byte(solSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	b := NewBridge(wsRoot, "gopls", nil, nil)
	if !b.Available() {
		t.Fatalf("gopls must be installed in preflight environment")
	}

	srv := httptest.NewServer(b)
	defer srv.Close()

	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	b.SetAllowedOrigins([]string{parsed.Host})

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	rootURI := "file://" + wsRoot

	sendInit := func(conn *websocket.Conn, id int) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		initMsg := map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  "initialize",
			"params": map[string]any{
				"processId":    nil,
				"rootUri":      rootURI,
				"capabilities": map[string]any{},
			},
		}
		raw, _ := json.Marshal(initMsg)
		if err := conn.Write(ctx, websocket.MessageText, raw); err != nil {
			t.Fatalf("write initialize(%d): %v", id, err)
		}

		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				t.Fatalf("read response for initialize(%d): %v", id, err)
			}
			var resp struct {
				ID     *int            `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.Unmarshal(msg, &resp); err != nil {
				continue
			}
			if resp.ID != nil && *resp.ID == id {
				if resp.Error != nil {
					t.Fatalf("initialize(%d) returned LSP error: %s", id, resp.Error.Message)
				}
				if len(resp.Result) == 0 {
					t.Fatalf("initialize(%d) returned empty result", id)
				}
				return
			}
		}
	}

	// Session 1: initialize then close (simulating page unload)
	ctx1, cancel1 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel1()
	conn1, _, err := websocket.Dial(ctx1, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://" + parsed.Host}},
	})
	if err != nil {
		t.Fatalf("dial session 1: %v", err)
	}
	sendInit(conn1, 1)
	_ = conn1.Close(websocket.StatusNormalClosure, "reload")

	// Session 2: fresh reload initialize + initialized + didOpen MUST succeed with zero already-initialized error!
	ctx2, cancel2 := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel2()
	conn2, _, err := websocket.Dial(ctx2, wsURL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://" + parsed.Host}},
	})
	if err != nil {
		t.Fatalf("dial session 2: %v", err)
	}
	defer conn2.Close(websocket.StatusNormalClosure, "done")
	sendInit(conn2, 2)

	initializedNotif, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  "initialized",
		"params":  map[string]any{},
	})
	if err := conn2.Write(ctx2, websocket.MessageText, initializedNotif); err != nil {
		t.Fatalf("write initialized: %v", err)
	}

	didOpenNotif, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        "file://" + solPath,
				"languageId": "go",
				"version":    1,
				"text":       solSrc,
			},
		},
	})
	if err := conn2.Write(ctx2, websocket.MessageText, didOpenNotif); err != nil {
		t.Fatalf("write didOpen: %v", err)
	}

	// Close session 2 and verify active count returns to 0 cleanly
	_ = conn2.Close(websocket.StatusNormalClosure, "done")
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if b.ActiveSessions() == 0 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	if b.ActiveSessions() != 0 {
		t.Fatalf("expected 0 active gopls sessions after close, got %d", b.ActiveSessions())
	}
}
