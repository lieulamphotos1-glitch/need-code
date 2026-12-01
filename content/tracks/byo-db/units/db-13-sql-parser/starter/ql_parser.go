//go:build ignore

package byodb

import "errors"

const (
	QL_UNINIT = 0
	QL_STR    = TYPE_BYTES
	QL_I64    = TYPE_INT64
	QL_SYM    = 3
	QL_TUP    = 4

	QL_NEG = 10
	QL_NOT = 11

	QL_MUL = 20
	QL_DIV = 21
	QL_MOD = 22
	QL_ADD = 23
	QL_SUB = 24

	QL_CMP_EQ = 30
	QL_CMP_NE = 31
	QL_CMP_GE = 32
	QL_CMP_GT = 33
	QL_CMP_LE = 34
	QL_CMP_LT = 35

	QL_AND = 40
	QL_OR  = 41
)

// QLNode biểu diễn một nút biểu thức trong cây AST SQL (Chương 13).
type QLNode struct {
	Value
	Kids []QLNode
}

// QLScan chứa các mệnh đề chung INDEX BY, FILTER, LIMIT cho SELECT/UPDATE/DELETE.
type QLScan struct {
	Table  string
	Key1   QLNode
	Key2   QLNode
	Filter QLNode
	Offset int64
	Limit  int64
}

type QLSelect struct {
	QLScan
	Names  []string
	Output []QLNode
}

type QLUpdate struct {
	QLScan
	Names  []string
	Values []QLNode
}

type QLDelete struct {
	QLScan
}

type QLCreateTable struct {
	Def TableDef
}

type QLInsert struct {
	Table  string
	Mode   int
	Names  []string
	Values [][]QLNode
}

// Parser lưu trạng thái con trỏ vị trí và lỗi trong quá trình phân tích cú pháp đệ quy xuống.
type Parser struct {
	input []byte
	idx   int
	err   error
}

func pStmt(p *Parser) any {
	p.err = errors.New("chưa cài đặt")
	return nil
}

func pSelect(p *Parser) *QLSelect {
	return nil
}

func pScan(p *Parser, node *QLScan) {
}

// ParseSQL là hàm bao tiện ích gọi pStmt(&Parser{...}) và kiểm tra lỗi/ký tự dư thừa.
func ParseSQL(input string) (any, error) {
	return nil, errors.New("chưa cài đặt")
}
