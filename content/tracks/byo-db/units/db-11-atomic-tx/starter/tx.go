//go:build ignore

package byodb

// KVTX là transaction nguyên tử tầng KV (Ch11).
type KVTX struct {
	db   *KV
	meta []byte
	done bool
}

func (kv *KV) Begin(tx *KVTX)                       {}
func (kv *KV) Commit(tx *KVTX) error                { return errNotImplemented }
func (kv *KV) Abort(tx *KVTX)                       {}
func (tx *KVTX) Get(key []byte) ([]byte, bool)      { return nil, false }
func (tx *KVTX) Seek(key []byte, cmp int) *BIter    { return &BIter{} }
func (tx *KVTX) Update(req *UpdateReq) bool         { return false }
func (tx *KVTX) Del(req *DeleteReq) bool            { return false }
