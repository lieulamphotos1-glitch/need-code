//go:build ignore

package byodb

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-ryow-combined-iter",
		Name:            "Read-Your-Own-Writes: tx.Get và CombinedIter (xuôi/ngược) gộp pending lên snapshot",
		Kind:            "sample",
		InputDisplay:    "snapshot={a:1,b:2,c:3,d:4}; pending={b:DEL,c:30,c2:35,e:5}",
		ExpectedDisplay: "xuôi=[a:1,c:30,c2:35,d:4,e:5]; ngược=[e:5,d:4,c2:35,c:30,a:1]",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "ryow.db")
		kv := &KV{Path: p}
		if err := kv.Open(); err != nil {
			return "", err
		}
		defer kv.Close()

		var tx0 KVTX
		kv.Begin(&tx0)
		for _, pair := range [][2]string{{"a", "1"}, {"b", "2"}, {"c", "3"}, {"d", "4"}} {
			tx0.Update(&UpdateReq{Key: []byte(pair[0]), Val: []byte(pair[1]), Mode: MODE_UPSERT})
		}
		if err := kv.Commit(&tx0); err != nil {
			return "", err
		}

		var tx1 KVTX
		kv.Begin(&tx1)
		defer kv.Abort(&tx1)
		tx1.Del(&DeleteReq{Key: []byte("b")})
		tx1.Update(&UpdateReq{Key: []byte("c"), Val: []byte("30"), Mode: MODE_UPSERT})
		tx1.Update(&UpdateReq{Key: []byte("c2"), Val: []byte("35"), Mode: MODE_UPSERT})
		tx1.Update(&UpdateReq{Key: []byte("e"), Val: []byte("5"), Mode: MODE_UPSERT})

		if _, ok := tx1.Get([]byte("b")); ok {
			return "", fmt.Errorf("tx1.Get(b) phải trả false sau khi xóa trong pending")
		}
		if v, ok := tx1.Get([]byte("c")); !ok || string(v) != "30" {
			return string(v), fmt.Errorf("tx1.Get(c) = (%q,%v), kỳ vọng 30", v, ok)
		}

		var fwd []string
		for it := tx1.Seek([]byte("a"), CMP_GE); it.Valid(); it.Next() {
			k, v := it.Deref()
			fwd = append(fwd, string(k)+":"+string(v))
		}
		wantFwd := []string{"a:1", "c:30", "c2:35", "d:4", "e:5"}
		if !slices.Equal(fwd, wantFwd) {
			return fmt.Sprintf("%v", fwd), fmt.Errorf("CombinedIter xuôi sai: nhận %v, kỳ vọng %v", fwd, wantFwd)
		}

		var rev []string
		for it := tx1.Seek([]byte("z"), CMP_LE); it.Valid(); it.Prev() {
			k, v := it.Deref()
			rev = append(rev, string(k)+":"+string(v))
		}
		wantRev := slices.Clone(wantFwd)
		slices.Reverse(wantRev)
		if !slices.Equal(rev, wantRev) {
			return fmt.Sprintf("%v", rev), fmt.Errorf("CombinedIter ngược sai: nhận %v, kỳ vọng %v", rev, wantRev)
		}
		return fmt.Sprintf("fwd=%v", fwd), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "mvcc-snapshot-freelist-16b-deferral",
		Name:            "Snapshot Isolation + FreeList 16B: giữ nguyên giá trị v1 qua 80 commit rồi thu hồi sau khi R1 đóng",
		Kind:            "hidden",
		InputDisplay:    "R1 giữ snapshot v2 (20 khóa x 1.2KB) trong khi writer commit 80 đợt sửa/xóa, rồi R1 thoát",
		ExpectedDisplay: "R1 đọc đúng 100% giá trị v1, headSeq giữ 0 khi R1 mở và tăng > 0 sau khi R1 thoát",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "snap.db")
		kv := &KV{Path: p}
		if err := kv.Open(); err != nil {
			return "", err
		}
		defer kv.Close()

		// Gieo tập dữ liệu ban đầu trong đúng 1 TX để FreeList khởi đầu sạch (tailSeq == 0)
		var txSeed KVTX
		kv.Begin(&txSeed)
		v1Vals := make(map[string][]byte, 20)
		for i := 0; i < 20; i++ {
			k := fmt.Sprintf("snap-%02d", i)
			v := bytes.Repeat([]byte{'A' + byte(i%26)}, 1200)
			v1Vals[k] = v
			txSeed.Update(&UpdateReq{Key: []byte(k), Val: v, Mode: MODE_UPSERT})
		}
		if err := kv.Commit(&txSeed); err != nil {
			return "", err
		}
		// Ghi lại tailSeq ngay trước khi R1 mở: các trang trung gian sinh ra trước v2 (<= tailSeqAtR1Begin)
		// không thuộc snapshot R1 nên hợp lệ để tái sử dụng; mọi trang giải phóng sau đó (> tailSeqAtR1Begin) PHẢI bị hoãn.
		kv.mutex.Lock()
		tailSeqAtR1Begin := kv.free.tailSeq
		kv.mutex.Unlock()

		// R1 mở snapshot tại phiên bản v2
		var r1 KVTX
		kv.Begin(&r1)

		// Writer commit 80 đợt sửa & xóa đè toàn bộ 20 khóa nhiều lần
		for round := 0; round < 80; round++ {
			var w KVTX
			kv.Begin(&w)
			idx := round % 20
			k := fmt.Sprintf("snap-%02d", idx)
			if round%4 == 3 {
				w.Del(&DeleteReq{Key: []byte(k)})
			} else {
				w.Update(&UpdateReq{
					Key:  []byte(k),
					Val:  bytes.Repeat([]byte{'0' + byte(round%10)}, 1200),
					Mode: MODE_UPSERT,
				})
			}
			if err := kv.Commit(&w); err != nil {
				kv.Abort(&r1)
				return "", fmt.Errorf("writer vòng %d thất bại: %w", round, err)
			}
		}

		// Trong lúc R1 còn mở, tuyệt đối không được vượt qua tailSeqAtR1Begin (không tái sử dụng trang ver > r1.version)
		kv.mutex.Lock()
		headSeqWhileOpen := kv.free.headSeq
		kv.mutex.Unlock()
		if headSeqWhileOpen > tailSeqAtR1Begin {
			kv.Abort(&r1)
			return fmt.Sprintf("headSeq=%d > preR1=%d", headSeqWhileOpen, tailSeqAtR1Begin),
				fmt.Errorf("FreeList đã thu hồi sớm trang sau snapshot R1 (%d > %d)", headSeqWhileOpen, tailSeqAtR1Begin)
		}

		// Xác minh từng byte giá trị R1 đọc được vẫn nguyên vẹn như thời điểm v2
		for k, want := range v1Vals {
			got, ok := r1.Get([]byte(k))
			if !ok || !bytes.Equal(got, want) {
				kv.Abort(&r1)
				return "", fmt.Errorf("snapshot R1 bị hỏng dữ liệu ở khóa %s (ok=%v)", k, ok)
			}
		}
		kv.Abort(&r1)

		// Sau khi R1 đóng, các commit tiếp theo phải thu hồi được các trang đã hoãn (> tailSeqAtR1Begin)
		for i := 0; i < 6; i++ {
			var w KVTX
			kv.Begin(&w)
			w.Update(&UpdateReq{
				Key:  []byte(fmt.Sprintf("reclaim-%d", i)),
				Val:  bytes.Repeat([]byte("R"), 1200),
				Mode: MODE_UPSERT,
			})
			if err := kv.Commit(&w); err != nil {
				return "", err
			}
		}
		kv.mutex.Lock()
		headSeqAfter := kv.free.headSeq
		tailSeqAfter := kv.free.tailSeq
		kv.mutex.Unlock()
		if headSeqAfter <= tailSeqAtR1Begin {
			return fmt.Sprintf("headSeq=%d, preR1=%d, tailSeq=%d", headSeqAfter, tailSeqAtR1Begin, tailSeqAfter),
				fmt.Errorf("FreeList không thu hồi trang hoãn sau khi R1 đã thoát (%d <= %d)", headSeqAfter, tailSeqAtR1Begin)
		}
		return fmt.Sprintf("v1_intact=20/20, headSeq_open=%d<=%d, headSeq_after=%d", headSeqWhileOpen, tailSeqAtR1Begin, headSeqAfter), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "occ-conflict-and-disjoint-writers",
		Name:            "OCC trả ErrTxConflict khi miền đọc-ghi chồng lấn và cho phép 2 writer rời nhau cùng commit",
		Kind:            "hidden",
		InputDisplay:    "W1/W2 cùng đọc-ghi k1 -> W2 ErrTxConflict; W3(p1) & W4(q1) cùng commit",
		ExpectedDisplay: "W1=nil, W2=ErrTxConflict, W3=nil, W4=nil",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "occ.db")
		kv := &KV{Path: p}
		if err := kv.Open(); err != nil {
			return "", err
		}
		defer kv.Close()

		var seed KVTX
		kv.Begin(&seed)
		seed.Update(&UpdateReq{Key: []byte("k1"), Val: []byte("10"), Mode: MODE_UPSERT})
		seed.Update(&UpdateReq{Key: []byte("p1"), Val: []byte("1"), Mode: MODE_UPSERT})
		seed.Update(&UpdateReq{Key: []byte("q1"), Val: []byte("2"), Mode: MODE_UPSERT})
		if err := kv.Commit(&seed); err != nil {
			return "", err
		}

		var w1, w2 KVTX
		kv.Begin(&w1)
		kv.Begin(&w2)
		_, _ = w1.Get([]byte("k1"))
		_, _ = w2.Get([]byte("k1"))
		w1.Update(&UpdateReq{Key: []byte("k1"), Val: []byte("11"), Mode: MODE_UPSERT})
		w2.Update(&UpdateReq{Key: []byte("k1"), Val: []byte("12"), Mode: MODE_UPSERT})

		if err := kv.Commit(&w1); err != nil {
			kv.Abort(&w2)
			return "", fmt.Errorf("W1 phải commit thành công, nhận lỗi: %w", err)
		}
		err2 := kv.Commit(&w2)
		if !errors.Is(err2, ErrTxConflict) {
			return fmt.Sprintf("err2=%v", err2), fmt.Errorf("W2 phải trả ErrTxConflict, nhận %v", err2)
		}

		// Hai writer thao tác trên khóa rời nhau hoàn toàn phải cùng commit thành công
		var w3, w4 KVTX
		kv.Begin(&w3)
		kv.Begin(&w4)
		_, _ = w3.Get([]byte("p1"))
		_, _ = w4.Get([]byte("q1"))
		w3.Update(&UpdateReq{Key: []byte("p1"), Val: []byte("100"), Mode: MODE_UPSERT})
		w4.Update(&UpdateReq{Key: []byte("q1"), Val: []byte("200"), Mode: MODE_UPSERT})
		if err := kv.Commit(&w3); err != nil {
			kv.Abort(&w4)
			return "", fmt.Errorf("W3 rời khóa thất bại: %w", err)
		}
		if err := kv.Commit(&w4); err != nil {
			return "", fmt.Errorf("W4 rời khóa phải commit không xung đột, nhận: %w", err)
		}
		return "conflict_detected=true, disjoint_both_ok=true", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "concurrent-race-6r-4w-balance-conservation",
		Name:            "Stress đồng thời dưới -race: 6 reader + 4 writer chuyển khoản bảo toàn tổng số dư",
		Kind:            "hidden",
		InputDisplay:    "10 tài khoản x 1,000 (tổng 10,000); 6 reader liên tục + 4 writer x 25 giao dịch retry OCC",
		ExpectedDisplay: "0 data race, 0 lần reader thấy tổng != 10,000, tổng cuối cùng == 10,000",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "stress.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		const numAccounts = 10
		const initBal = int64(1000)
		const expectedTotal = int64(numAccounts) * initBal

		var initTx DBTX
		db.Begin(&initTx)
		if err := initTx.TableNew(&TableDef{
			Name:    "ledger",
			Types:   []uint32{TYPE_INT64, TYPE_INT64},
			Cols:    []string{"id", "bal"},
			Indexes: [][]string{{"id"}},
		}); err != nil {
			db.Abort(&initTx)
			return "", err
		}
		for i := int64(0); i < numAccounts; i++ {
			r := Record{}
			r.AddInt64("id", i).AddInt64("bal", initBal)
			if _, err := initTx.Insert("ledger", r); err != nil {
				db.Abort(&initTx)
				return "", err
			}
		}
		if err := db.Commit(&initTx); err != nil {
			return "", err
		}

		var stopReaders atomic.Bool
		var readerChecks atomic.Int64
		var conflicts atomic.Int64
		var commits atomic.Int64
		var firstErrMu sync.Mutex
		var firstErr error
		setErr := func(err error) {
			firstErrMu.Lock()
			if firstErr == nil {
				firstErr = err
			}
			firstErrMu.Unlock()
		}

		var readerWG sync.WaitGroup
		for r := 0; r < 6; r++ {
			readerWG.Add(1)
			go func() {
				defer readerWG.Done()
				for !stopReaders.Load() {
					var tx DBTX
					db.Begin(&tx)
					sc := Scanner{
						Cmp1: CMP_GE,
						Cmp2: CMP_LE,
						Key1: *(&Record{}).AddInt64("id", 0),
						Key2: *(&Record{}).AddInt64("id", numAccounts-1),
					}
					if err := tx.Scan("ledger", &sc); err != nil {
						db.Abort(&tx)
						setErr(err)
						return
					}
					sum := int64(0)
					cnt := 0
					for ; sc.Valid(); sc.Next() {
						var rec Record
						sc.Deref(&rec)
						sum += rec.Get("bal").I64
						cnt++
					}
					db.Abort(&tx)
					if cnt != numAccounts || sum != expectedTotal {
						setErr(fmt.Errorf("reader thấy snapshot vi phạm bảo toàn: cnt=%d sum=%d != %d", cnt, sum, expectedTotal))
						return
					}
					readerChecks.Add(1)
				}
			}()
		}

		var writerWG sync.WaitGroup
		for w := 0; w < 4; w++ {
			writerWG.Add(1)
			go func(wid uint64) {
				defer writerWG.Done()
				rng := rand.New(rand.NewPCG(20261201, wid+100))
				for step := 0; step < 25; step++ {
					from := int64(rng.IntN(numAccounts))
					to := int64(rng.IntN(numAccounts - 1))
					if to >= from {
						to++
					}
					amount := int64(1 + rng.IntN(50))

					for {
						var tx DBTX
						db.Begin(&tx)
						rFrom := (&Record{}).AddInt64("id", from)
						rTo := (&Record{}).AddInt64("id", to)
						ok1, err1 := tx.Get("ledger", rFrom)
						ok2, err2 := tx.Get("ledger", rTo)
						if err1 != nil || err2 != nil || !ok1 || !ok2 {
							db.Abort(&tx)
							setErr(fmt.Errorf("đọc tài khoản lỗi: %v %v", err1, err2))
							return
						}
						rFrom.Vals[1].I64 -= amount
						rTo.Vals[1].I64 += amount
						if _, err := tx.Update("ledger", *rFrom); err != nil {
							db.Abort(&tx)
							setErr(err)
							return
						}
						if _, err := tx.Update("ledger", *rTo); err != nil {
							db.Abort(&tx)
							setErr(err)
							return
						}
						err := db.Commit(&tx)
						if err == nil {
							commits.Add(1)
							break
						}
						if errors.Is(err, ErrTxConflict) {
							conflicts.Add(1)
							continue
						}
						setErr(fmt.Errorf("commit lỗi bất thường: %w", err))
						return
					}
				}
			}(uint64(w))
		}

		writerWG.Wait()
		stopReaders.Store(true)
		readerWG.Wait()

		if firstErr != nil {
			return "", firstErr
		}

		// Kiểm tra tổng số dư sau khi mọi writer hoàn tất
		var finalTx DBTX
		db.Begin(&finalTx)
		defer db.Abort(&finalTx)
		total := int64(0)
		for i := int64(0); i < numAccounts; i++ {
			r := (&Record{}).AddInt64("id", i)
			if ok, err := finalTx.Get("ledger", r); err != nil || !ok {
				return "", fmt.Errorf("đọc kiểm cuối lỗi: ok=%v err=%v", ok, err)
			}
			total += r.Get("bal").I64
		}
		if total != expectedTotal {
			return fmt.Sprintf("total=%d", total), fmt.Errorf("tổng cuối sai: %d != %d", total, expectedTotal)
		}
		return fmt.Sprintf("commits=%d, conflicts=%d, reader_checks=%d, total=%d",
			commits.Load(), conflicts.Load(), readerChecks.Load(), total), nil
	})
}
