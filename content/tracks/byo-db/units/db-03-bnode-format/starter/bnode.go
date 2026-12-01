//go:build ignore

package byodb

const (
	HEADER             = 4
	BTREE_PAGE_SIZE    = 4096
	BTREE_MAX_KEY_SIZE = 1000
	BTREE_MAX_VAL_SIZE = 3000
)

const (
	BNODE_NODE = 1 // nút nội không lưu value
	BNODE_LEAF = 2 // nút lá lưu cặp key-value
)

// BNode là lát cắt byte phẳng đại diện cho một trang 4KB của B+Tree.
type BNode []byte

func assert(cond bool) {
	if !cond {
		panic("assertion failure")
	}
}

func (node BNode) btype() uint16 {
	return 0
}

func (node BNode) nkeys() uint16 {
	return 0
}

func (node BNode) setHeader(btype uint16, nkeys uint16) {
}

func (node BNode) getPtr(idx uint16) uint64 {
	return 0
}

func (node BNode) setPtr(idx uint16, val uint64) {
}

func offsetPos(node BNode, idx uint16) uint16 {
	return 0
}

func (node BNode) getOffset(idx uint16) uint16 {
	return 0
}

func (node BNode) setOffset(idx uint16, offset uint16) {
}

func (node BNode) kvPos(idx uint16) uint16 {
	return 0
}

func (node BNode) getKey(idx uint16) []byte {
	return nil
}

func (node BNode) getVal(idx uint16) []byte {
	return nil
}

func (node BNode) nbytes() uint16 {
	return 0
}

func nodeAppendKV(new BNode, idx uint16, ptr uint64, key []byte, val []byte) {
}

func nodeAppendRange(new BNode, old BNode, dstNew uint16, srcOld uint16, n uint16) {
}
