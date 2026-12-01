//go:build ignore

package byodb

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

const (
	TYPE_BYTES = 1 // chuỗi byte tùy ý
	TYPE_INT64 = 2 // số nguyên có dấu 64-bit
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
	cp := make([]byte, len(val))
	copy(cp, val)
	rec.Vals = append(rec.Vals, Value{Type: TYPE_BYTES, Str: cp})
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

// TableDef (Ch10): Indexes[0] là khóa chính, Indexes[1:] là các chỉ mục phụ.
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

func colIndex(tdef *TableDef, col string) int {
	return slices.Index(tdef.Cols, col)
}

func checkIndices(tdef *TableDef) error {
	if len(tdef.Indexes) == 0 || len(tdef.Indexes[0]) == 0 {
		return errors.New("bảng phải có ít nhất khóa chính Indexes[0]")
	}
	pk := tdef.Indexes[0]
	for i, idx := range tdef.Indexes {
		if len(idx) == 0 {
			return fmt.Errorf("chỉ mục thứ %d rỗng", i)
		}
		seen := make(map[string]bool, len(idx))
		for _, col := range idx {
			if colIndex(tdef, col) < 0 {
				return fmt.Errorf("cột chỉ mục %q không tồn tại trong bảng %q", col, tdef.Name)
			}
			if seen[col] {
				return fmt.Errorf("trùng cột %q trong chỉ mục %d", col, i)
			}
			seen[col] = true
		}
		if i > 0 {
			// Bổ sung các cột khóa chính còn thiếu vào cuối chỉ mục phụ để bảo đảm duy nhất
			full := append([]string(nil), idx...)
			for _, pkCol := range pk {
				if !seen[pkCol] {
					full = append(full, pkCol)
				}
			}
			tdef.Indexes[i] = full
		}
	}
	return nil
}

func tableNonPKCols(tdef *TableDef) []int {
	pk := tdef.Indexes[0]
	var out []int
	for i, col := range tdef.Cols {
		if !slices.Contains(pk, col) {
			out = append(out, i)
		}
	}
	return out
}

func extractCols(tdef *TableDef, row []Value, cols []string) []Value {
	out := make([]Value, len(cols))
	for i, col := range cols {
		ci := colIndex(tdef, col)
		assert(ci >= 0)
		out[i] = row[ci]
	}
	return out
}

func checkFullRecord(tdef *TableDef, rec Record) ([]Value, error) {
	if len(rec.Cols) != len(rec.Vals) || len(rec.Cols) != len(tdef.Cols) {
		return nil, fmt.Errorf("bản ghi bảng %q cần đúng %d cột, nhận %d", tdef.Name, len(tdef.Cols), len(rec.Cols))
	}
	values := make([]Value, len(tdef.Cols))
	seen := make([]bool, len(tdef.Cols))
	for i, col := range rec.Cols {
		ci := colIndex(tdef, col)
		if ci < 0 {
			return nil, fmt.Errorf("cột %q không tồn tại trong bảng %q", col, tdef.Name)
		}
		if seen[ci] {
			return nil, fmt.Errorf("trùng cột %q", col)
		}
		if rec.Vals[i].Type != tdef.Types[ci] {
			return nil, fmt.Errorf("sai kiểu dữ liệu ở cột %q", col)
		}
		seen[ci] = true
		values[ci] = rec.Vals[i]
	}
	return values, nil
}

func checkKeyRecord(tdef *TableDef, rec Record, keyCols []string) ([]Value, error) {
	if len(rec.Cols) != len(rec.Vals) || len(rec.Cols) != len(keyCols) {
		return nil, fmt.Errorf("cần đúng %d cột khóa, nhận %d", len(keyCols), len(rec.Cols))
	}
	vals := make([]Value, len(keyCols))
	seen := make([]bool, len(keyCols))
	for i, col := range rec.Cols {
		pos := slices.Index(keyCols, col)
		if pos < 0 {
			return nil, fmt.Errorf("cột %q không thuộc khóa %v", col, keyCols)
		}
		if seen[pos] {
			return nil, fmt.Errorf("trùng cột khóa %q", col)
		}
		ci := colIndex(tdef, col)
		if rec.Vals[i].Type != tdef.Types[ci] {
			return nil, fmt.Errorf("sai kiểu dữ liệu ở cột %q", col)
		}
		seen[pos] = true
		vals[pos] = rec.Vals[i]
	}
	return vals, nil
}

func decodeRowFromKV(tdef *TableDef, pkVals []Value, rawVal []byte) []Value {
	row := make([]Value, len(tdef.Cols))
	for i, pkCol := range tdef.Indexes[0] {
		row[colIndex(tdef, pkCol)] = pkVals[i]
	}
	nonPK := tableNonPKCols(tdef)
	nonPKVals := make([]Value, len(nonPK))
	for i, ci := range nonPK {
		nonPKVals[i].Type = tdef.Types[ci]
	}
	decodeValues(rawVal, nonPKVals)
	for i, ci := range nonPK {
		row[ci] = nonPKVals[i]
	}
	return row
}

func (db *DB) Open() error {
	db.kv.Path = db.Path
	db.tables = map[string]*TableDef{
		TDEF_META.Name:  TDEF_META,
		TDEF_TABLE.Name: TDEF_TABLE,
	}
	return db.kv.Open()
}

func (db *DB) Close() error {
	return db.kv.Close()
}

func getTableDef(db *DB, name string) *TableDef {
	if tdef, ok := db.tables[name]; ok {
		return tdef
	}
	rec := (&Record{}).AddStr("name", []byte(name))
	ok, err := dbGet(db, TDEF_TABLE, rec)
	if err != nil || !ok {
		return nil
	}
	tdef := &TableDef{}
	if err := json.Unmarshal(rec.Get("def").Str, tdef); err != nil {
		return nil
	}
	db.tables[name] = tdef
	return tdef
}

func dbGet(db *DB, tdef *TableDef, rec *Record) (bool, error) {
	pkVals, err := checkKeyRecord(tdef, *rec, tdef.Indexes[0])
	if err != nil {
		return false, err
	}
	key := encodeKey(nil, tdef.Prefixes[0], pkVals)
	val, ok := db.kv.Get(key)
	if !ok {
		return false, nil
	}
	row := decodeRowFromKV(tdef, pkVals, val)
	rec.Cols = append([]string(nil), tdef.Cols...)
	rec.Vals = row
	return true, nil
}

func dbUpdate(db *DB, tdef *TableDef, rec Record, mode int) (bool, error) {
	row, err := checkFullRecord(tdef, rec)
	if err != nil {
		return false, err
	}
	pkVals := extractCols(tdef, row, tdef.Indexes[0])
	nonPK := tableNonPKCols(tdef)
	nonPKVals := make([]Value, len(nonPK))
	for i, ci := range nonPK {
		nonPKVals[i] = row[ci]
	}

	key := encodeKey(nil, tdef.Prefixes[0], pkVals)
	val := encodeValues(nil, nonPKVals)
	req := UpdateReq{Key: key, Val: val, Mode: mode}
	if _, err := db.kv.Update(&req); err != nil {
		return false, err
	}
	if !req.Updated {
		return false, nil
	}

	// Duy trì đồng bộ các secondary index: xóa khóa cũ trước rồi chèn khóa mới
	if !req.Added && len(tdef.Indexes) > 1 {
		oldRow := decodeRowFromKV(tdef, pkVals, req.Old)
		for i := 1; i < len(tdef.Indexes); i++ {
			oldIdxVals := extractCols(tdef, oldRow, tdef.Indexes[i])
			oldIdxKey := encodeKey(nil, tdef.Prefixes[i], oldIdxVals)
			if _, err := db.kv.Del(oldIdxKey); err != nil {
				return false, err
			}
		}
	}
	for i := 1; i < len(tdef.Indexes); i++ {
		newIdxVals := extractCols(tdef, row, tdef.Indexes[i])
		newIdxKey := encodeKey(nil, tdef.Prefixes[i], newIdxVals)
		if _, err := db.kv.Update(&UpdateReq{Key: newIdxKey, Val: nil, Mode: MODE_UPSERT}); err != nil {
			return false, err
		}
	}
	return true, nil
}

func dbDelete(db *DB, tdef *TableDef, rec Record) (bool, error) {
	pkVals, err := checkKeyRecord(tdef, rec, tdef.Indexes[0])
	if err != nil {
		return false, err
	}
	key := encodeKey(nil, tdef.Prefixes[0], pkVals)
	oldVal, ok := db.kv.Get(key)
	if !ok {
		return false, nil
	}
	deleted, err := db.kv.Del(key)
	if err != nil || !deleted {
		return false, err
	}
	if len(tdef.Indexes) > 1 {
		oldRow := decodeRowFromKV(tdef, pkVals, oldVal)
		for i := 1; i < len(tdef.Indexes); i++ {
			idxVals := extractCols(tdef, oldRow, tdef.Indexes[i])
			idxKey := encodeKey(nil, tdef.Prefixes[i], idxVals)
			if _, err := db.kv.Del(idxKey); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}

func (db *DB) TableNew(tdef *TableDef) error {
	if tdef == nil || tdef.Name == "" || len(tdef.Cols) == 0 || len(tdef.Cols) != len(tdef.Types) {
		return errors.New("định nghĩa bảng TableDef không hợp lệ")
	}
	if err := checkIndices(tdef); err != nil {
		return err
	}
	if getTableDef(db, tdef.Name) != nil {
		return fmt.Errorf("bảng đã tồn tại: %s", tdef.Name)
	}

	prefix := uint32(TABLE_PREFIX_MIN)
	metaRec := (&Record{}).AddStr("key", []byte("next_prefix"))
	ok, err := dbGet(db, TDEF_META, metaRec)
	if err != nil {
		return err
	}
	if ok && len(metaRec.Get("val").Str) == 4 {
		prefix = binary.LittleEndian.Uint32(metaRec.Get("val").Str)
	}
	tdef.Prefixes = make([]uint32, len(tdef.Indexes))
	for i := range tdef.Indexes {
		tdef.Prefixes[i] = prefix + uint32(i)
	}

	var nextBuf [4]byte
	binary.LittleEndian.PutUint32(nextBuf[:], prefix+uint32(len(tdef.Indexes)))
	nextMeta := Record{}
	nextMeta.AddStr("key", []byte("next_prefix")).AddStr("val", nextBuf[:])
	if _, err := dbUpdate(db, TDEF_META, nextMeta, MODE_UPSERT); err != nil {
		return err
	}

	rawDef, err := json.Marshal(tdef)
	if err != nil {
		return err
	}
	tblRec := Record{}
	tblRec.AddStr("name", []byte(tdef.Name)).AddStr("def", rawDef)
	if _, err := dbUpdate(db, TDEF_TABLE, tblRec, MODE_INSERT_ONLY); err != nil {
		return err
	}
	cp := *tdef
	db.tables[tdef.Name] = &cp
	return nil
}

func (db *DB) Get(table string, rec *Record) (bool, error) {
	tdef := getTableDef(db, table)
	if tdef == nil {
		return false, fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbGet(db, tdef, rec)
}

func (db *DB) Insert(table string, rec Record) (bool, error) {
	tdef := getTableDef(db, table)
	if tdef == nil {
		return false, fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbUpdate(db, tdef, rec, MODE_INSERT_ONLY)
}

func (db *DB) Update(table string, rec Record) (bool, error) {
	tdef := getTableDef(db, table)
	if tdef == nil {
		return false, fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbUpdate(db, tdef, rec, MODE_UPDATE_ONLY)
}

func (db *DB) Upsert(table string, rec Record) (bool, error) {
	tdef := getTableDef(db, table)
	if tdef == nil {
		return false, fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbUpdate(db, tdef, rec, MODE_UPSERT)
}

func (db *DB) Delete(table string, rec Record) (bool, error) {
	tdef := getTableDef(db, table)
	if tdef == nil {
		return false, fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbDelete(db, tdef, rec)
}
