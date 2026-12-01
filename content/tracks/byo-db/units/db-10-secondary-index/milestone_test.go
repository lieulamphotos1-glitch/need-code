//go:build ignore

package byodb

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func countKeysWithPrefix(tree *BTree, prefix uint32) int {
	var start [4]byte
	binary.BigEndian.PutUint32(start[:], prefix)
	end := append(append([]byte(nil), start[:]...), 0xff)
	cnt := 0
	for it := tree.Seek(start[:], CMP_GE); it.Valid(); it.Next() {
		k, _ := it.Deref()
		if len(k) < 4 || binary.BigEndian.Uint32(k[:4]) != prefix {
			break
		}
		if !cmpOK(k, CMP_LE, end) {
			break
		}
		cnt++
	}
	return cnt
}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-secondary-index-prefix-scan",
		Name:            "Truy vấn theo chỉ mục phụ ghép (city, age) và kiểm tra tiền tố +vô cực (0xff)",
		Kind:            "sample",
		InputDisplay:    "Index (city, age) -> quét city == HN và city > DN",
		ExpectedDisplay: "chọn đúng chỉ mục phụ và trả về đầy đủ các hàng khớp theo thứ tự",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "idx.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		tdef := &TableDef{
			Name:    "employees",
			Types:   []uint32{TYPE_INT64, TYPE_BYTES, TYPE_INT64, TYPE_BYTES},
			Cols:    []string{"id", "city", "age", "name"},
			Indexes: [][]string{{"id"}, {"city", "age"}},
		}
		if err := db.TableNew(tdef); err != nil {
			return "", err
		}

		rows := []struct {
			id   int64
			city string
			age  int64
			name string
		}{
			{1, "HN", 30, "An"},
			{2, "DN", 25, "Binh"},
			{3, "HN", 22, "Chi"},
			{4, "SG", 28, "Dung"},
			{5, "HN", 30, "Em"},
		}
		for _, r := range rows {
			rec := Record{}
			rec.AddInt64("id", r.id).AddStr("city", []byte(r.city)).AddInt64("age", r.age).AddStr("name", []byte(r.name))
			if _, err := db.Insert("employees", rec); err != nil {
				return "", err
			}
		}

		// Quét tất cả hàng có city == "HN" (dùng tiền tố 1 cột trên chỉ mục (city, age, id))
		sc := Scanner{
			Cmp1: CMP_GE,
			Cmp2: CMP_LE,
			Key1: *(&Record{}).AddStr("city", []byte("HN")),
			Key2: *(&Record{}).AddStr("city", []byte("HN")),
		}
		if err := db.Scan("employees", &sc); err != nil {
			return "", err
		}
		if sc.index != 1 {
			return fmt.Sprintf("index=%d", sc.index), fmt.Errorf("phải chọn chỉ mục phụ index=1, nhận %d", sc.index)
		}
		var gotIDs []int64
		for ; sc.Valid(); sc.Next() {
			var r Record
			sc.Deref(&r)
			gotIDs = append(gotIDs, r.Get("id").I64)
		}
		// Trong HN: (22, id=3), (30, id=1), (30, id=5)
		wantIDs := []int64{3, 1, 5}
		if !slices.Equal(gotIDs, wantIDs) {
			return fmt.Sprintf("%v", gotIDs), fmt.Errorf("kết quả quét city=HN sai: nhận %v, kỳ vọng %v", gotIDs, wantIDs)
		}

		// Quét city > "DN" (kiểm tra encodeKeyPartial nối 0xff để bỏ qua toàn bộ DN)
		scGT := Scanner{
			Cmp1: CMP_GT,
			Cmp2: CMP_LE,
			Key1: *(&Record{}).AddStr("city", []byte("DN")),
			Key2: *(&Record{}).AddStr("city", []byte("SG")),
		}
		if err := db.Scan("employees", &scGT); err != nil {
			return "", err
		}
		var gtIDs []int64
		for ; scGT.Valid(); scGT.Next() {
			var r Record
			scGT.Deref(&r)
			gtIDs = append(gtIDs, r.Get("id").I64)
		}
		wantGT := []int64{3, 1, 5, 4}
		if !slices.Equal(gtIDs, wantGT) {
			return fmt.Sprintf("%v", gtIDs), fmt.Errorf("quét city > DN sai: nhận %v, kỳ vọng %v", gtIDs, wantGT)
		}
		return fmt.Sprintf("hn=%v, gt_dn=%v", gotIDs, gtIDs), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "zero-orphan-secondary-index-keys",
		Name:            "Cập nhật cột chỉ mục và xóa hàng không để lại bất kỳ khóa chỉ mục mồ côi nào",
		Kind:            "hidden",
		InputDisplay:    "chèn 10 hàng -> cập nhật cột chỉ mục 6 hàng -> xóa 4 hàng -> đếm khóa thực trên B+Tree",
		ExpectedDisplay: "số khóa chỉ mục phụ == đúng số hàng còn lại (6) và giá trị cũ biến mất hoàn toàn",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "orphan.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		tdef := &TableDef{
			Name:    "products",
			Types:   []uint32{TYPE_INT64, TYPE_BYTES, TYPE_INT64},
			Cols:    []string{"id", "cat", "price"},
			Indexes: [][]string{{"id"}, {"cat"}, {"price"}},
		}
		if err := db.TableNew(tdef); err != nil {
			return "", err
		}

		for i := int64(1); i <= 10; i++ {
			rec := Record{}
			rec.AddInt64("id", i).AddStr("cat", []byte("old-cat")).AddInt64("price", i*100)
			if _, err := db.Insert("products", rec); err != nil {
				return "", err
			}
		}

		// Cập nhật cột cat & price cho các hàng 1..6
		for i := int64(1); i <= 6; i++ {
			rec := Record{}
			rec.AddInt64("id", i).AddStr("cat", []byte("new-cat")).AddInt64("price", i*1000)
			if ok, err := db.Update("products", rec); err != nil || !ok {
				return "", fmt.Errorf("Update id=%d thất bại: ok=%v err=%v", i, ok, err)
			}
		}
		// Xóa các hàng 7..10
		for i := int64(7); i <= 10; i++ {
			del := Record{}
			del.AddInt64("id", i)
			if ok, err := db.Delete("products", del); err != nil || !ok {
				return "", fmt.Errorf("Delete id=%d thất bại: ok=%v err=%v", i, ok, err)
			}
		}

		// Đếm trực tiếp số lượng khóa trên B+Tree cho cả 3 tiền tố (PK, cat, price)
		cPK := countKeysWithPrefix(&db.kv.tree, tdef.Prefixes[0])
		cCat := countKeysWithPrefix(&db.kv.tree, tdef.Prefixes[1])
		cPrice := countKeysWithPrefix(&db.kv.tree, tdef.Prefixes[2])
		if cPK != 6 || cCat != 6 || cPrice != 6 {
			return fmt.Sprintf("pk=%d,cat=%d,price=%d", cPK, cCat, cPrice),
				fmt.Errorf("phát hiện khóa chỉ mục mồ côi: pk=%d, cat=%d, price=%d (kỳ vọng đều bằng 6)", cPK, cCat, cPrice)
		}

		// Quét theo cat == "old-cat" phải trả về 0 hàng
		scOld := Scanner{
			Cmp1: CMP_GE,
			Cmp2: CMP_LE,
			Key1: *(&Record{}).AddStr("cat", []byte("old-cat")),
			Key2: *(&Record{}).AddStr("cat", []byte("old-cat")),
		}
		if err := db.Scan("products", &scOld); err != nil {
			return "", err
		}
		if scOld.Valid() {
			return "", fmt.Errorf("vẫn còn khóa cũ cat=old-cat trong chỉ mục phụ")
		}
		return fmt.Sprintf("pk=%d, cat=%d, price=%d, orphans=0", cPK, cCat, cPrice), nil
	})
}
