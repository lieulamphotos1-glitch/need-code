//go:build ignore

package byodb

const (
	CMP_GE = +3 // >=
	CMP_GT = +2 // >
	CMP_LT = -2 // <
	CMP_LE = -3 // <=
)

// BIter là iterator có trạng thái lưu đường đi từ gốc tới lá trên B+Tree.
type BIter struct {
	tree *BTree
	path []BNode
	pos  []uint16
}

func (iter *BIter) Valid() bool {
	return false
}

func (iter *BIter) Deref() ([]byte, []byte) {
	return nil, nil
}

func (iter *BIter) Next() {
}

func (iter *BIter) Prev() {
}

func (tree *BTree) SeekLE(key []byte) *BIter {
	return &BIter{tree: tree}
}

func (tree *BTree) Seek(key []byte, cmp int) *BIter {
	return &BIter{tree: tree}
}
