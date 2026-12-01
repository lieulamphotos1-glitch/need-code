//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"needcode/content/testkit"
	"needcode/content/trace"
)

func collectBTreePages(tree *BTree) map[uint64]bool {
	res := make(map[uint64]bool)
	if tree.root == 0 {
		return res
	}
	var walk func(ptr uint64)
	walk = func(ptr uint64) {
		if res[ptr] {
			return
		}
		res[ptr] = true
		node := BNode(tree.get(ptr))
		if node.btype() == BNODE_NODE {
			for i := uint16(0); i < node.nkeys(); i++ {
				walk(node.getPtr(i))
			}
		}
	}
	walk(tree.root)
	return res
}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-freelist-reopen",
		Name:            "Tái sử dụng trang qua FreeList và phục hồi trạng thái Meta Page 64B sau reopen",
		Kind:            "sample",
		InputDisplay:    "ghi 15 khóa -> xóa 10 khóa -> ghi tiếp 10 khóa -> Close -> Open",
		ExpectedDisplay: "tất cả khóa đọc đúng và headSeq > 0 (đã tái sử dụng trang)",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "fl-sample.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		payload := bytes.Repeat([]byte("A"), 1200)
		for i := 0; i < 15; i++ {
			if err := db.Set([]byte(fmt.Sprintf("k-%02d", i)), payload); err != nil {
				_ = db.Close()
				return "", err
			}
		}
		for i := 0; i < 10; i++ {
			if ok, err := db.Del([]byte(fmt.Sprintf("k-%02d", i))); err != nil || !ok {
				_ = db.Close()
				return "", fmt.Errorf("Del(%d) thất bại: ok=%v err=%v", i, ok, err)
			}
		}
		for i := 15; i < 25; i++ {
			if err := db.Set([]byte(fmt.Sprintf("k-%02d", i)), payload); err != nil {
				_ = db.Close()
				return "", err
			}
		}
		headSeq := db.free.headSeq
		trace.BTree("B+Tree sau chu kỳ thu hồi & tái sử dụng trang", db.tree.root, db.tree.get)
		if err := db.Close(); err != nil {
			return "", err
		}
		if headSeq == 0 {
			return "headSeq=0", fmt.Errorf("headSeq vẫn bằng 0: chưa tái sử dụng trang nào từ FreeList")
		}

		db2 := &KV{Path: p}
		if err := db2.Open(); err != nil {
			return "", err
		}
		defer db2.Close()
		for i := 10; i < 25; i++ {
			got, ok := db2.Get([]byte(fmt.Sprintf("k-%02d", i)))
			if !ok || !bytes.Equal(got, payload) {
				return "", fmt.Errorf("khóa k-%02d sai sau reopen", i)
			}
		}
		return fmt.Sprintf("headSeq=%d, tailSeq=%d, flushed=%d", db2.free.headSeq, db2.free.tailSeq, db2.page.flushed), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "freelist-6x25-file-size-stabilizes",
		Name:            "6 vòng x 25 khóa (~300 commit) chứng minh kích thước file hội tụ nhờ tái sử dụng trang",
		Kind:            "hidden",
		InputDisplay:    "6 chu kỳ (Set 25 khóa x 1.5KB + Del 25 khóa)",
		ExpectedDisplay: "số trang flushed ổn định từ vòng 3..6 (không phình tuyến tính)",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "fl-churn.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		var pagesPerRound [6]uint64
		for round := 0; round < 6; round++ {
			val := bytes.Repeat([]byte{'a' + byte(round)}, 1500)
			for i := 0; i < 25; i++ {
				k := fmt.Sprintf("r%d-k%02d", round, i)
				if err := db.Set([]byte(k), val); err != nil {
					return "", fmt.Errorf("round %d Set(%s): %w", round, k, err)
				}
			}
			for i := 0; i < 25; i++ {
				k := fmt.Sprintf("r%d-k%02d", round, i)
				if ok, err := db.Del([]byte(k)); err != nil || !ok {
					return "", fmt.Errorf("round %d Del(%s): ok=%v err=%v", round, k, ok, err)
				}
			}
			pagesPerRound[round] = db.page.flushed
		}

		// Ghi 5 khóa cuối để kiểm tra reopen sạch
		for i := 0; i < 5; i++ {
			if err := db.Set([]byte(fmt.Sprintf("final-%d", i)), []byte("ok")); err != nil {
				return "", err
			}
		}
		trace.BTree("B+Tree sau 6 vòng churn 300 commit", db.tree.root, db.tree.get)

		// Nếu không có FreeList, 300 commit sẽ tốn hàng trăm trang tăng tuyến tính;
		// với FreeList, số trang giữa vòng 2 và vòng 5 tăng không đáng kể (<= 8 trang).
		growth := int64(pagesPerRound[5]) - int64(pagesPerRound[2])
		if growth > 8 || pagesPerRound[5] > 120 {
			return fmt.Sprintf("rounds=%v", pagesPerRound),
				fmt.Errorf("file vẫn phình to sau vòng 3 (rounds=%v, growth=%d): FreeList chưa tái sử dụng hiệu quả", pagesPerRound, growth)
		}
		return fmt.Sprintf("rounds=%v, headSeq=%d", pagesPerRound, db.free.headSeq), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "cow-setmaxseq-no-btree-page-overwrite",
		Name:            "Hook onPageWrite chứng minh 0 trang B+Tree thuộc root cũ bị ghi đè trước khi đổi Meta Page",
		Kind:            "hidden",
		InputDisplay:    "30 thao tác Set/Del xen kẽ theo dõi onPageWrite so với tập trang B+Tree của prevRoot",
		ExpectedDisplay: "overwrites_on_prev_btree_pages == 0 (loại trừ nút LNode của FreeList)",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "fl-cow.db")
		db := &KV{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		// Gieo trước 20 khóa để có cây nhiều trang và FreeList có sẵn trang tái chế
		val := bytes.Repeat([]byte("Z"), 900)
		for i := 0; i < 20; i++ {
			if err := db.Set([]byte(fmt.Sprintf("seed-%02d", i)), val); err != nil {
				return "", err
			}
		}
		for i := 0; i < 10; i++ {
			if _, err := db.Del([]byte(fmt.Sprintf("seed-%02d", i))); err != nil {
				return "", err
			}
		}

		var prevBTreePages map[uint64]bool
		var violations []uint64
		db.onPageWrite = func(ptr uint64) {
			// Chỉ cấm ghi đè các trang thuộc cây B+Tree của prevRoot;
			// trang LNode của FreeList nằm ngoài tập prevBTreePages và hợp lệ khi cập nhật in-place.
			if prevBTreePages[ptr] {
				violations = append(violations, ptr)
			}
		}

		for i := 0; i < 30; i++ {
			prevBTreePages = collectBTreePages(&db.tree)
			k := fmt.Sprintf("seed-%02d", 10+(i%10))
			if i%3 == 0 {
				if _, err := db.Del([]byte(k)); err != nil {
					return "", err
				}
			} else {
				if err := db.Set([]byte(k), bytes.Repeat([]byte{'0' + byte(i%10)}, 900)); err != nil {
					return "", err
				}
			}
		}

		if len(violations) > 0 {
			return fmt.Sprintf("violations=%v", violations),
				fmt.Errorf("vi phạm Copy-on-Write: đã ghi đè trang B+Tree %v thuộc root cũ trước khi cập nhật Meta Page", violations)
		}
		return fmt.Sprintf("checked_commits=30, btree_overwrites=0, headSeq=%d", db.free.headSeq), nil
	})
}
