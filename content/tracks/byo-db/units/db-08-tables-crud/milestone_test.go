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
		ID:              "sample-table-crud",
		Name:            "Tạo bảng, chèn, đọc, cập nhật và xóa bản ghi theo khóa chính kép",
		Kind:            "sample",
		InputDisplay:    "TableNew(users: k1,k2 -> name,age) -> Insert/Update/Upsert/Get/Delete",
		ExpectedDisplay: "tất cả thao tác CRUD đúng ngữ nghĩa và tồn tại sau reopen",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "tbl.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}

		tdef := &TableDef{
			Name:  "users",
			Types: []uint32{TYPE_BYTES, TYPE_INT64, TYPE_BYTES, TYPE_INT64},
			Cols:  []string{"tenant", "id", "name", "age"},
			PKeys: 2,
		}
		if err := db.TableNew(tdef); err != nil {
			_ = db.Close()
			return "", fmt.Errorf("TableNew thất bại: %w", err)
		}

		// Cố tình truyền cột khác thứ tự schema để kiểm tra checkRecord
		r1 := Record{}
		r1.AddInt64("age", 28).AddStr("name", []byte("An")).AddInt64("id", 1).AddStr("tenant", []byte("vn"))
		if ok, err := db.Insert("users", r1); err != nil || !ok {
			_ = db.Close()
			return "", fmt.Errorf("Insert lần 1 thất bại: ok=%v err=%v", ok, err)
		}
		// Insert trùng khóa phải trả về false
		if ok, err := db.Insert("users", r1); err != nil || ok {
			_ = db.Close()
			return "", fmt.Errorf("Insert trùng khóa phải trả false, nhận ok=%v err=%v", ok, err)
		}
		// Update khóa chưa tồn tại phải trả false
		rMissing := Record{}
		rMissing.AddStr("tenant", []byte("vn")).AddInt64("id", 99).AddStr("name", []byte("X")).AddInt64("age", 10)
		if ok, err := db.Update("users", rMissing); err != nil || ok {
			_ = db.Close()
			return "", fmt.Errorf("Update khóa chưa tồn tại phải trả false")
		}
		// Update khóa tồn tại phải thành công
		r1Upd := Record{}
		r1Upd.AddStr("tenant", []byte("vn")).AddInt64("id", 1).AddStr("name", []byte("An Updated")).AddInt64("age", 29)
		if ok, err := db.Update("users", r1Upd); err != nil || !ok {
			_ = db.Close()
			return "", fmt.Errorf("Update thất bại: ok=%v err=%v", ok, err)
		}
		if err := db.Close(); err != nil {
			return "", err
		}

		// Reopen kiểm tra schema trong @table và dữ liệu trong bảng users
		db2 := &DB{Path: p}
		if err := db2.Open(); err != nil {
			return "", err
		}
		defer db2.Close()

		q := (&Record{}).AddInt64("id", 1).AddStr("tenant", []byte("vn"))
		ok, err := db2.Get("users", q)
		if err != nil || !ok {
			return "", fmt.Errorf("Get sau reopen thất bại: ok=%v err=%v", ok, err)
		}
		if string(q.Get("name").Str) != "An Updated" || q.Get("age").I64 != 29 {
			return "", fmt.Errorf("giá trị đọc ra sai: name=%q age=%d", q.Get("name").Str, q.Get("age").I64)
		}
		return fmt.Sprintf("prefix=%d, name=%s, age=%d", tdef.Prefix, q.Get("name").Str, q.Get("age").I64), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "multi-table-prefix-isolation-and-delete",
		Name:            "Nhiều bảng dùng chung một KV với Prefix tách biệt và Upsert/Delete chính xác",
		Kind:            "hidden",
		InputDisplay:    "2 bảng t1, t2 cùng khóa chính id=1 -> Upsert/Delete độc lập",
		ExpectedDisplay: "t1.Prefix != t2.Prefix; xóa ở t1 không ảnh hưởng t2",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "multi.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		t1 := &TableDef{Name: "t1", Types: []uint32{TYPE_INT64, TYPE_BYTES}, Cols: []string{"id", "v"}, PKeys: 1}
		t2 := &TableDef{Name: "t2", Types: []uint32{TYPE_INT64, TYPE_BYTES}, Cols: []string{"id", "v"}, PKeys: 1}
		if err := db.TableNew(t1); err != nil {
			return "", err
		}
		if err := db.TableNew(t2); err != nil {
			return "", err
		}
		if t1.Prefix == t2.Prefix {
			return "", fmt.Errorf("2 bảng bị trùng Prefix=%d", t1.Prefix)
		}
		// Tạo trùng tên bảng phải báo lỗi
		if err := db.TableNew(&TableDef{Name: "t1", Types: []uint32{TYPE_INT64}, Cols: []string{"id"}, PKeys: 1}); err == nil {
			return "", fmt.Errorf("TableNew trùng tên phải trả lỗi")
		}

		r1 := Record{}
		r1.AddInt64("id", 1).AddStr("v", []byte("from-t1"))
		r2 := Record{}
		r2.AddInt64("id", 1).AddStr("v", []byte("from-t2"))
		if _, err := db.Upsert("t1", r1); err != nil {
			return "", err
		}
		if _, err := db.Upsert("t2", r2); err != nil {
			return "", err
		}

		delRec := Record{}
		delRec.AddInt64("id", 1)
		if ok, err := db.Delete("t1", delRec); err != nil || !ok {
			return "", fmt.Errorf("Delete t1 thất bại: ok=%v err=%v", ok, err)
		}
		if ok, err := db.Delete("t1", delRec); err != nil || ok {
			return "", fmt.Errorf("Delete lần 2 phải trả false")
		}
		q2 := (&Record{}).AddInt64("id", 1)
		if ok, err := db.Get("t2", q2); err != nil || !ok || string(q2.Get("v").Str) != "from-t2" {
			return "", fmt.Errorf("xóa t1 làm hỏng dữ liệu t2")
		}
		return fmt.Sprintf("t1_prefix=%d, t2_prefix=%d, isolated=true", t1.Prefix, t2.Prefix), nil
	})
}
