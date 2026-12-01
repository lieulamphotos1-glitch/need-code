//go:build ignore

package byodb

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	TYPE_BYTES = 1 // chuỗi byte tùy ý
	TYPE_INT64 = 2 // số nguyên có dấu 64-bit
)

const TABLE_PREFIX_MIN = 100

// Value là một ô dữ liệu tagged union trong bảng quan hệ.
type Value struct {
	Type uint32
	I64  int64
	Str  []byte
}

// Record biểu diễn một hàng dữ liệu gồm danh sách tên cột và giá trị tương ứng.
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

// TableDef mô tả lược đồ bảng (Chương 08: khóa chính gồm PKeys cột đầu tiên).
type TableDef struct {
	Name   string
	Types  []uint32
	Cols   []string
	PKeys  int
	Prefix uint32
}

var TDEF_META = &TableDef{
	Prefix: 1,
	Name:   "@meta",
	Types:  []uint32{TYPE_BYTES, TYPE_BYTES},
	Cols:   []string{"key", "val"},
	PKeys:  1,
}

var TDEF_TABLE = &TableDef{
	Prefix: 2,
	Name:   "@table",
	Types:  []uint32{TYPE_BYTES, TYPE_BYTES},
	Cols:   []string{"name", "def"},
	PKeys:  1,
}

// DB là tầng quản lý bảng quan hệ bọc quanh kho KV bền vững.
type DB struct {
	Path   string
	kv     KV
	tables map[string]*TableDef
}

// Biến hàm nội bộ cho phép db-09 gắn bộ mã hóa bảo toàn thứ tự (encode.go) mà không phải ghi đè table.go.
var (
	tableEncodeKey    = encodeKeyRow
	tableEncodeValues = encodeValsRow
	tableDecodeValues = decodeValsRow
)

func encodeValsRow(out []byte, vals []Value) []byte {
	for _, v := range vals {
		switch v.Type {
		case TYPE_INT64:
			var buf [8]byte
			binary.LittleEndian.PutUint64(buf[:], uint64(v.I64))
			out = append(out, buf[:]...)
		case TYPE_BYTES:
			var lenBuf [4]byte
			binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(v.Str)))
			out = append(out, lenBuf[:]...)
			out = append(out, v.Str...)
		default:
			panic("kiểu giá trị không hợp lệ")
		}
	}
	return out
}

func encodeKeyRow(out []byte, prefix uint32, vals []Value) []byte {
	var pbuf [4]byte
	binary.BigEndian.PutUint32(pbuf[:], prefix)
	out = append(out, pbuf[:]...)
	return encodeValsRow(out, vals)
}

func decodeValsRow(in []byte, out []Value) {
	pos := 0
	for i := range out {
		switch out[i].Type {
		case TYPE_INT64:
			assert(pos+8 <= len(in))
			out[i].I64 = int64(binary.LittleEndian.Uint64(in[pos : pos+8]))
			pos += 8
		case TYPE_BYTES:
			assert(pos+4 <= len(in))
			n := int(binary.LittleEndian.Uint32(in[pos : pos+4]))
			pos += 4
			assert(pos+n <= len(in))
			cp := make([]byte, n)
			copy(cp, in[pos:pos+n])
			out[i].Str = cp
			pos += n
		default:
			panic("kiểu giá trị không hợp lệ")
		}
	}
}

func checkRecord(tdef *TableDef, rec Record, n int) ([]Value, error) {
	if len(rec.Cols) != len(rec.Vals) {
		return nil, errors.New("số lượng tên cột và giá trị không khớp")
	}
	if len(rec.Cols) != n {
		return nil, fmt.Errorf("kỳ vọng đúng %d cột, nhận %d", n, len(rec.Cols))
	}
	values := make([]Value, len(tdef.Cols))
	seen := make([]bool, n)
	for i, col := range rec.Cols {
		idx := -1
		for j := 0; j < n; j++ {
			if tdef.Cols[j] == col {
				idx = j
				break
			}
		}
		if idx < 0 {
			return nil, fmt.Errorf("cột %q không hợp lệ cho bảng %q", col, tdef.Name)
		}
		if seen[idx] {
			return nil, fmt.Errorf("trùng lặp cột %q", col)
		}
		if rec.Vals[i].Type != tdef.Types[idx] {
			return nil, fmt.Errorf("sai kiểu dữ liệu ở cột %q", col)
		}
		seen[idx] = true
		values[idx] = rec.Vals[i]
	}
	for j := 0; j < n; j++ {
		if !seen[j] {
			return nil, fmt.Errorf("thiếu cột bắt buộc %q", tdef.Cols[j])
		}
	}
	return values, nil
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
	values, err := checkRecord(tdef, *rec, tdef.PKeys)
	if err != nil {
		return false, err
	}
	key := tableEncodeKey(nil, tdef.Prefix, values[:tdef.PKeys])
	val, ok := db.kv.Get(key)
	if !ok {
		return false, nil
	}
	for i := tdef.PKeys; i < len(tdef.Cols); i++ {
		values[i].Type = tdef.Types[i]
	}
	tableDecodeValues(val, values[tdef.PKeys:])
	rec.Cols = append([]string(nil), tdef.Cols...)
	rec.Vals = values
	return true, nil
}

func dbUpdate(db *DB, tdef *TableDef, rec Record, mode int) (bool, error) {
	values, err := checkRecord(tdef, rec, len(tdef.Cols))
	if err != nil {
		return false, err
	}
	key := tableEncodeKey(nil, tdef.Prefix, values[:tdef.PKeys])
	val := tableEncodeValues(nil, values[tdef.PKeys:])
	return db.kv.Update(&UpdateReq{Key: key, Val: val, Mode: mode})
}

func dbDelete(db *DB, tdef *TableDef, rec Record) (bool, error) {
	values, err := checkRecord(tdef, rec, tdef.PKeys)
	if err != nil {
		return false, err
	}
	key := tableEncodeKey(nil, tdef.Prefix, values[:tdef.PKeys])
	return db.kv.Del(key)
}

func (db *DB) TableNew(tdef *TableDef) error {
	if tdef == nil || tdef.Name == "" || len(tdef.Cols) == 0 || len(tdef.Cols) != len(tdef.Types) {
		return errors.New("định nghĩa bảng TableDef không hợp lệ")
	}
	if tdef.PKeys <= 0 || tdef.PKeys > len(tdef.Cols) {
		return errors.New("số cột khóa chính PKeys không hợp lệ")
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
	tdef.Prefix = prefix

	var nextBuf [4]byte
	binary.LittleEndian.PutUint32(nextBuf[:], prefix+1)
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
