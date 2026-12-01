//go:build ignore

package byodb

type Scanner struct {
	Cmp1   int
	Cmp2   int
	Key1   Record
	Key2   Record
	db     *DB
	tdef   *TableDef
	index  int
	iter   *BIter
	keyEnd []byte
}

func (sc *Scanner) Valid() bool       { return false }
func (sc *Scanner) Next()             {}
func (sc *Scanner) Deref(rec *Record) {}

func (db *DB) Scan(table string, req *Scanner) error {
	return errNotImplemented
}
