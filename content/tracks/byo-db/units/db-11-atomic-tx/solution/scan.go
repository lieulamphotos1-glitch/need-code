//go:build ignore

package byodb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
)

// kvIter trừu tượng hóa iterator KV (thỏa bởi *BIter ở Ch11 và *CombinedIter ở Ch12).
type kvIter interface {
	Valid() bool
	Next()
	Prev()
	Deref() ([]byte, []byte)
}

// Scanner (Ch11): quét dữ liệu bên trong một transaction DBTX.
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

func (sc *Scanner) Valid() bool {
	if sc.iter == nil || !sc.iter.Valid() {
		return false
	}
	key, _ := sc.iter.Deref()
	if len(key) < 4 || binary.BigEndian.Uint32(key[:4]) != sc.tdef.Prefixes[sc.index] {
		return false
	}
	return cmpOK(key, sc.Cmp2, sc.keyEnd)
}

func (sc *Scanner) Next() {
	assert(sc.Valid())
	if sc.Cmp1 > 0 {
		sc.iter.Next()
	} else {
		sc.iter.Prev()
	}
}

func (sc *Scanner) Deref(rec *Record) {
	assert(sc.Valid())
	key, val := sc.iter.Deref()
	tdef := sc.tdef
	idxCols := tdef.Indexes[sc.index]
	idxVals := make([]Value, len(idxCols))
	for i, col := range idxCols {
		idxVals[i].Type = tdef.Types[colIndex(tdef, col)]
	}
	decodeValues(key[4:], idxVals)

	if sc.index == 0 {
		row := decodeRowFromKV(tdef, idxVals, val)
		rec.Cols = append([]string(nil), tdef.Cols...)
		rec.Vals = row
		return
	}

	pkCols := tdef.Indexes[0]
	pkRec := Record{Cols: append([]string(nil), pkCols...), Vals: make([]Value, len(pkCols))}
	for i, pkCol := range pkCols {
		pos := slices.Index(idxCols, pkCol)
		assert(pos >= 0)
		pkRec.Vals[i] = idxVals[pos]
	}
	ok, err := dbGet(sc.tx, tdef, &pkRec)
	assert(err == nil && ok)
	*rec = pkRec
}

func checkScanDirection(cmp1, cmp2 int) error {
	forward := (cmp1 == CMP_GE || cmp1 == CMP_GT) && (cmp2 == CMP_LE || cmp2 == CMP_LT)
	backward := (cmp1 == CMP_LE || cmp1 == CMP_LT) && (cmp2 == CMP_GE || cmp2 == CMP_GT)
	if !forward && !backward {
		return fmt.Errorf("cặp toán tử khoảng không hợp lệ: Cmp1=%d, Cmp2=%d", cmp1, cmp2)
	}
	return nil
}

func checkIndexPrefix(tdef *TableDef, rec Record, idxCols []string) ([]Value, error) {
	if len(rec.Cols) != len(rec.Vals) {
		return nil, errors.New("số cột và số giá trị trong khóa quét không khớp")
	}
	if len(rec.Cols) > len(idxCols) {
		return nil, fmt.Errorf("số cột khóa quét (%d) vượt quá chỉ mục (%d)", len(rec.Cols), len(idxCols))
	}
	for i, col := range rec.Cols {
		if idxCols[i] != col {
			return nil, fmt.Errorf("cột khóa quét %q không khớp tiền tố chỉ mục %v", col, idxCols)
		}
		ci := colIndex(tdef, col)
		if rec.Vals[i].Type != tdef.Types[ci] {
			return nil, fmt.Errorf("sai kiểu dữ liệu ở cột %q", col)
		}
	}
	return rec.Vals, nil
}

func dbScan(tx *DBTX, tdef *TableDef, req *Scanner) error {
	if req == nil {
		return errors.New("Scanner không được nil")
	}
	if err := checkScanDirection(req.Cmp1, req.Cmp2); err != nil {
		return err
	}
	isCovered := func(index []string) bool {
		k1 := req.Key1.Cols
		k2 := req.Key2.Cols
		ok1 := len(index) >= len(k1) && slices.Equal(index[:len(k1)], k1)
		ok2 := len(index) >= len(k2) && slices.Equal(index[:len(k2)], k2)
		return ok1 && ok2
	}
	idxNo := slices.IndexFunc(tdef.Indexes, isCovered)
	if idxNo < 0 {
		return fmt.Errorf("không có chỉ mục nào phủ truy vấn Key1=%v Key2=%v", req.Key1.Cols, req.Key2.Cols)
	}

	vals1, err := checkIndexPrefix(tdef, req.Key1, tdef.Indexes[idxNo])
	if err != nil {
		return fmt.Errorf("Key1 không hợp lệ: %w", err)
	}
	vals2, err := checkIndexPrefix(tdef, req.Key2, tdef.Indexes[idxNo])
	if err != nil {
		return fmt.Errorf("Key2 không hợp lệ: %w", err)
	}

	prefix := tdef.Prefixes[idxNo]
	keyStart := encodeKeyPartial(nil, prefix, vals1, req.Cmp1)
	keyEnd := encodeKeyPartial(nil, prefix, vals2, req.Cmp2)

	req.tx = tx
	req.tdef = tdef
	req.index = idxNo
	req.keyEnd = keyEnd
	req.iter = tx.kv.Seek(keyStart, req.Cmp1)
	return nil
}

func (tx *DBTX) Scan(table string, req *Scanner) error {
	tdef := getTableDef(tx, table)
	if tdef == nil {
		return fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	return dbScan(tx, tdef, req)
}
