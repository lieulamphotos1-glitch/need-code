//go:build ignore

package storage

import "errors"

var errNotImplemented = errors.New("chưa cài đặt")

// SaveData2 ghi dữ liệu nguyên tử qua file tạm cùng thư mục -> Sync -> Rename -> Sync thư mục cha.
func SaveData2(path string, data []byte) error {
	return errNotImplemented
}

// AppendLogRecord nối một bản ghi có tiền tố độ dài 4 byte little-endian và Sync xuống đĩa.
func AppendLogRecord(path string, rec []byte) error {
	return errNotImplemented
}

// RecoverLogRecords đọc toàn bộ bản ghi nguyên vẹn và bỏ qua đuôi cắt cụt (nếu có).
func RecoverLogRecords(path string) ([][]byte, error) {
	return nil, errNotImplemented
}
