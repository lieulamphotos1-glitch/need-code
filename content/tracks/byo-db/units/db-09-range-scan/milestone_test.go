//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-order-preserving-codec",
		Name:            "Mã hóa bảo toàn thứ tự cho int64 cực trị và chuỗi chứa byte 0x00 / 0x01",
		Kind:            "sample",
		InputDisplay:    "int64: [MinInt64..-1..0..1..MaxInt64]; str: [a, a\\x00, a\\x00b, a\\x01, b]",
		ExpectedDisplay: "bytes.Compare tăng ngặt và decodeValues khôi phục chính xác 100%",
	}, func() (string, error) {
		ints := []int64{math.MinInt64, -100, -1, 0, 1, 100, math.MaxInt64}
		var prev []byte
		for _, x := range ints {
			enc := encodeValues(nil, []Value{{Type: TYPE_INT64, I64: x}})
			if prev != nil && bytes.Compare(prev, enc) >= 0 {
				return "", fmt.Errorf("thứ tự byte int64 sai tại %d", x)
			}
			dec := []Value{{Type: TYPE_INT64}}
			decodeValues(enc, dec)
			if dec[0].I64 != x {
				return "", fmt.Errorf("decode int64(%d) ra %d", x, dec[0].I64)
			}
			prev = enc
		}

		strs := []string{"a", "a\x00", "a\x00b", "a\x01", "b"}
		prev = nil
		for _, s := range strs {
			enc := encodeValues(nil, []Value{{Type: TYPE_BYTES, Str: []byte(s)}})
			if prev != nil && bytes.Compare(prev, enc) >= 0 {
				return "", fmt.Errorf("thứ tự byte chuỗi sai tại %q", s)
			}
			dec := []Value{{Type: TYPE_BYTES}}
			decodeValues(enc, dec)
			if string(dec[0].Str) != s {
				return "", fmt.Errorf("decode chuỗi %q ra %q", s, string(dec[0].Str))
			}
			prev = enc
		}
		return "int64_7_ok=true, str_5_ok=true", nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "biter-multipage-forward-backward",
		Name:            "BIter duyệt xuôi (Next) và duyệt ngược (Prev) xuyên qua nhiều trang lá B+Tree",
		Kind:            "hidden",
		InputDisplay:    "220 khóa dài 60B (cây nhiều tầng) -> Seek(CMP_GE/GT/LE/LT)",
		ExpectedDisplay: "đủ 220 khóa theo chiều tăng và chiều giảm khớp chính xác",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "iter.db")
		kv := &KV{Path: p}
		if err := kv.Open(); err != nil {
			return "", err
		}
		defer kv.Close()

		wantAsc := make([]string, 220)
		payload := bytes.Repeat([]byte("V"), 60)
		for i := 0; i < 220; i++ {
			k := fmt.Sprintf("key-%04d", i)
			wantAsc[i] = k
			if err := kv.Set([]byte(k), payload); err != nil {
				return "", err
			}
		}

		var gotAsc []string
		for it := kv.tree.Seek([]byte("key-0000"), CMP_GE); it.Valid(); it.Next() {
			k, _ := it.Deref()
			gotAsc = append(gotAsc, string(k))
		}
		if !slices.Equal(gotAsc, wantAsc) {
			return fmt.Sprintf("asc=%d", len(gotAsc)), fmt.Errorf("duyệt xuôi sai: nhận %d/%d khóa", len(gotAsc), len(wantAsc))
		}

		var gotDesc []string
		for it := kv.tree.Seek([]byte("key-9999"), CMP_LE); it.Valid(); it.Prev() {
			k, _ := it.Deref()
			gotDesc = append(gotDesc, string(k))
		}
		wantDesc := slices.Clone(wantAsc)
		slices.Reverse(wantDesc)
		if !slices.Equal(gotDesc, wantDesc) {
			return fmt.Sprintf("desc=%d", len(gotDesc)), fmt.Errorf("duyệt ngược sai: nhận %d/%d khóa", len(gotDesc), len(wantDesc))
		}

		// Kiểm tra biên chặt CMP_GT và CMP_LT
		itGT := kv.tree.Seek([]byte("key-0050"), CMP_GT)
		if !itGT.Valid() {
			return "", fmt.Errorf("Seek(key-0050, CMP_GT) phải hợp lệ")
		}
		if k, _ := itGT.Deref(); string(k) != "key-0051" {
			return string(k), fmt.Errorf("CMP_GT kỳ vọng key-0051, nhận %q", k)
		}
		itLT := kv.tree.Seek([]byte("key-0050"), CMP_LT)
		if !itLT.Valid() {
			return "", fmt.Errorf("Seek(key-0050, CMP_LT) phải hợp lệ")
		}
		if k, _ := itLT.Deref(); string(k) != "key-0049" {
			return string(k), fmt.Errorf("CMP_LT kỳ vọng key-0049, nhận %q", k)
		}
		return fmt.Sprintf("asc=%d, desc=%d", len(gotAsc), len(gotDesc)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "db-scan-signed-int64-range",
		Name:            "DB.Scan quét khoảng số nguyên âm/dương theo cả hai chiều xuôi và ngược",
		Kind:            "hidden",
		InputDisplay:    "chèn id = [-100, -10, -1, 0, 1, 10, 100]; Scan [-10, 10) xuôi và (10, -10] ngược",
		ExpectedDisplay: "xuôi: [-10, -1, 0, 1]; ngược: [1, 0, -1, -10]",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "scan.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		tdef := &TableDef{
			Name:  "scores",
			Types: []uint32{TYPE_INT64, TYPE_BYTES},
			Cols:  []string{"id", "label"},
			PKeys: 1,
		}
		if err := db.TableNew(tdef); err != nil {
			return "", err
		}
		for _, id := range []int64{100, -100, 0, -1, 1, 10, -10} {
			r := Record{}
			r.AddInt64("id", id).AddStr("label", []byte(fmt.Sprintf("L%d", id)))
			if _, err := db.Insert("scores", r); err != nil {
				return "", err
			}
		}

		scFwd := Scanner{
			Cmp1: CMP_GE,
			Cmp2: CMP_LT,
			Key1: *(&Record{}).AddInt64("id", -10),
			Key2: *(&Record{}).AddInt64("id", 10),
		}
		if err := db.Scan("scores", &scFwd); err != nil {
			return "", err
		}
		var fwd []int64
		for ; scFwd.Valid(); scFwd.Next() {
			var r Record
			scFwd.Deref(&r)
			fwd = append(fwd, r.Get("id").I64)
		}
		wantFwd := []int64{-10, -1, 0, 1}
		if !slices.Equal(fwd, wantFwd) {
			return fmt.Sprintf("%v", fwd), fmt.Errorf("quét xuôi sai: nhận %v, kỳ vọng %v", fwd, wantFwd)
		}

		scRev := Scanner{
			Cmp1: CMP_LT,
			Cmp2: CMP_GE,
			Key1: *(&Record{}).AddInt64("id", 10),
			Key2: *(&Record{}).AddInt64("id", -10),
		}
		if err := db.Scan("scores", &scRev); err != nil {
			return "", err
		}
		var rev []int64
		for ; scRev.Valid(); scRev.Next() {
			var r Record
			scRev.Deref(&r)
			rev = append(rev, r.Get("id").I64)
		}
		wantRev := []int64{1, 0, -1, -10}
		if !slices.Equal(rev, wantRev) {
			return fmt.Sprintf("%v", rev), fmt.Errorf("quét ngược sai: nhận %v, kỳ vọng %v", rev, wantRev)
		}
		return fmt.Sprintf("fwd=%v, rev=%v", fwd, rev), nil
	})
}
