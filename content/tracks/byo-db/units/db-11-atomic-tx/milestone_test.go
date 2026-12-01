//go:build ignore

package byodb

import (
	"fmt"
	"path/filepath"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-kvtx-commit-and-abort",
		Name:            "KVTX Commit bền vững và Abort khôi phục trọn vẹn không rò rỉ cập nhật",
		Kind:            "sample",
		InputDisplay:    "TX1 Commit(a=1,b=2) -> TX2 Update(a=99)+Del(b) rồi Abort -> TX3 đọc lại",
		ExpectedDisplay: "a=1, b=2 nguyên vẹn và defer Abort sau Commit không hủy dữ liệu",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "tx.db")
		kv := &KV{Path: p}
		if err := kv.Open(); err != nil {
			return "", err
		}
		defer kv.Close()

		var tx1 KVTX
		kv.Begin(&tx1)
		tx1.Update(&UpdateReq{Key: []byte("a"), Val: []byte("1"), Mode: MODE_UPSERT})
		tx1.Update(&UpdateReq{Key: []byte("b"), Val: []byte("2"), Mode: MODE_UPSERT})
		if err := kv.Commit(&tx1); err != nil {
			return "", err
		}
		// Gọi Abort lại sau Commit phải là no-op an toàn
		kv.Abort(&tx1)

		var tx2 KVTX
		kv.Begin(&tx2)
		tx2.Update(&UpdateReq{Key: []byte("a"), Val: []byte("99"), Mode: MODE_UPSERT})
		dreq := DeleteReq{Key: []byte("b")}
		if !tx2.Del(&dreq) || string(dreq.Old) != "2" {
			return "", fmt.Errorf("DeleteReq phải trả Old=2, nhận %q", dreq.Old)
		}
		kv.Abort(&tx2)

		var tx3 KVTX
		kv.Begin(&tx3)
		defer kv.Abort(&tx3)
		va, okA := tx3.Get([]byte("a"))
		vb, okB := tx3.Get([]byte("b"))
		if !okA || string(va) != "1" || !okB || string(vb) != "2" {
			return "", fmt.Errorf("sau Abort dữ liệu bị lệch: a=(%q,%v) b=(%q,%v)", va, okA, vb, okB)
		}
		return "commit_ok=true, abort_rollback_ok=true", nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "dbtx-atomic-transfer-and-index-rollback",
		Name:            "DBTX chuyển khoản đa hàng & rollback TableNew + Secondary Index hoàn hảo",
		Kind:            "hidden",
		InputDisplay:    "chuyển 300 giữa 2 tài khoản (Commit) + giao dịch hỏng (Abort) + TableNew (Abort)",
		ExpectedDisplay: "tổng số dư bảo toàn, chỉ mục phụ khớp 100%, bảng bị Abort không tồn tại",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "bank.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		// TX tạo bảng và gieo 2 tài khoản
		var txInit DBTX
		db.Begin(&txInit)
		tdef := &TableDef{
			Name:    "accounts",
			Types:   []uint32{TYPE_BYTES, TYPE_INT64, TYPE_BYTES},
			Cols:    []string{"id", "balance", "tier"},
			Indexes: [][]string{{"id"}, {"tier"}},
		}
		if err := txInit.TableNew(tdef); err != nil {
			db.Abort(&txInit)
			return "", err
		}
		a1 := Record{}
		a1.AddStr("id", []byte("acc-1")).AddInt64("balance", 1000).AddStr("tier", []byte("gold"))
		a2 := Record{}
		a2.AddStr("id", []byte("acc-2")).AddInt64("balance", 500).AddStr("tier", []byte("silver"))
		if _, err := txInit.Insert("accounts", a1); err != nil {
			db.Abort(&txInit)
			return "", err
		}
		if _, err := txInit.Insert("accounts", a2); err != nil {
			db.Abort(&txInit)
			return "", err
		}
		if err := db.Commit(&txInit); err != nil {
			return "", err
		}

		// TX chuyển 300 từ acc-1 sang acc-2 + đổi tier của acc-2 sang gold, rồi Commit
		var txMove DBTX
		db.Begin(&txMove)
		a1.Vals[1].I64 = 700
		a2.Vals[1].I64 = 800
		a2.Vals[2].Str = []byte("gold")
		if _, err := txMove.Update("accounts", a1); err != nil {
			db.Abort(&txMove)
			return "", err
		}
		if _, err := txMove.Update("accounts", a2); err != nil {
			db.Abort(&txMove)
			return "", err
		}
		if err := db.Commit(&txMove); err != nil {
			return "", err
		}

		// TX bị Abort giữa chừng: xóa acc-1, sửa acc-2, tạo bảng ghost -> Abort!
		var txBad DBTX
		db.Begin(&txBad)
		if _, err := txBad.Delete("accounts", *(&Record{}).AddStr("id", []byte("acc-1"))); err != nil {
			db.Abort(&txBad)
			return "", err
		}
		if err := txBad.TableNew(&TableDef{
			Name:    "ghost",
			Types:   []uint32{TYPE_INT64},
			Cols:    []string{"id"},
			Indexes: [][]string{{"id"}},
		}); err != nil {
			db.Abort(&txBad)
			return "", err
		}
		db.Abort(&txBad)

		// Kiểm tra lại trong TX đọc mới
		var txCheck DBTX
		db.Begin(&txCheck)
		defer db.Abort(&txCheck)
		if _, err := txCheck.Get("ghost", (&Record{}).AddInt64("id", 1)); err == nil {
			return "", fmt.Errorf("bảng ghost đã Abort vẫn tồn tại")
		}
		sc := Scanner{
			Cmp1: CMP_GE,
			Cmp2: CMP_LE,
			Key1: *(&Record{}).AddStr("tier", []byte("gold")),
			Key2: *(&Record{}).AddStr("tier", []byte("gold")),
		}
		if err := txCheck.Scan("accounts", &sc); err != nil {
			return "", err
		}
		total := int64(0)
		cnt := 0
		for ; sc.Valid(); sc.Next() {
			var r Record
			sc.Deref(&r)
			total += r.Get("balance").I64
			cnt++
		}
		if cnt != 2 || total != 1500 {
			return fmt.Sprintf("cnt=%d,total=%d", cnt, total),
				fmt.Errorf("kỳ vọng 2 tài khoản gold tổng 1500, nhận cnt=%d total=%d", cnt, total)
		}
		return fmt.Sprintf("gold_accounts=%d, total_balance=%d", cnt, total), nil
	})
}
