package runner

import (
	"context"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"needcode/content/manifest"
)

// FileContent biểu diễn tên và nội dung của một file mã nguồn Go.
type FileContent struct {
	Name    string
	Content string
}

// EditorFile biểu diễn một file hiển thị trên CodeMirror (có thể chỉnh sửa hoặc tab đối chiếu chỉ đọc).
type EditorFile struct {
	Name        string
	Content     string
	LSPURI      string
	Editable    bool
	IsReference bool
}

// Service quản lý workspace Go 1.27 trên đĩa và thực thi kiểm thử cô lập bằng go test -overlay.
type Service struct {
	dataDir        string
	contentDir     string
	workspacesDir  string
	backupsDir     string
	compileTimeout time.Duration

	mu          sync.Mutex
	keyLocks    map[string]*workspaceRunLock
}

type workspaceRunLock struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	runMu  sync.Mutex
}

// NewService khởi tạo runner Service và bảo đảm <DATA_DIR>/workspaces/go.mod hợp lệ cho Go 1.27.
func NewService(dataDir, contentDir string, compileTimeout time.Duration) (*Service, error) {
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	absContent, err := filepath.Abs(contentDir)
	if err != nil {
		return nil, err
	}
	if compileTimeout <= 0 {
		compileTimeout = 15 * time.Second
	}

	wsRoot := filepath.Join(absData, "workspaces")
	backupsDir := filepath.Join(absData, "backups")
	if err := os.MkdirAll(wsRoot, 0o755); err != nil {
		return nil, fmt.Errorf("không tạo được thư mục workspaces: %w", err)
	}
	if err := os.MkdirAll(backupsDir, 0o755); err != nil {
		return nil, fmt.Errorf("không tạo được thư mục backups: %w", err)
	}

	goModContent := fmt.Sprintf("module needcode-workspaces\n\ngo 1.27\n\nrequire needcode/content v0.0.0\n\nreplace needcode/content => %s\n", absContent)
	goModPath := filepath.Join(wsRoot, "go.mod")
	existing, err := os.ReadFile(goModPath)
	if err != nil || string(existing) != goModContent {
		if err := atomicWriteFile(goModPath, []byte(goModContent), 0o644); err != nil {
			return nil, fmt.Errorf("không ghi được workspaces/go.mod: %w", err)
		}
	}

	return &Service{
		dataDir:        absData,
		contentDir:     absContent,
		workspacesDir:  wsRoot,
		backupsDir:     backupsDir,
		compileTimeout: compileTimeout,
		keyLocks:       make(map[string]*workspaceRunLock),
	}, nil
}

// WorkspaceRoot trả về đường dẫn gốc <DATA_DIR>/workspaces (dùng làm root cho gopls).
func (s *Service) WorkspaceRoot() string {
	return s.workspacesDir
}

// WorkspaceDir trả về đường dẫn đã xác thực cho một workspace key.
func (s *Service) WorkspaceDir(key string) (string, error) {
	if err := manifest.ValidateSlug(key); err != nil {
		return "", fmt.Errorf("workspace key không hợp lệ: %w", err)
	}
	dir := filepath.Join(s.workspacesDir, key)
	rel, err := filepath.Rel(s.workspacesDir, dir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("phát hiện path traversal ở workspace key: %q", key)
	}
	return dir, nil
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// EnsureWorkspace tạo thư mục workspace, chỉ seed các file starter chưa tồn tại trên đĩa và kiểm tra file nền còn thiếu.
func (s *Service) EnsureWorkspace(key string, starterFiles []FileContent, requiredPrereqs []string) (string, []EditorFile, []string, error) {
	dir, err := s.WorkspaceDir(key)
	if err != nil {
		return "", nil, nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, nil, err
	}

	// Kiểm tra các file nền từ mốc trước trước khi seed starter.
	var missingPrereqs []string
	for _, reqName := range requiredPrereqs {
		if err := manifest.ValidateFilename(reqName); err != nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, reqName)); os.IsNotExist(err) {
			missingPrereqs = append(missingPrereqs, reqName)
		}
	}
	sort.Strings(missingPrereqs)

	// Chỉ seed file starter chưa tồn tại trên đĩa, tuyệt đối không ghi đè code hiện có của người học.
	for _, sf := range starterFiles {
		if err := manifest.ValidateFilename(sf.Name); err != nil {
			return "", nil, nil, err
		}
		target := filepath.Join(dir, sf.Name)
		if _, err := os.Stat(target); os.IsNotExist(err) {
			if err := atomicWriteFile(target, []byte(sf.Content), 0o644); err != nil {
				return "", nil, nil, err
			}
		}
	}

	files, err := s.ReadWorkspaceFiles(key)
	if err != nil {
		return "", nil, nil, err
	}
	return dir, files, missingPrereqs, nil
}

// ReadWorkspaceFiles đọc toàn bộ file .go (trừ *_test.go) hiện có trên đĩa trong workspace.
func (s *Service) ReadWorkspaceFiles(key string) ([]EditorFile, error) {
	dir, err := s.WorkspaceDir(key)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []EditorFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		if err := manifest.ValidateFilename(e.Name()); err != nil {
			continue
		}
		absPath := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(absPath)
		if err != nil {
			return nil, err
		}
		out = append(out, EditorFile{
			Name:     e.Name(),
			Content:  string(b),
			LSPURI:   "file://" + absPath,
			Editable: true,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// WriteWorkspaceFiles ghi danh sách file nguồn hợp lệ xuống workspace một cách nguyên tử.
func (s *Service) WriteWorkspaceFiles(key string, files []FileContent) error {
	dir, err := s.WorkspaceDir(key)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := manifest.ValidateFilename(f.Name); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		target := filepath.Join(dir, f.Name)
		if err := atomicWriteFile(target, []byte(f.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// ApplyBaselineWithBackup sao lưu toàn bộ file hiện có sang <DATA_DIR>/backups/<key>-<YYYYMMDD-HHMMSS>/ trước khi nạp baseline + starter.
func (s *Service) ApplyBaselineWithBackup(key string, baselineFiles, starterFiles []FileContent, clock func() time.Time) (string, []EditorFile, error) {
	if clock == nil {
		clock = time.Now
	}
	dir, err := s.WorkspaceDir(key)
	if err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, err
	}

	// Sao lưu toàn bộ file .go hiện có trước khi ghi đè.
	existing, err := s.ReadWorkspaceFiles(key)
	if err != nil {
		return "", nil, err
	}
	backupDir := ""
	if len(existing) > 0 {
		ts := clock().UTC().Format("20060102-150405")
		candidate := filepath.Join(s.backupsDir, fmt.Sprintf("%s-%s", key, ts))
		for suffix := 1; ; suffix++ {
			if _, statErr := os.Stat(candidate); os.IsNotExist(statErr) {
				break
			}
			candidate = filepath.Join(s.backupsDir, fmt.Sprintf("%s-%s-%d", key, ts, suffix))
		}
		if err := os.MkdirAll(candidate, 0o755); err != nil {
			return "", nil, fmt.Errorf("không tạo được thư mục sao lưu: %w", err)
		}
		for _, ef := range existing {
			if err := atomicWriteFile(filepath.Join(candidate, ef.Name), []byte(ef.Content), 0o644); err != nil {
				return "", nil, fmt.Errorf("sao lưu file %s thất bại: %w", ef.Name, err)
			}
		}
		backupDir = candidate
	}

	// Xóa các file .go cũ trong workspace trước khi nạp trạng thái sạch.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}

	written := make(map[string]bool)
	for _, bf := range baselineFiles {
		if err := manifest.ValidateFilename(bf.Name); err != nil {
			return "", nil, err
		}
		if err := atomicWriteFile(filepath.Join(dir, bf.Name), []byte(bf.Content), 0o644); err != nil {
			return "", nil, err
		}
		written[bf.Name] = true
	}
	for _, sf := range starterFiles {
		if err := manifest.ValidateFilename(sf.Name); err != nil {
			return "", nil, err
		}
		if written[sf.Name] {
			continue
		}
		if err := atomicWriteFile(filepath.Join(dir, sf.Name), []byte(sf.Content), 0o644); err != nil {
			return "", nil, err
		}
		written[sf.Name] = true
	}

	updated, err := s.ReadWorkspaceFiles(key)
	if err != nil {
		return "", nil, err
	}
	return backupDir, updated, nil
}

// Format định dạng mã nguồn Go theo chuẩn gofmt.
func (s *Service) Format(ctx context.Context, code string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	formatted, err := format.Source([]byte(code))
	if err != nil {
		return "", fmt.Errorf("lỗi cú pháp Go khi format: %w", err)
	}
	return string(formatted), nil
}
