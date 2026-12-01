//go:build ignore

package storage

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
)

// SaveData2 ghi dữ liệu nguyên tử qua file tạm cùng thư mục -> Sync -> Rename -> Sync thư mục cha.
func SaveData2(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".save-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false

	dirFile, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer dirFile.Close()
	return dirFile.Sync()
}

// AppendLogRecord nối một bản ghi có tiền tố độ dài 4 byte little-endian và Sync xuống đĩa.
func AppendLogRecord(path string, rec []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 4+len(rec))
	binary.LittleEndian.PutUint32(buf[0:4], uint32(len(rec)))
	copy(buf[4:], rec)
	if _, err := f.Write(buf); err != nil {
		return err
	}
	return f.Sync()
}

// RecoverLogRecords đọc toàn bộ bản ghi nguyên vẹn và bỏ qua đuôi cắt cụt (nếu có).
func RecoverLogRecords(path string) ([][]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return [][]byte{}, nil
		}
		return nil, err
	}
	out := make([][]byte, 0)
	pos := 0
	for pos+4 <= len(raw) {
		n := int(binary.LittleEndian.Uint32(raw[pos : pos+4]))
		if n < 0 || pos+4+n > len(raw) {
			break
		}
		rec := make([]byte, n)
		copy(rec, raw[pos+4:pos+4+n])
		out = append(out, rec)
		pos += 4 + n
	}
	return out, nil
}
