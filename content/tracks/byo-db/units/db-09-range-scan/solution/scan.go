//go:build ignore

package byodb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
)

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

// Valid kiểm tra vị trí hiện tại có nằm trong khoảng [Key1, Key2] và cùng tiền tố bảng hay không.
func (sc *Scanner) Valid() bool {
	if sc.iter == nil || !sc.iter.Valid() {
		return false
	}
	key, _ := sc.iter.Deref()
	if len(key) < 4 || binary.BigEndian.Uint32(key[:4]) != sc.tdef.Prefix {
		return false
	}
	return cmpOK(key, sc.Cmp2, sc.keyEnd)
}

// Next dịch Scanner theo chiều của Cmp1 (tăng nếu Cmp1 > 0, giảm nếu Cmp1 < 0).
func (sc *Scanner) Next() {
	assert(sc.Valid())
	if sc.Cmp1 > 0 {
		sc.iter.Next()
	} else {
		sc.iter.Prev()
	}
}

// Deref giải mã hàng hiện tại từ cặp KV vào rec.
func (sc *Scanner) Deref(rec *Record) {
	assert(sc.Valid())
	key, val := sc.iter.Deref()
	tdef := sc.tdef
	values := make([]Value, len(tdef.Cols))
	for i, typ := range tdef.Types {
		values[i].Type = typ
	}
	decodeValues(key[4:], values[:tdef.PKeys])
	decodeValues(val, values[tdef.PKeys:])
	rec.Cols = append([]string(nil), tdef.Cols...)
	rec.Vals = values
}

func checkScanDirection(cmp1, cmp2 int) error {
	forward := (cmp1 == CMP_GE || cmp1 == CMP_GT) && (cmp2 == CMP_LE || cmp2 == CMP_LT)
	backward := (cmp1 == CMP_LE || cmp1 == CMP_LT) && (cmp2 == CMP_GE || cmp2 == CMP_GT)
	if !forward && !backward {
		return fmt.Errorf("cặp toán tử khoảng không hợp lệ: Cmp1=%d, Cmp2=%d", cmp1, cmp2)
	}
	return nil
}

// Scan khởi tạo Scanner quét theo khoảng khóa chính của bảng.
func (db *DB) Scan(table string, req *Scanner) error {
	if req == nil {
		return errors.New("Scanner không được nil")
	}
	tdef := getTableDef(db, table)
	if tdef == nil {
		return fmt.Errorf("không tìm thấy bảng: %s", table)
	}
	if err := checkScanDirection(req.Cmp1, req.Cmp2); err != nil {
		return err
	}
	vals1, err := checkRecord(tdef, req.Key1, tdef.PKeys)
	if err != nil {
		return fmt.Errorf("Key1 không hợp lệ: %w", err)
	}
	vals2, err := checkRecord(tdef, req.Key2, tdef.PKeys)
	if err != nil {
		return fmt.Errorf("Key2 không hợp lệ: %w", err)
	}

	keyStart := encodeKey(nil, tdef.Prefix, vals1[:tdef.PKeys])
	keyEnd := encodeKey(nil, tdef.Prefix, vals2[:tdef.PKeys])
	// Nếu biên trái > biên phải (với chiều tăng) hoặc ngược lại, vẫn cho Seek chạy và Valid() sẽ trả false
	_ = bytes.Compare(keyStart, keyEnd)

	req.tdef = tdef
	req.keyEnd = keyEnd
	req.iter = db.kv.tree.Seek(keyStart, req.Cmp1)
	return nil
}
