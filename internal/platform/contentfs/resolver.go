package contentfs

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Resolve phân giải thư mục content theo 3 tầng: CONTENT_DIR -> ./content/go.mod -> giải nén lười có hash từ embedded FS.
func Resolve(explicitDir, cwd, dataDir string, embedded fs.FS) (string, string, error) {
	if explicitDir != "" {
		abs, err := filepath.Abs(explicitDir)
		if err != nil {
			return "", "", fmt.Errorf("CONTENT_DIR không hợp lệ: %w", err)
		}
		if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
			return "", "", fmt.Errorf("không tìm thấy go.mod trong CONTENT_DIR (%s): %w", abs, err)
		}
		return abs, "env", nil
	}

	if cwd != "" {
		localDir := filepath.Join(cwd, "content")
		if _, err := os.Stat(filepath.Join(localDir, "go.mod")); err == nil {
			abs, absErr := filepath.Abs(localDir)
			if absErr == nil {
				return abs, "local", nil
			}
			return localDir, "local", nil
		}
	}

	if embedded == nil {
		return "", "", fmt.Errorf("không tìm thấy thư mục content cục bộ và embedded FS rỗng")
	}
	if dataDir == "" {
		return "", "", fmt.Errorf("DATA_DIR rỗng nên không thể giải nén content nhúng")
	}

	hash, paths, err := hashEmbeddedFS(embedded)
	if err != nil {
		return "", "", fmt.Errorf("tính hash content nhúng thất bại: %w", err)
	}

	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return "", "", err
	}
	targetDir := filepath.Join(absData, "content", hash[:16])
	readyFile := filepath.Join(targetDir, ".ready")
	if _, err := os.Stat(readyFile); err == nil {
		if _, modErr := os.Stat(filepath.Join(targetDir, "go.mod")); modErr == nil {
			return targetDir, "embedded", nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(targetDir), 0o755); err != nil {
		return "", "", err
	}
	tmpDir, err := os.MkdirTemp(filepath.Dir(targetDir), "extract-*")
	if err != nil {
		return "", "", err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	for _, rel := range paths {
		data, err := fs.ReadFile(embedded, rel)
		if err != nil {
			return "", "", fmt.Errorf("đọc %s từ content nhúng thất bại: %w", rel, err)
		}
		dst := filepath.Join(tmpDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", "", err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return "", "", err
		}
	}
	if err := os.WriteFile(filepath.Join(tmpDir, ".ready"), []byte(hash+"\n"), 0o644); err != nil {
		return "", "", err
	}

	if err := os.Rename(tmpDir, targetDir); err != nil {
		// Trường hợp có tiến trình khác vừa giải nén cùng hash xong.
		if _, statErr := os.Stat(readyFile); statErr == nil {
			return targetDir, "embedded", nil
		}
		return "", "", fmt.Errorf("chuyển thư mục content giải nén thất bại: %w", err)
	}
	cleanup = false
	return targetDir, "embedded", nil
}

func hashEmbeddedFS(embedded fs.FS) (string, []string, error) {
	var paths []string
	err := fs.WalkDir(embedded, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		paths = append(paths, p)
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	sort.Strings(paths)

	h := sha256.New()
	for _, p := range paths {
		data, err := fs.ReadFile(embedded, p)
		if err != nil {
			return "", nil, err
		}
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(data)
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), paths, nil
}
