//go:build ignore

package byodb

import "bytes"

const (
	MODE_UPSERT      = 0
	MODE_UPDATE_ONLY = 1
	MODE_INSERT_ONLY = 2
)

type UpdateReq struct {
	tree    *BTree
	Added   bool
	Updated bool
	Old     []byte
	Key     []byte
	Val     []byte
	Mode    int
}

// DeleteReq (Ch11): trả về giá trị cũ trong Old khi xóa khóa.
type DeleteReq struct {
	tree *BTree
	Key  []byte
	Old  []byte
}

type BTree struct {
	root uint64
	get  func(uint64) []byte
	new  func([]byte) uint64
	del  func(uint64)
}

func nodeLookupLE(node BNode, key []byte) uint16 {
	nkeys := node.nkeys()
	found := uint16(0)
	for i := uint16(1); i < nkeys; i++ {
		cmp := bytes.Compare(node.getKey(i), key)
		if cmp <= 0 {
			found = i
		}
		if cmp >= 0 {
			break
		}
	}
	return found
}

func (tree *BTree) Update(req *UpdateReq) bool { return false }
func (tree *BTree) Insert(key, val []byte)     {}
func (tree *BTree) Get(key []byte) ([]byte, bool) {
	return nil, false
}
func (tree *BTree) Delete(req *DeleteReq) bool { return false }
