//go:build ignore

package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-save-atomic",
		Name:            "SaveData2 tạo file mới và thay thế inode nguyên tử",
		Kind:            "sample",
		InputDisplay:    "SaveData2(v1) -> SaveData2(v2)",
		ExpectedDisplay: "nội dung v2 và inode mới khác v1",
	}, func() (string, error) {
		dir := t.TempDir()
		p := filepath.Join(dir, "state.dat")
		if err := SaveData2(p, []byte("phien-ban-1")); err != nil {
			return "", fmt.Errorf("SaveData2 v1 thất bại: %w", err)
		}
		st1, err := os.Stat(p)
		if err != nil {
			return "", err
		}
		ino1 := st1.Sys().(*syscall.Stat_t).Ino

		if err := SaveData2(p, []byte("phien-ban-2-hoan-chinh")); err != nil {
			return "", fmt.Errorf("SaveData2 v2 thất bại: %w", err)
		}
		st2, err := os.Stat(p)
		if err != nil {
			return "", err
		}
		ino2 := st2.Sys().(*syscall.Stat_t).Ino

		got, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		if string(got) != "phien-ban-2-hoan-chinh" {
			return string(got), fmt.Errorf("nội dung sai: %q", string(got))
		}
		if ino1 == ino2 {
			return fmt.Sprintf("ino=%d", ino2), fmt.Errorf("inode không đổi (%d == %d): có dấu hiệu ghi đè tại chỗ thay vì rename nguyên tử", ino1, ino2)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return "", err
		}
		if len(entries) != 1 || entries[0].Name() != "state.dat" {
			return fmt.Sprintf("files=%d", len(entries)), fmt.Errorf("còn sót file tạm trong thư mục sau SaveData2")
		}
		return fmt.Sprintf("len=%d, inode %d -> %d", len(got), ino1, ino2), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "concurrent-reader-atomic",
		Name:            "Độc giả song song không bao giờ đọc phải dữ liệu rỗng/nửa vời trong 50 lần ghi đè",
		Kind:            "hidden",
		InputDisplay:    "50 lần SaveData2 luân phiên 2 payload 8KB + goroutine đọc liên tục",
		ExpectedDisplay: "100% lượt đọc khớp trọn vẹn payload A hoặc B",
	}, func() (string, error) {
		dir := t.TempDir()
		p := filepath.Join(dir, "concurrent.dat")
		payloadA := bytes.Repeat([]byte("A"), 8192)
		payloadB := bytes.Repeat([]byte("B"), 8192)
		if err := SaveData2(p, payloadA); err != nil {
			return "", err
		}

		var stop atomic.Bool
		var badReads atomic.Int64
		var totalReads atomic.Int64
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				b, err := os.ReadFile(p)
				if err != nil {
					badReads.Add(1)
					continue
				}
				totalReads.Add(1)
				if !bytes.Equal(b, payloadA) && !bytes.Equal(b, payloadB) {
					badReads.Add(1)
				}
			}
		}()

		for i := 0; i < 50; i++ {
			pl := payloadA
			if i%2 == 1 {
				pl = payloadB
			}
			if err := SaveData2(p, pl); err != nil {
				stop.Store(true)
				wg.Wait()
				return "", fmt.Errorf("SaveData2 vòng %d thất bại: %w", i, err)
			}
		}
		stop.Store(true)
		wg.Wait()

		if badReads.Load() > 0 {
			return fmt.Sprintf("badReads=%d", badReads.Load()), fmt.Errorf("phát hiện %d lần đọc phải dữ liệu nửa vời/rỗng", badReads.Load())
		}
		return fmt.Sprintf("reads=%d, torn=0", totalReads.Load()), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "append-log-torn-tail",
		Name:            "Phục hồi Append-Only Log khi đuôi payload hoặc header bị cắt cụt",
		Kind:            "edge",
		InputDisplay:    "3 bản ghi hợp lệ + đuôi payload thiếu byte + đuôi header 2 byte",
		ExpectedDisplay: "phục hồi đúng 3 bản ghi đầu",
	}, func() (string, error) {
		dir := t.TempDir()
		logPath := filepath.Join(dir, "wal.log")

		// File chưa tồn tại trả về rỗng
		empty, err := RecoverLogRecords(logPath)
		if err != nil || len(empty) != 0 {
			return "", fmt.Errorf("file chưa tồn tại phải trả rỗng, nhận len=%d err=%v", len(empty), err)
		}

		want := []string{"set k1 v1", "set k2 v2", "del k1"}
		for _, w := range want {
			if err := AppendLogRecord(logPath, []byte(w)); err != nil {
				return "", fmt.Errorf("AppendLogRecord(%q): %w", w, err)
			}
		}

		// Cố tình nối thêm một bản ghi bị cắt cụt (khai báo dài 20 byte nhưng chỉ có 5 byte)
		f, err := os.OpenFile(logPath, os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return "", err
		}
		var hdr [4]byte
		binary.LittleEndian.PutUint32(hdr[:], 20)
		_, _ = f.Write(hdr[:])
		_, _ = f.Write([]byte("half!"))
		_ = f.Close()

		got, err := RecoverLogRecords(logPath)
		if err != nil {
			return "", fmt.Errorf("RecoverLogRecords thất bại: %w", err)
		}
		if len(got) != len(want) {
			return fmt.Sprintf("len=%d", len(got)), fmt.Errorf("kỳ vọng %d bản ghi, nhận %d", len(want), len(got))
		}
		for i := range want {
			if string(got[i]) != want[i] {
				return string(got[i]), fmt.Errorf("bản ghi %d sai: nhận %q, kỳ vọng %q", i, string(got[i]), want[i])
			}
		}

		// Kiểm tra trường hợp header cuối chỉ còn 2 byte bị cắt cụt
		logPath2 := filepath.Join(dir, "wal-hdr.log")
		if err := AppendLogRecord(logPath2, []byte("ok-rec")); err != nil {
			return "", err
		}
		f2, err := os.OpenFile(logPath2, os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return "", err
		}
		_, _ = f2.Write([]byte{0x05, 0x00})
		_ = f2.Close()

		got2, err := RecoverLogRecords(logPath2)
		if err != nil || len(got2) != 1 || string(got2[0]) != "ok-rec" {
			return "", fmt.Errorf("phục hồi file có header 2 byte hỏng thất bại: len=%d err=%v", len(got2), err)
		}
		return fmt.Sprintf("recovered=%d, hdr_torn_ok=true", len(got)), nil
	})
}
