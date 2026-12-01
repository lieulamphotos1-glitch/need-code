//go:build ignore

package byodb

import "errors"

// Scanner bọc BIter để quét khoảng dữ liệu theo khóa chính và giải mã thành Record.
type Scanner struct {
	Cmp1   int
	Cmp2   int
	Key1   Record
	Key2   Record
	tdef   *TableDef
	iter   *BIter
	keyEnd []byte
}

func (sc *Scanner) Valid() bool {
	return false
}

func (sc *Scanner) Next() {
}

func (sc *Scanner) Deref(rec *Record) {
}

func (db *DB) Scan(table string, req *Scanner) error {
	return errors.New("chưa cài đặt")
}
