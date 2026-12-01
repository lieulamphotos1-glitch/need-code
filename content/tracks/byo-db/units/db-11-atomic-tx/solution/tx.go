//go:build ignore

package byodb

// KVTX là một transaction nguyên tử ở tầng KV (Chương 11).
type KVTX struct {
	db   *KV
	meta []byte
	done bool
}

// Begin khởi tạo giao dịch mới bằng cách chụp lại Meta Page hiện tại để phục vụ rollback.
func (kv *KV) Begin(tx *KVTX) {
	tx.db = kv
	tx.meta = saveMeta(kv)
	tx.done = false
}

// Commit ghi toàn bộ cập nhật xuống đĩa nguyên tử qua updateOrRevert.
func (kv *KV) Commit(tx *KVTX) error {
	if tx.done {
		return nil
	}
	tx.done = true
	return updateOrRevert(kv, tx.meta)
}

// Abort hủy bỏ toàn bộ cập nhật chưa commit trong bộ nhớ (an toàn khi gọi lặp lại qua defer).
func (kv *KV) Abort(tx *KVTX) {
	if tx.done || tx.db == nil {
		return
	}
	tx.done = true
	loadMeta(kv, tx.meta)
	kv.page.nappend = 0
	kv.page.updates = make(map[uint64][]byte)
}

func (tx *KVTX) Get(key []byte) ([]byte, bool) {
	return tx.db.tree.Get(key)
}

func (tx *KVTX) Seek(key []byte, cmp int) *BIter {
	return tx.db.tree.Seek(key, cmp)
}

func (tx *KVTX) Update(req *UpdateReq) bool {
	return tx.db.tree.Update(req)
}

func (tx *KVTX) Del(req *DeleteReq) bool {
	return tx.db.tree.Delete(req)
}
