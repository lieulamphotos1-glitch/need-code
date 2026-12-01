//go:build ignore

package byodb

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"needcode/content/testkit"
	"needcode/content/trace"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-persist-reopen",
		Name:            "Ghi dữ liệu, đóng và mở lại tệp DB bằng mmap giữ nguyên mọi khóa",
		Kind:            "sample",
		InputDisplay:    "Set(k1=v1, k2=v2) -> Del(k1) -> Close -> Open",
		ExpectedDisplay: "Get(k1)=false, Get(k2)=v2",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "sample.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", fmt.Errorf("Open lần 1 thất bại: %w", err)
		}
		if err := db.Set([]byte("k1"), []byte("v1")); err != nil {
			_ = db.Close()
			return "", err
		}
		if err := db.Set([]byte("k2"), []byte("v2")); err != nil {
			_ = db.Close()
			return "", err
		}
		if ok, err := db.Del([]byte("k1")); err != nil || !ok {
			_ = db.Close()
			return "", fmt.Errorf("Del(k1) thất bại: ok=%v err=%v", ok, err)
		}
		if err := db.Close(); err != nil {
			return "", err
		}

		db2 := &KV{Path: p}
		if err := db2.Open(); err != nil {
			return "", fmt.Errorf("Open lần 2 thất bại: %w", err)
		}
		defer db2.Close()

		trace.BTree("B+Tree đọc trực tiếp từ mmap sau khi mở lại tệp DB", db2.tree.root, db2.tree.get)

		if _, ok := db2.Get([]byte("k1")); ok {
			return "", fmt.Errorf("k1 đã xóa vẫn tồn tại sau reopen")
		}
		v, ok := db2.Get([]byte("k2"))
		if !ok || string(v) != "v2" {
			return string(v), fmt.Errorf("Get(k2) = (%q,%v), kỳ vọng v2", v, ok)
		}
		return fmt.Sprintf("reopen_ok=true, chunks=%d, root=%d", len(db2.mmap.chunks), db2.tree.root), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "mmap-multi-chunk-extension",
		Name:            "Mở rộng >= 3 phân đoạn mmap.chunks với mmapInitSize=64KB và sống sót sau reopen",
		Kind:            "hidden",
		InputDisplay:    "80 khóa x 2KB payload (vượt 64KB -> 128KB -> 256KB -> 512KB)",
		ExpectedDisplay: "len(mmap.chunks) >= 3 và 100% khóa đọc đúng sau khi mở lại",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "chunks.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		ref := make(map[string]string, 80)
		for i := 0; i < 80; i++ {
			k := fmt.Sprintf("big-%03d", i)
			v := fmt.Sprintf("val-%03d-%s", i, bytes.Repeat([]byte{'A' + byte(i%26)}, 2000))
			if err := db.Set([]byte(k), []byte(v)); err != nil {
				_ = db.Close()
				return "", fmt.Errorf("Set(%s) thất bại: %w", k, err)
			}
			ref[k] = v
		}
		chunksBeforeClose := len(db.mmap.chunks)
		trace.BTree("B+Tree trên nhiều phân đoạn mmap", db.tree.root, db.tree.get)
		if err := db.Close(); err != nil {
			return "", err
		}
		if chunksBeforeClose < 3 {
			return fmt.Sprintf("chunks=%d", chunksBeforeClose),
				fmt.Errorf("kỳ vọng mở rộng ít nhất 3 chunk mmap, chỉ ghi nhận %d", chunksBeforeClose)
		}

		db2 := &KV{Path: p}
		if err := db2.Open(); err != nil {
			return "", fmt.Errorf("mở lại file đa chunk thất bại: %w", err)
		}
		defer db2.Close()

		for k, want := range ref {
			got, ok := db2.Get([]byte(k))
			if !ok || string(got) != want {
				return "", fmt.Errorf("khóa %s sai sau reopen", k)
			}
		}
		return fmt.Sprintf("chunks=%d, survived=%d", chunksBeforeClose, len(ref)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "fsync-order-write-data-then-meta",
		Name:            "Xác minh thứ tự bền vững writeData -> fsync -> writeMeta -> fsync qua hook",
		Kind:            "hidden",
		InputDisplay:    "Set(order-key=order-val) với writeAtFn & fsyncFn ghi nhật ký sự kiện",
		ExpectedDisplay: "chuỗi sự kiện rút gọn: [writeData, fsync, writeMeta, fsync]",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "order.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		var events []string
		record := func(ev string) {
			if len(events) > 0 && events[len(events)-1] == ev && ev == "writeData" {
				return
			}
			events = append(events, ev)
		}
		db.writeAtFn = func(b []byte, off int64) (int, error) {
			if off == 0 {
				record("writeMeta")
			} else {
				record("writeData")
			}
			return db.file.WriteAt(b, off)
		}
		db.fsyncFn = func(f *os.File) error {
			record("fsync")
			return f.Sync()
		}

		if err := db.Set([]byte("order-key"), []byte("order-val")); err != nil {
			return "", err
		}
		want := []string{"writeData", "fsync", "writeMeta", "fsync"}
		if !slices.Equal(events, want) {
			return testkit.MustJSON(events), fmt.Errorf("thứ tự ghi đĩa sai: nhận %v, bắt buộc %v", events, want)
		}
		return testkit.MustJSON(events), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-corrupt-sig-and-revert",
		Name:            "Từ chối chữ ký DB_SIG hỏng và khôi phục bộ nhớ qua updateOrRevert khi ghi lỗi",
		Kind:            "edge",
		InputDisplay:    "file chứa BAD_SIG + tiêm lỗi IO ở writeAtFn",
		ExpectedDisplay: "Open trả lỗi với chữ ký sai; dữ liệu cũ nguyên vẹn sau lỗi IO",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		dir := t.TempDir()
		badPath := filepath.Join(dir, "corrupt.db")
		badBuf := make([]byte, BTREE_PAGE_SIZE)
		copy(badBuf, []byte("NotAValidSignature"))
		if err := os.WriteFile(badPath, badBuf, 0o644); err != nil {
			return "", err
		}
		badDB := &KV{Path: badPath}
		if err := badDB.Open(); err == nil {
			_ = badDB.Close()
			return "", fmt.Errorf("Open phải từ chối tệp có DB_SIG sai")
		}

		// Kiểm tra updateOrRevert khi writeAtFn trả lỗi
		p := filepath.Join(dir, "revert.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		if err := db.Set([]byte("stable"), []byte("v1")); err != nil {
			return "", err
		}
		db.writeAtFn = func([]byte, int64) (int, error) {
			return 0, errors.New("giả lập lỗi ổ đĩa")
		}
		if err := db.Set([]byte("stable"), []byte("v2-broken")); err == nil {
			return "", fmt.Errorf("Set phải trả lỗi khi writeAtFn thất bại")
		}
		got, ok := db.Get([]byte("stable"))
		if !ok || string(got) != "v1" {
			return string(got), fmt.Errorf("updateOrRevert không khôi phục giá trị cũ v1, nhận %q", got)
		}
		// Hết lỗi IO: lần ghi kế tiếp phải tự phục hồi thành công
		db.writeAtFn = nil
		if err := db.Set([]byte("stable"), []byte("v3-recovered")); err != nil {
			return "", fmt.Errorf("lần ghi sau khi hết lỗi IO thất bại: %w", err)
		}
		got2, ok := db.Get([]byte("stable"))
		if !ok || string(got2) != "v3-recovered" {
			return string(got2), fmt.Errorf("giá trị sau phục hồi sai: %q", got2)
		}
		return "corrupt_rejected=true, revert_ok=true", nil
	})
}
