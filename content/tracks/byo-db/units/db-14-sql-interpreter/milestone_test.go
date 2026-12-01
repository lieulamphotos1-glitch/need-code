//go:build ignore

package byodb

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-sql-end-to-end",
		Name:            "Chạy trọn vòng CREATE TABLE -> INSERT -> SELECT (INDEX BY + FILTER + LIMIT) trên DBTX",
		Kind:            "sample",
		InputDisplay:    "CREATE TABLE items + INSERT 4 hàng + SELECT name, price*2 AS dbl INDEX BY cat='book' FILTER price>=20 LIMIT 1, 1",
		ExpectedDisplay: "trả về đúng 1 bản ghi khớp sau lọc và phân trang",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "sql.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		var tx DBTX
		db.Begin(&tx)
		if _, err := db.ExecSQL(&tx, "CREATE TABLE items (id int64, cat string, name string, price int64, INDEX (cat, price), PRIMARY KEY (id));"); err != nil {
			db.Abort(&tx)
			return "", fmt.Errorf("CREATE TABLE lỗi: %w", err)
		}
		if _, err := db.ExecSQL(&tx, "INSERT INTO items (id, cat, name, price) VALUES (1, 'book', 'Go', 30), (2, 'book', 'DB', 50), (3, 'book', 'Tiny', 10), (4, 'pen', 'Ink', 25);"); err != nil {
			db.Abort(&tx)
			return "", fmt.Errorf("INSERT lỗi: %w", err)
		}
		if err := db.Commit(&tx); err != nil {
			return "", err
		}

		var qtx DBTX
		db.Begin(&qtx)
		defer db.Abort(&qtx)
		rows, err := db.ExecSQL(&qtx, "SELECT name, price * 2 AS dbl FROM items INDEX BY cat = 'book' FILTER price >= 20 LIMIT 1, 1;")
		if err != nil {
			return "", fmt.Errorf("SELECT lỗi: %w", err)
		}
		// Sắp theo (cat, price): Tiny(10 bị lọc), Go(30 -> offset 0 bị bỏ qua), DB(50 -> offset 1 được lấy!)
		if len(rows) != 1 || string(rows[0].Get("name").Str) != "DB" || rows[0].Get("dbl").I64 != 100 {
			return fmt.Sprintf("rows=%d", len(rows)), fmt.Errorf("kết quả SELECT sai: %+v", rows)
		}
		return fmt.Sprintf("name=%s, dbl=%d", rows[0].Get("name").Str, rows[0].Get("dbl").I64), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sql-update-delete-desc-and-errors",
		Name:            "Thực thi UPDATE tính biểu thức, DELETE qua chỉ mục phụ, quét ngược và bắt lỗi chia 0",
		Kind:            "hidden",
		InputDisplay:    "UPDATE price = price + 10 -> DELETE -> SELECT đảo chiều INDEX BY id <= 4 AND id >= 1 -> chia 0",
		ExpectedDisplay: "giá mới cập nhật chính xác, hàng đã xóa biến mất, quét ngược đúng thứ tự, chia 0 trả lỗi",
	}, func() (string, error) {
		origInit := mmapInitSize
		mmapInitSize = 64 << 10
		defer func() { mmapInitSize = origInit }()

		p := filepath.Join(t.TempDir(), "sql2.db")
		db := &DB{Path: p}
		if err := db.Open(); err != nil {
			return "", err
		}
		defer db.Close()

		var tx DBTX
		db.Begin(&tx)
		if _, err := db.ExecSQL(&tx, "CREATE TABLE prod (id int64, grp string, price int64, INDEX (grp), PRIMARY KEY (id))"); err != nil {
			db.Abort(&tx)
			return "", err
		}
		if _, err := db.ExecSQL(&tx, "INSERT INTO prod (id, grp, price) VALUES (1, 'a', 10), (2, 'a', 20), (3, 'b', 30), (4, 'b', 40)"); err != nil {
			db.Abort(&tx)
			return "", err
		}
		if _, err := db.ExecSQL(&tx, "UPDATE prod SET price = price + 100 INDEX BY grp = 'a'"); err != nil {
			db.Abort(&tx)
			return "", fmt.Errorf("UPDATE lỗi: %w", err)
		}
		if _, err := db.ExecSQL(&tx, "DELETE FROM prod INDEX BY grp = 'b' FILTER price = 30"); err != nil {
			db.Abort(&tx)
			return "", fmt.Errorf("DELETE lỗi: %w", err)
		}
		if err := db.Commit(&tx); err != nil {
			return "", err
		}

		var qtx DBTX
		db.Begin(&qtx)
		defer db.Abort(&qtx)
		rows, err := db.ExecSQL(&qtx, "SELECT id, price FROM prod INDEX BY id <= 4 AND id >= 1")
		if err != nil {
			return "", err
		}
		var gotIDs, gotPrices []int64
		for _, r := range rows {
			gotIDs = append(gotIDs, r.Get("id").I64)
			gotPrices = append(gotPrices, r.Get("price").I64)
		}
		if !slices.Equal(gotIDs, []int64{4, 2, 1}) || !slices.Equal(gotPrices, []int64{40, 120, 110}) {
			return fmt.Sprintf("ids=%v prices=%v", gotIDs, gotPrices),
				fmt.Errorf("kết quả sau UPDATE/DELETE/DESC sai: ids=%v prices=%v", gotIDs, gotPrices)
		}

		// Chia cho 0 phải trả về lỗi rõ ràng
		if _, err := db.ExecSQL(&qtx, "SELECT price / 0 AS bad FROM prod LIMIT 1"); err == nil {
			return "", fmt.Errorf("phép chia cho 0 phải trả lỗi")
		}
		return fmt.Sprintf("desc_ids=%v, desc_prices=%v, div0_err=true", gotIDs, gotPrices), nil
	})
}
