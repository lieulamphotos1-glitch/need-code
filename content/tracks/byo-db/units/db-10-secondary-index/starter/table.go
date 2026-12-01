//go:build ignore

package byodb

const (
	TYPE_BYTES = 1
	TYPE_INT64 = 2
)

const TABLE_PREFIX_MIN = 100

type Value struct {
	Type uint32
	I64  int64
	Str  []byte
}

type Record struct {
	Cols []string
	Vals []Value
}

func (rec *Record) AddStr(col string, val []byte) *Record {
	rec.Cols = append(rec.Cols, col)
	rec.Vals = append(rec.Vals, Value{Type: TYPE_BYTES, Str: val})
	return rec
}

func (rec *Record) AddInt64(col string, val int64) *Record {
	rec.Cols = append(rec.Cols, col)
	rec.Vals = append(rec.Vals, Value{Type: TYPE_INT64, I64: val})
	return rec
}

func (rec *Record) Get(col string) *Value {
	for i, c := range rec.Cols {
		if c == col {
			return &rec.Vals[i]
		}
	}
	return nil
}

// TableDef (Ch10): nâng cấp sang Indexes (Indexes[0]=PK) và Prefixes.
type TableDef struct {
	Name     string
	Types    []uint32
	Cols     []string
	Indexes  [][]string
	Prefixes []uint32
}

var TDEF_META = &TableDef{
	Name:     "@meta",
	Types:    []uint32{TYPE_BYTES, TYPE_BYTES},
	Cols:     []string{"key", "val"},
	Indexes:  [][]string{{"key"}},
	Prefixes: []uint32{1},
}

var TDEF_TABLE = &TableDef{
	Name:     "@table",
	Types:    []uint32{TYPE_BYTES, TYPE_BYTES},
	Cols:     []string{"name", "def"},
	Indexes:  [][]string{{"name"}},
	Prefixes: []uint32{2},
}

type DB struct {
	Path   string
	kv     KV
	tables map[string]*TableDef
}

func (db *DB) Open() error                                  { return errNotImplemented }
func (db *DB) Close() error                                 { return nil }
func (db *DB) TableNew(tdef *TableDef) error                { return errNotImplemented }
func (db *DB) Get(table string, rec *Record) (bool, error)  { return false, errNotImplemented }
func (db *DB) Insert(table string, rec Record) (bool, error) { return false, errNotImplemented }
func (db *DB) Update(table string, rec Record) (bool, error) { return false, errNotImplemented }
func (db *DB) Upsert(table string, rec Record) (bool, error) { return false, errNotImplemented }
func (db *DB) Delete(table string, rec Record) (bool, error) { return false, errNotImplemented }
