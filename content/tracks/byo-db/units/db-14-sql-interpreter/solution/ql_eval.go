//go:build ignore

package byodb

import (
	"bytes"
	"errors"
	"fmt"
)

// QLEvalContex giữ bản ghi đầu vào (env), kết quả (out) và lỗi (err) khi đánh giá QLNode (Chương 14).
type QLEvalContex struct {
	env Record
	out Value
	err error
}

func qlErr(ctx *QLEvalContex, format string, args ...any) {
	if ctx.err == nil {
		ctx.err = fmt.Errorf(format, args...)
	}
}

func qlEvalBool(v Value) (bool, error) {
	if v.Type != TYPE_INT64 {
		return false, errors.New("biểu thức điều kiện phải trả về kiểu int64 (0/1)")
	}
	return v.I64 != 0, nil
}

func qlCmpVals(op uint32, a, b Value) (Value, error) {
	if a.Type != b.Type {
		return Value{}, fmt.Errorf("không thể so sánh hai kiểu dữ liệu khác nhau (%d và %d)", a.Type, b.Type)
	}
	var c int
	switch a.Type {
	case TYPE_INT64:
		if a.I64 < b.I64 {
			c = -1
		} else if a.I64 > b.I64 {
			c = +1
		}
	case TYPE_BYTES:
		c = bytes.Compare(a.Str, b.Str)
	default:
		return Value{}, fmt.Errorf("kiểu dữ liệu không hỗ trợ so sánh: %d", a.Type)
	}
	ok := false
	switch op {
	case QL_CMP_EQ:
		ok = c == 0
	case QL_CMP_NE:
		ok = c != 0
	case QL_CMP_GE:
		ok = c >= 0
	case QL_CMP_GT:
		ok = c > 0
	case QL_CMP_LE:
		ok = c <= 0
	case QL_CMP_LT:
		ok = c < 0
	}
	res := int64(0)
	if ok {
		res = 1
	}
	return Value{Type: TYPE_INT64, I64: res}, nil
}

// qlEval đánh giá đệ quy một nút cây biểu thức QLNode vào ctx.out.
func qlEval(ctx *QLEvalContex, node QLNode) {
	if ctx.err != nil {
		return
	}
	switch node.Type {
	case QL_SYM:
		if v := ctx.env.Get(string(node.Str)); v != nil {
			ctx.out = *v
		} else {
			qlErr(ctx, "không tìm thấy cột: %s", string(node.Str))
		}
	case QL_I64, QL_STR:
		ctx.out = node.Value
	case QL_NEG:
		qlEval(ctx, node.Kids[0])
		if ctx.err != nil {
			return
		}
		if ctx.out.Type != TYPE_INT64 {
			qlErr(ctx, "toán tử - một ngôi yêu cầu int64")
			return
		}
		ctx.out.I64 = -ctx.out.I64
	case QL_NOT:
		qlEval(ctx, node.Kids[0])
		if ctx.err != nil {
			return
		}
		b, err := qlEvalBool(ctx.out)
		if err != nil {
			qlErr(ctx, "%v", err)
			return
		}
		if b {
			ctx.out = Value{Type: TYPE_INT64, I64: 0}
		} else {
			ctx.out = Value{Type: TYPE_INT64, I64: 1}
		}
	case QL_ADD, QL_SUB, QL_MUL, QL_DIV, QL_MOD:
		qlEval(ctx, node.Kids[0])
		left := ctx.out
		qlEval(ctx, node.Kids[1])
		right := ctx.out
		if ctx.err != nil {
			return
		}
		if node.Type == QL_ADD && left.Type == TYPE_BYTES && right.Type == TYPE_BYTES {
			joined := make([]byte, 0, len(left.Str)+len(right.Str))
			joined = append(joined, left.Str...)
			joined = append(joined, right.Str...)
			ctx.out = Value{Type: TYPE_BYTES, Str: joined}
			return
		}
		if left.Type != TYPE_INT64 || right.Type != TYPE_INT64 {
			qlErr(ctx, "toán tử số học yêu cầu hai toán hạng int64")
			return
		}
		switch node.Type {
		case QL_ADD:
			ctx.out = Value{Type: TYPE_INT64, I64: left.I64 + right.I64}
		case QL_SUB:
			ctx.out = Value{Type: TYPE_INT64, I64: left.I64 - right.I64}
		case QL_MUL:
			ctx.out = Value{Type: TYPE_INT64, I64: left.I64 * right.I64}
		case QL_DIV:
			if right.I64 == 0 {
				qlErr(ctx, "lỗi chia cho 0")
				return
			}
			ctx.out = Value{Type: TYPE_INT64, I64: left.I64 / right.I64}
		case QL_MOD:
			if right.I64 == 0 {
				qlErr(ctx, "lỗi chia lấy dư cho 0")
				return
			}
			ctx.out = Value{Type: TYPE_INT64, I64: left.I64 % right.I64}
		}
	case QL_CMP_EQ, QL_CMP_NE, QL_CMP_GE, QL_CMP_GT, QL_CMP_LE, QL_CMP_LT:
		qlEval(ctx, node.Kids[0])
		left := ctx.out
		qlEval(ctx, node.Kids[1])
		right := ctx.out
		if ctx.err != nil {
			return
		}
		v, err := qlCmpVals(node.Type, left, right)
		if err != nil {
			qlErr(ctx, "%v", err)
			return
		}
		ctx.out = v
	case QL_AND, QL_OR:
		qlEval(ctx, node.Kids[0])
		if ctx.err != nil {
			return
		}
		lb, err := qlEvalBool(ctx.out)
		if err != nil {
			qlErr(ctx, "%v", err)
			return
		}
		if node.Type == QL_AND && !lb {
			ctx.out = Value{Type: TYPE_INT64, I64: 0}
			return
		}
		if node.Type == QL_OR && lb {
			ctx.out = Value{Type: TYPE_INT64, I64: 1}
			return
		}
		qlEval(ctx, node.Kids[1])
		if ctx.err != nil {
			return
		}
		rb, err := qlEvalBool(ctx.out)
		if err != nil {
			qlErr(ctx, "%v", err)
			return
		}
		if rb {
			ctx.out = Value{Type: TYPE_INT64, I64: 1}
		} else {
			ctx.out = Value{Type: TYPE_INT64, I64: 0}
		}
	default:
		qlErr(ctx, "loại nút biểu thức không hợp lệ: %d", node.Type)
	}
}

func qlEvalMulti(env Record, exprs []QLNode) ([]Value, error) {
	vals := make([]Value, len(exprs))
	for i, expr := range exprs {
		ctx := QLEvalContex{env: env}
		qlEval(&ctx, expr)
		if ctx.err != nil {
			return nil, ctx.err
		}
		vals[i] = ctx.out
	}
	return vals, nil
}

func qlEvalScanKey(node QLNode) (Record, int, error) {
	if node.Type == QL_UNINIT {
		return Record{}, 0, nil
	}
	var cmp int
	switch node.Type {
	case QL_CMP_EQ:
		cmp = CMP_GE
	case QL_CMP_GE:
		cmp = CMP_GE
	case QL_CMP_GT:
		cmp = CMP_GT
	case QL_CMP_LE:
		cmp = CMP_LE
	case QL_CMP_LT:
		cmp = CMP_LT
	default:
		return Record{}, 0, fmt.Errorf("điều kiện INDEX BY không hỗ trợ toán tử %d", node.Type)
	}
	if len(node.Kids) != 2 {
		return Record{}, 0, errors.New("điều kiện INDEX BY cần đúng 2 vế")
	}

	var colNodes []QLNode
	if node.Kids[0].Type == QL_TUP {
		colNodes = node.Kids[0].Kids
	} else {
		colNodes = []QLNode{node.Kids[0]}
	}
	var valNodes []QLNode
	if node.Kids[1].Type == QL_TUP {
		valNodes = node.Kids[1].Kids
	} else {
		valNodes = []QLNode{node.Kids[1]}
	}
	if len(colNodes) != len(valNodes) {
		return Record{}, 0, errors.New("số cột và số giá trị trong INDEX BY không khớp")
	}

	rec := Record{}
	for i := range colNodes {
		if colNodes[i].Type != QL_SYM {
			return Record{}, 0, errors.New("vế trái INDEX BY phải là tên cột")
		}
		ctx := QLEvalContex{}
		qlEval(&ctx, valNodes[i])
		if ctx.err != nil {
			return Record{}, 0, ctx.err
		}
		rec.Cols = append(rec.Cols, string(colNodes[i].Str))
		rec.Vals = append(rec.Vals, ctx.out)
	}
	return rec, cmp, nil
}

// qlScanInit chuyển đổi điều kiện INDEX BY của QLScan sang cấu hình Scanner chuẩn (Chương 14).
func qlScanInit(req *QLScan, sc *Scanner) (err error) {
	if sc.Key1, sc.Cmp1, err = qlEvalScanKey(req.Key1); err != nil {
		return err
	}
	if sc.Key2, sc.Cmp2, err = qlEvalScanKey(req.Key2); err != nil {
		return err
	}
	switch {
	case req.Key1.Type == QL_UNINIT && req.Key2.Type == QL_UNINIT:
		sc.Cmp1, sc.Cmp2 = CMP_GE, CMP_LE
	case req.Key1.Type == QL_CMP_EQ && req.Key2.Type == QL_UNINIT:
		sc.Key2 = sc.Key1
		sc.Cmp1, sc.Cmp2 = CMP_GE, CMP_LE
	case req.Key1.Type != QL_UNINIT && req.Key2.Type == QL_UNINIT:
		if sc.Cmp1 > 0 {
			sc.Cmp2 = CMP_LE
		} else {
			sc.Cmp2 = CMP_GE
		}
	}
	return nil
}

// RecordIter là giao diện pull-based iterator chuẩn Chương 14 (Volcano model).
type RecordIter interface {
	Valid() bool
	Next()
	Deref(*Record) error
}

// qlScanIter đọc từ Scanner và áp dụng FILTER, OFFSET, LIMIT theo luồng.
type qlScanIter struct {
	req *QLScan
	sc  Scanner
	idx int64
	end bool
	rec Record
	err error
}

func (it *qlScanIter) advance() {
	if it.end || it.err != nil {
		return
	}
	for it.sc.Valid() {
		var r Record
		it.sc.Deref(&r)
		it.sc.Next()

		if it.req.Filter.Type != QL_UNINIT {
			ctx := QLEvalContex{env: r}
			qlEval(&ctx, it.req.Filter)
			if ctx.err != nil {
				it.err = ctx.err
				it.end = true
				return
			}
			ok, err := qlEvalBool(ctx.out)
			if err != nil {
				it.err = err
				it.end = true
				return
			}
			if !ok {
				continue
			}
		}

		cur := it.idx
		it.idx++
		if cur < it.req.Offset {
			continue
		}
		if it.req.Limit <= 0 || cur-it.req.Offset >= it.req.Limit {
			it.end = true
			return
		}
		it.rec = r
		return
	}
	it.end = true
}

func (it *qlScanIter) Valid() bool {
	return !it.end || it.err != nil
}

func (it *qlScanIter) Next() {
	if it.err != nil {
		it.end = true
		return
	}
	it.advance()
}

func (it *qlScanIter) Deref(rec *Record) error {
	if it.err != nil {
		return it.err
	}
	*rec = it.rec
	return nil
}

// qlSelectIter biến đổi luồng bản ghi đầu vào bằng danh sách biểu thức SELECT.
type qlSelectIter struct {
	iter  RecordIter
	names []string
	exprs []QLNode
}

func (it *qlSelectIter) Valid() bool {
	return it.iter.Valid()
}

func (it *qlSelectIter) Next() {
	it.iter.Next()
}

func (it *qlSelectIter) Deref(rec *Record) error {
	var in Record
	if err := it.iter.Deref(&in); err != nil {
		return err
	}
	if len(it.exprs) == 1 && it.exprs[0].Type == QL_SYM && string(it.exprs[0].Str) == "*" {
		*rec = in
		return nil
	}
	vals, err := qlEvalMulti(in, it.exprs)
	if err != nil {
		return err
	}
	*rec = Record{Cols: append([]string(nil), it.names...), Vals: vals}
	return nil
}

func newQLScanIter(tx *DBTX, req *QLScan) (*qlScanIter, error) {
	it := &qlScanIter{req: req}
	if err := qlScanInit(req, &it.sc); err != nil {
		return nil, err
	}
	if err := tx.Scan(req.Table, &it.sc); err != nil {
		return nil, err
	}
	it.advance()
	return it, nil
}

// ExecSQL phân tích và thực thi câu lệnh SQL trên giao dịch DBTX hiện tại.
func (db *DB) ExecSQL(tx *DBTX, query string) ([]Record, error) {
	raw, err := ParseSQL(query)
	if err != nil {
		return nil, err
	}
	switch stmt := raw.(type) {
	case *QLCreateTable:
		tdef := stmt.Def
		return nil, tx.TableNew(&tdef)

	case *QLInsert:
		for _, exprRow := range stmt.Values {
			if len(exprRow) != len(stmt.Names) {
				return nil, errors.New("số cột và số giá trị INSERT không khớp")
			}
			vals, err := qlEvalMulti(Record{}, exprRow)
			if err != nil {
				return nil, err
			}
			rec := Record{Cols: append([]string(nil), stmt.Names...), Vals: vals}
			if _, err := tx.Set(stmt.Table, rec, stmt.Mode); err != nil {
				return nil, err
			}
		}
		return nil, nil

	case *QLSelect:
		scanIt, err := newQLScanIter(tx, &stmt.QLScan)
		if err != nil {
			return nil, err
		}
		selIt := &qlSelectIter{iter: scanIt, names: stmt.Names, exprs: stmt.Output}
		var out []Record
		for ; selIt.Valid(); selIt.Next() {
			var r Record
			if err := selIt.Deref(&r); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		return out, nil

	case *QLUpdate:
		scanIt, err := newQLScanIter(tx, &stmt.QLScan)
		if err != nil {
			return nil, err
		}
		var matched []Record
		for ; scanIt.Valid(); scanIt.Next() {
			var r Record
			if err := scanIt.Deref(&r); err != nil {
				return nil, err
			}
			matched = append(matched, r)
		}
		for _, orig := range matched {
			newVals, err := qlEvalMulti(orig, stmt.Values)
			if err != nil {
				return nil, err
			}
			updated := Record{
				Cols: append([]string(nil), orig.Cols...),
				Vals: append([]Value(nil), orig.Vals...),
			}
			for i, col := range stmt.Names {
				found := false
				for j, c := range updated.Cols {
					if c == col {
						updated.Vals[j] = newVals[i]
						found = true
						break
					}
				}
				if !found {
					return nil, fmt.Errorf("không tìm thấy cột %q trong UPDATE", col)
				}
			}
			if _, err := tx.Update(stmt.Table, updated); err != nil {
				return nil, err
			}
		}
		return nil, nil

	case *QLDelete:
		tdef := getTableDef(tx, stmt.Table)
		if tdef == nil {
			return nil, fmt.Errorf("không tìm thấy bảng: %s", stmt.Table)
		}
		scanIt, err := newQLScanIter(tx, &stmt.QLScan)
		if err != nil {
			return nil, err
		}
		var matched []Record
		for ; scanIt.Valid(); scanIt.Next() {
			var r Record
			if err := scanIt.Deref(&r); err != nil {
				return nil, err
			}
			matched = append(matched, r)
		}
		pkCols := tdef.Indexes[0]
		for _, orig := range matched {
			delRec := Record{Cols: append([]string(nil), pkCols...), Vals: make([]Value, len(pkCols))}
			for i, pkCol := range pkCols {
				v := orig.Get(pkCol)
				if v == nil {
					return nil, fmt.Errorf("thiếu cột khóa chính %q khi DELETE", pkCol)
				}
				delRec.Vals[i] = *v
			}
			if _, err := tx.Delete(stmt.Table, delRec); err != nil {
				return nil, err
			}
		}
		return nil, nil

	default:
		return nil, fmt.Errorf("câu lệnh chưa được hỗ trợ thực thi: %T", raw)
	}
}
