//go:build ignore

package byodb

const (
	FLAG_DELETED = byte(1)
	FLAG_UPDATED = byte(2)
)

type KVTX struct {
	db       *KV
	snapshot BTree
	pending  BTree
	version  uint64
	reads    []KeyRange
	done     bool
}

type CombinedIter struct {
	top     *BIter
	bot     *BIter
	dir     int
	tx      *KVTX
	readIdx int
}

func (it *CombinedIter) Valid() bool             { return false }
func (it *CombinedIter) Next()                   {}
func (it *CombinedIter) Prev()                   {}
func (it *CombinedIter) Deref() ([]byte, []byte) { return nil, nil }

func detectConflicts(kv *KV, tx *KVTX) bool { return false }

func (kv *KV) Begin(tx *KVTX)                       {}
func (kv *KV) Commit(tx *KVTX) error                { return errNotImplemented }
func (kv *KV) Abort(tx *KVTX)                       {}
func (tx *KVTX) Get(key []byte) ([]byte, bool)      { return nil, false }
func (tx *KVTX) Seek(key []byte, cmp int) *CombinedIter { return &CombinedIter{} }
func (tx *KVTX) Update(req *UpdateReq) bool         { return false }
func (tx *KVTX) Del(req *DeleteReq) bool            { return false }
