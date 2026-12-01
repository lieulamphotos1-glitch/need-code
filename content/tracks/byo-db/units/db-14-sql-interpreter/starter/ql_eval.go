//go:build ignore

package byodb

import "errors"

// QLEvalContex giữ bản ghi đầu vào (env), kết quả (out) và lỗi (err) khi đánh giá QLNode (Chương 14).
type QLEvalContex struct {
	env Record
	out Value
	err error
}

// RecordIter là giao diện pull-based iterator chuẩn Chương 14 (Volcano model).
type RecordIter interface {
	Valid() bool
	Next()
	Deref(*Record) error
}

type qlScanIter struct {
	req *QLScan
	sc  Scanner
	idx int64
	end bool
	rec Record
	err error
}

type qlSelectIter struct {
	iter  RecordIter
	names []string
	exprs []QLNode
}

func qlEval(ctx *QLEvalContex, node QLNode) {
	ctx.err = errors.New("chưa cài đặt")
}

func qlScanInit(req *QLScan, sc *Scanner) error {
	return errors.New("chưa cài đặt")
}

// ExecSQL phân tích và thực thi câu lệnh SQL trên giao dịch DBTX hiện tại.
func (db *DB) ExecSQL(tx *DBTX, query string) ([]Record, error) {
	return nil, errors.New("chưa cài đặt")
}
