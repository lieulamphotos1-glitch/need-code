//go:build ignore

package byodb

import (
	"fmt"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-select-precedence-ast",
		Name:            "Phân tích SELECT với INDEX BY, FILTER, LIMIT và độ ưu tiên a + b * c",
		Kind:            "sample",
		InputDisplay:    "SELECT a + b * 2 AS score, name FROM users INDEX BY age >= 18 AND age <= 30 FILTER NOT active = 0 LIMIT 5, 10;",
		ExpectedDisplay: "QLSelect đúng AST ưu tiên (+ trên *), Key1/Key2, Filter NOT, Offset=5, Limit=10",
	}, func() (string, error) {
		q := "SELECT a + b * 2 AS score, name FROM users INDEX BY age >= 18 AND age <= 30 FILTER NOT active = 0 LIMIT 5, 10;"
		raw, err := ParseSQL(q)
		if err != nil {
			return "", fmt.Errorf("ParseSQL thất bại: %w", err)
		}
		sel, ok := raw.(*QLSelect)
		if !ok || sel == nil {
			return fmt.Sprintf("%T", raw), fmt.Errorf("kỳ vọng *QLSelect, nhận %T", raw)
		}
		if sel.Table != "users" || sel.Offset != 5 || sel.Limit != 10 {
			return "", fmt.Errorf("table/limit sai: table=%q offset=%d limit=%d", sel.Table, sel.Offset, sel.Limit)
		}
		if !slices.Equal(sel.Names, []string{"score", "name"}) || len(sel.Output) != 2 {
			return fmt.Sprintf("%v", sel.Names), fmt.Errorf("danh sách cột sai: %v", sel.Names)
		}
		// Kiểm tra cây a + (b * 2): gốc phải là QL_ADD, nhánh phải là QL_MUL
		root := sel.Output[0]
		if root.Type != QL_ADD || len(root.Kids) != 2 || root.Kids[1].Type != QL_MUL {
			return fmt.Sprintf("type=%d", root.Type), fmt.Errorf("sai độ ưu tiên a + b * 2")
		}
		if sel.Key1.Type != QL_CMP_GE || sel.Key2.Type != QL_CMP_LE || sel.Filter.Type != QL_NOT {
			return "", fmt.Errorf("mệnh đề INDEX BY / FILTER sai: k1=%d k2=%d flt=%d", sel.Key1.Type, sel.Key2.Type, sel.Filter.Type)
		}
		return "select_ast_ok=true", nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "left-associativity-and-tuples",
		Name:            "Kiểm tra phép kết hợp trái (10 - 3 - 2), số âm (-x) và Tuple trong INDEX BY",
		Kind:            "hidden",
		InputDisplay:    "SELECT 10 - 3 - 2, -x FROM t INDEX BY (a, b) > (1, 'hi')",
		ExpectedDisplay: "((10 - 3) - 2), QL_NEG trên x, và QL_TUP 2 phần tử ở cả 2 vế Key1",
	}, func() (string, error) {
		raw, err := ParseSQL("SELECT 10 - 3 - 2, -x FROM t INDEX BY (a, b) > (1, 'hi')")
		if err != nil {
			return "", err
		}
		sel := raw.(*QLSelect)
		sub := sel.Output[0]
		if sub.Type != QL_SUB || sub.Kids[0].Type != QL_SUB || sub.Kids[1].I64 != 2 {
			return "", fmt.Errorf("phép trừ 10 - 3 - 2 không kết hợp trái")
		}
		neg := sel.Output[1]
		if neg.Type != QL_NEG || len(neg.Kids) != 1 || string(neg.Kids[0].Str) != "x" {
			return "", fmt.Errorf("toán tử một ngôi -x phân tích sai")
		}
		if sel.Key1.Type != QL_CMP_GT || sel.Key1.Kids[0].Type != QL_TUP || sel.Key1.Kids[1].Type != QL_TUP {
			return "", fmt.Errorf("Tuple trong INDEX BY phân tích sai")
		}
		return "left_assoc_ok=true, tuple_ok=true", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "ddl-dml-and-syntax-errors",
		Name:            "Phân tích CREATE TABLE, INSERT, UPDATE, DELETE và từ chối cú pháp lỗi",
		Kind:            "edge",
		InputDisplay:    "CREATE TABLE / INSERT / UPDATE / DELETE + câu lệnh lỗi cú pháp",
		ExpectedDisplay: "tất cả 4 câu lệnh đúng AST và câu lệnh lỗi trả error != nil",
	}, func() (string, error) {
		ddlRaw, err := ParseSQL("CREATE TABLE items (id int64, tag string, price int64, INDEX (tag), PRIMARY KEY (id));")
		if err != nil {
			return "", fmt.Errorf("CREATE TABLE lỗi: %w", err)
		}
		ddl, ok := ddlRaw.(*QLCreateTable)
		if !ok || ddl.Def.Name != "items" || len(ddl.Def.Indexes) != 2 || !slices.Equal(ddl.Def.Indexes[0], []string{"id"}) {
			return "", fmt.Errorf("QLCreateTable sai cấu trúc")
		}

		insRaw, err := ParseSQL("INSERT INTO items (id, tag, price) VALUES (1, 'book', 50), (2, 'pen', 10)")
		if err != nil {
			return "", fmt.Errorf("INSERT lỗi: %w", err)
		}
		ins, ok := insRaw.(*QLInsert)
		if !ok || ins.Table != "items" || len(ins.Values) != 2 || ins.Mode != MODE_INSERT_ONLY {
			return "", fmt.Errorf("QLInsert sai cấu trúc")
		}

		updRaw, err := ParseSQL("UPDATE items SET price = price + 5, tag = 'sale' INDEX BY id = 1 LIMIT 1")
		if err != nil {
			return "", fmt.Errorf("UPDATE lỗi: %w", err)
		}
		upd, ok := updRaw.(*QLUpdate)
		if !ok || len(upd.Names) != 2 || upd.Limit != 1 {
			return "", fmt.Errorf("QLUpdate sai cấu trúc")
		}

		delRaw, err := ParseSQL("DELETE FROM items INDEX BY tag = 'pen' FILTER price < 20")
		if err != nil {
			return "", fmt.Errorf("DELETE lỗi: %w", err)
		}
		if _, ok := delRaw.(*QLDelete); !ok {
			return "", fmt.Errorf("QLDelete sai kiểu")
		}

		// Cú pháp hỏng phải trả lỗi
		for _, bad := range []string{"SELECT FROM t", "SELECT a FROM t EXTRA GARBAGE", "CREATE TABLE broken (id int64)"} {
			if _, err := ParseSQL(bad); err == nil {
				return bad, fmt.Errorf("câu lệnh hỏng %q lại không báo lỗi", bad)
			}
		}
		return "ddl_dml_ok=true, bad_sql_rejected=3/3", nil
	})
}
