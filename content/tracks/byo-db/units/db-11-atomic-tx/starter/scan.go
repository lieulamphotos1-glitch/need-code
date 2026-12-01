//go:build ignore

package byodb

type kvIter interface {
	Valid() bool
	Next()
	Prev()
	Deref() ([]byte, []byte)
}

type Scanner struct {
	Cmp1   int
	Cmp2   int
	Key1   Record
	Key2   Record
	tx     *DBTX
	tdef   *TableDef
	index  int
	iter   kvIter
	keyEnd []byte
}

func (sc *Scanner) Valid() bool       { return false }
func (sc *Scanner) Next()             {}
func (sc *Scanner) Deref(rec *Record) {}

func (tx *DBTX) Scan(table string, req *Scanner) error {
	return errNotImplemented
}
