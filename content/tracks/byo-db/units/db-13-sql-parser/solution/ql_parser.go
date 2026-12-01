//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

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

func pErr(p *Parser, node *QLNode, format string, args ...any) {
	if p.err == nil {
		p.err = fmt.Errorf("lỗi cú pháp tại vị trí %d: "+format, append([]any{p.idx}, args...)...)
	}
	if node != nil {
		node.Type = QL_UNINIT
	}
}

func isSpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func isAlpha(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func isSymChar(ch byte) bool {
	return isAlpha(ch) || isDigit(ch)
}

func skipSpace(p *Parser) {
	for p.idx < len(p.input) && isSpace(p.input[p.idx]) {
		p.idx++
	}
}

func pKeyword(p *Parser, kwds ...string) bool {
	save := p.idx
	for _, kw := range kwds {
		skipSpace(p)
		end := p.idx + len(kw)
		if end > len(p.input) {
			p.idx = save
			return false
		}
		if !strings.EqualFold(string(p.input[p.idx:end]), kw) {
			p.idx = save
			return false
		}
		// Nếu kw là chữ cái thì ký tự kế tiếp không được là phần tiếp theo của định danh
		if len(kw) > 0 && isAlpha(kw[0]) && end < len(p.input) && isSymChar(p.input[end]) {
			p.idx = save
			return false
		}
		p.idx = end
	}
	return true
}

func pExpect(p *Parser, kw string, msg string) {
	if p.err != nil {
		return
	}
	if !pKeyword(p, kw) {
		pErr(p, nil, "%s", msg)
	}
}

func pSym(p *Parser) (string, bool) {
	skipSpace(p)
	if p.idx >= len(p.input) {
		return "", false
	}
	// Hỗ trợ tên định danh bọc trong backtick
	if p.input[p.idx] == '`' {
		start := p.idx + 1
		end := start
		for end < len(p.input) && p.input[end] != '`' {
			end++
		}
		if end >= len(p.input) {
			pErr(p, nil, "thiếu dấu backtick đóng")
			return "", false
		}
		p.idx = end + 1
		return string(p.input[start:end]), true
	}
	if !isAlpha(p.input[p.idx]) {
		return "", false
	}
	start := p.idx
	p.idx++
	for p.idx < len(p.input) && isSymChar(p.input[p.idx]) {
		p.idx++
	}
	return string(p.input[start:p.idx]), true
}

func pMustSym(p *Parser) string {
	if p.err != nil {
		return ""
	}
	s, ok := pSym(p)
	if !ok {
		pErr(p, nil, "cần tên định danh hợp lệ")
		return ""
	}
	return s
}

func pNum(p *Parser, node *QLNode) bool {
	skipSpace(p)
	if p.idx >= len(p.input) || !isDigit(p.input[p.idx]) {
		return false
	}
	start := p.idx
	for p.idx < len(p.input) && isDigit(p.input[p.idx]) {
		p.idx++
	}
	v, err := strconv.ParseInt(string(p.input[start:p.idx]), 10, 64)
	if err != nil {
		pErr(p, node, "số nguyên không hợp lệ: %v", err)
		return false
	}
	node.Type = QL_I64
	node.I64 = v
	return true
}

func pStr(p *Parser, node *QLNode) bool {
	skipSpace(p)
	if p.idx >= len(p.input) {
		return false
	}
	quote := p.input[p.idx]
	if quote != '\'' && quote != '"' {
		return false
	}
	p.idx++
	var buf bytes.Buffer
	for p.idx < len(p.input) {
		ch := p.input[p.idx]
		p.idx++
		if ch == quote {
			node.Type = QL_STR
			node.Str = buf.Bytes()
			return true
		}
		if ch == '\\' && p.idx < len(p.input) {
			esc := p.input[p.idx]
			p.idx++
			switch esc {
			case 'n':
				buf.WriteByte('\n')
			case 't':
				buf.WriteByte('\t')
			case 'r':
				buf.WriteByte('\r')
			case '\\', '\'', '"':
				buf.WriteByte(esc)
			default:
				buf.WriteByte(esc)
			}
			continue
		}
		buf.WriteByte(ch)
	}
	pErr(p, node, "chuỗi thiếu dấu nháy đóng")
	return false
}

func pExprTuple(p *Parser, node *QLNode) {
	var kids []QLNode
	for p.err == nil {
		var item QLNode
		pExprOr(p, &item)
		kids = append(kids, item)
		if !pKeyword(p, ",") {
			break
		}
	}
	pExpect(p, ")", "thiếu dấu ngoặc đóng ')'")
	if len(kids) == 1 {
		*node = kids[0]
		return
	}
	node.Type = QL_TUP
	node.Kids = kids
}

func pExprAtom(p *Parser, node *QLNode) {
	if p.err != nil {
		return
	}
	if pKeyword(p, "(") {
		pExprTuple(p, node)
		return
	}
	if pNum(p, node) {
		return
	}
	if pStr(p, node) {
		return
	}
	if pKeyword(p, "*") {
		node.Type = QL_SYM
		node.Str = []byte("*")
		return
	}
	if sym, ok := pSym(p); ok {
		node.Type = QL_SYM
		node.Str = []byte(sym)
		return
	}
	pErr(p, node, "thiếu biểu thức hợp lệ")
}

func pExprUnop(p *Parser, node *QLNode) {
	if p.err != nil {
		return
	}
	if pKeyword(p, "-") {
		var kid QLNode
		pExprUnop(p, &kid)
		node.Type = QL_NEG
		node.Kids = []QLNode{kid}
		return
	}
	if pKeyword(p, "+") {
		pExprUnop(p, node)
		return
	}
	pExprAtom(p, node)
}

func pExprBinop(p *Parser, node *QLNode, ops []string, types []uint32, next func(*Parser, *QLNode)) {
	next(p, node)
	for p.err == nil {
		matched := false
		for i, op := range ops {
			if pKeyword(p, op) {
				left := *node
				var right QLNode
				next(p, &right)
				*node = QLNode{
					Value: Value{Type: types[i]},
					Kids:  []QLNode{left, right},
				}
				matched = true
				break
			}
		}
		if !matched {
			break
		}
	}
}

func pExprMul(p *Parser, node *QLNode) {
	pExprBinop(p, node, []string{"*", "/", "%"}, []uint32{QL_MUL, QL_DIV, QL_MOD}, pExprUnop)
}

func pExprAdd(p *Parser, node *QLNode) {
	pExprBinop(p, node, []string{"+", "-"}, []uint32{QL_ADD, QL_SUB}, pExprMul)
}

func pExprCmp(p *Parser, node *QLNode) {
	// Đặt toán tử 2 ký tự (!=, <>, >=, <=) trước toán tử 1 ký tự để tránh khớp nhầm tiền tố
	pExprBinop(p, node,
		[]string{"!=", "<>", ">=", "<=", "=", ">", "<"},
		[]uint32{QL_CMP_NE, QL_CMP_NE, QL_CMP_GE, QL_CMP_LE, QL_CMP_EQ, QL_CMP_GT, QL_CMP_LT},
		pExprAdd,
	)
}

func pExprNot(p *Parser, node *QLNode) {
	if p.err != nil {
		return
	}
	if pKeyword(p, "not") {
		var kid QLNode
		pExprNot(p, &kid)
		node.Type = QL_NOT
		node.Kids = []QLNode{kid}
		return
	}
	pExprCmp(p, node)
}

func pExprAnd(p *Parser, node *QLNode) {
	pExprBinop(p, node, []string{"and"}, []uint32{QL_AND}, pExprNot)
}

func pExprOr(p *Parser, node *QLNode) {
	pExprBinop(p, node, []string{"or"}, []uint32{QL_OR}, pExprAnd)
}

func pIndexBy(p *Parser, node *QLScan) {
	var cond QLNode
	pExprCmp(p, &cond)
	node.Key1 = cond
	if pKeyword(p, "and") {
		var cond2 QLNode
		pExprCmp(p, &cond2)
		node.Key2 = cond2
	}
}

func pLimit(p *Parser, node *QLScan) {
	var n1 QLNode
	if !pNum(p, &n1) {
		pErr(p, nil, "LIMIT yêu cầu số nguyên không âm")
		return
	}
	if pKeyword(p, ",") {
		var n2 QLNode
		if !pNum(p, &n2) {
			pErr(p, nil, "thiếu số lượng bản ghi sau dấu phẩy trong LIMIT")
			return
		}
		node.Offset = n1.I64
		node.Limit = n2.I64
		return
	}
	node.Offset = 0
	node.Limit = n1.I64
}

func pScan(p *Parser, node *QLScan) {
	if pKeyword(p, "index", "by") {
		pIndexBy(p, node)
	}
	if pKeyword(p, "filter") {
		pExprOr(p, &node.Filter)
	}
	node.Offset, node.Limit = 0, math.MaxInt64
	if pKeyword(p, "limit") {
		pLimit(p, node)
	}
}

func pSelectExpr(p *Parser, stmt *QLSelect) {
	var expr QLNode
	pExprOr(p, &expr)
	name := ""
	if pKeyword(p, "as") {
		name = pMustSym(p)
	} else if expr.Type == QL_SYM {
		name = string(expr.Str)
	}
	stmt.Output = append(stmt.Output, expr)
	stmt.Names = append(stmt.Names, name)
}

func pSelectExprList(p *Parser, stmt *QLSelect) {
	pSelectExpr(p, stmt)
	for p.err == nil && pKeyword(p, ",") {
		pSelectExpr(p, stmt)
	}
}

func pSelect(p *Parser) *QLSelect {
	stmt := QLSelect{}
	pSelectExprList(p, &stmt)
	pExpect(p, "from", "thiếu từ khóa FROM trong SELECT")
	stmt.Table = pMustSym(p)
	pScan(p, &stmt.QLScan)
	return &stmt
}

func pUpdate(p *Parser) *QLUpdate {
	stmt := QLUpdate{}
	stmt.Table = pMustSym(p)
	pExpect(p, "set", "thiếu từ khóa SET trong UPDATE")
	for p.err == nil {
		col := pMustSym(p)
		pExpect(p, "=", "thiếu dấu '=' trong phép gán UPDATE")
		var val QLNode
		pExprOr(p, &val)
		stmt.Names = append(stmt.Names, col)
		stmt.Values = append(stmt.Values, val)
		if !pKeyword(p, ",") {
			break
		}
	}
	pScan(p, &stmt.QLScan)
	return &stmt
}

func pDelete(p *Parser) *QLDelete {
	stmt := QLDelete{}
	stmt.Table = pMustSym(p)
	pScan(p, &stmt.QLScan)
	return &stmt
}

func pSymList(p *Parser) []string {
	pExpect(p, "(", "thiếu dấu ngoặc mở '('")
	var cols []string
	for p.err == nil {
		cols = append(cols, pMustSym(p))
		if !pKeyword(p, ",") {
			break
		}
	}
	pExpect(p, ")", "thiếu dấu ngoặc đóng ')'")
	return cols
}

func pCreateTable(p *Parser) *QLCreateTable {
	stmt := QLCreateTable{}
	stmt.Def.Name = pMustSym(p)
	pExpect(p, "(", "thiếu '(' sau tên bảng trong CREATE TABLE")
	var pk []string
	var secIdxs [][]string
	for p.err == nil {
		if pKeyword(p, ")") {
			break
		}
		switch {
		case pKeyword(p, "primary", "key"):
			pk = pSymList(p)
		case pKeyword(p, "index"):
			secIdxs = append(secIdxs, pSymList(p))
		default:
			col := pMustSym(p)
			typName := strings.ToLower(pMustSym(p))
			var colTyp uint32
			switch typName {
			case "int", "int64", "integer":
				colTyp = TYPE_INT64
			case "string", "bytes", "text", "varchar":
				colTyp = TYPE_BYTES
			default:
				pErr(p, nil, "kiểu cột không được hỗ trợ: %q", typName)
			}
			stmt.Def.Cols = append(stmt.Def.Cols, col)
			stmt.Def.Types = append(stmt.Def.Types, colTyp)
		}
		if pKeyword(p, ",") {
			continue
		}
		pExpect(p, ")", "thiếu ',' hoặc ')' trong CREATE TABLE")
		break
	}
	if len(pk) == 0 {
		pErr(p, nil, "CREATE TABLE phải khai báo PRIMARY KEY")
	} else {
		stmt.Def.Indexes = append([][]string{pk}, secIdxs...)
	}
	return &stmt
}

func pInsert(p *Parser, mode int) *QLInsert {
	stmt := QLInsert{Mode: mode}
	stmt.Table = pMustSym(p)
	stmt.Names = pSymList(p)
	pExpect(p, "values", "thiếu từ khóa VALUES trong INSERT")
	for p.err == nil {
		pExpect(p, "(", "thiếu '(' cho bộ giá trị VALUES")
		var row []QLNode
		for p.err == nil {
			var expr QLNode
			pExprOr(p, &expr)
			row = append(row, expr)
			if !pKeyword(p, ",") {
				break
			}
		}
		pExpect(p, ")", "thiếu ')' kết thúc bộ giá trị VALUES")
		stmt.Values = append(stmt.Values, row)
		if !pKeyword(p, ",") {
			break
		}
	}
	return &stmt
}

// pStmt điều phối phân tích một câu lệnh SQL hoàn chỉnh thành nút AST tương ứng.
func pStmt(p *Parser) any {
	var r any
	switch {
	case pKeyword(p, "create", "table"):
		r = pCreateTable(p)
	case pKeyword(p, "select"):
		r = pSelect(p)
	case pKeyword(p, "insert", "into"):
		r = pInsert(p, MODE_INSERT_ONLY)
	case pKeyword(p, "upsert", "into"):
		r = pInsert(p, MODE_UPSERT)
	case pKeyword(p, "replace", "into"):
		r = pInsert(p, MODE_UPSERT)
	case pKeyword(p, "update"):
		r = pUpdate(p)
	case pKeyword(p, "delete", "from"):
		r = pDelete(p)
	default:
		pErr(p, nil, "câu lệnh SQL không được nhận diện")
	}
	return r
}

// ParseSQL phân tích một câu lệnh SQL thành cây AST (QLSelect, QLUpdate, QLDelete, QLCreateTable, QLInsert).
func ParseSQL(input string) (any, error) {
	p := &Parser{input: []byte(input)}
	stmt := pStmt(p)
	if p.err != nil {
		return nil, p.err
	}
	pKeyword(p, ";")
	skipSpace(p)
	if p.idx < len(p.input) {
		return nil, fmt.Errorf("ký tự dư thừa không hợp lệ tại vị trí %d: %q", p.idx, string(p.input[p.idx:]))
	}
	return stmt, nil
}
