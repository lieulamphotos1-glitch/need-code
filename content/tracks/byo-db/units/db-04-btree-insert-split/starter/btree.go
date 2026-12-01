//go:build ignore

package byodb

// BTree biểu diễn một cây B+Tree Copy-on-Write tách rời khỏi lớp lưu trữ vật lý.
type BTree struct {
	root uint64
	get  func(uint64) []byte
	new  func([]byte) uint64
	del  func(uint64)
}

func nodeLookupLE(node BNode, key []byte) uint16 {
	return 0
}

func leafInsert(new BNode, old BNode, idx uint16, key []byte, val []byte) {
}

func leafUpdate(new BNode, old BNode, idx uint16, key []byte, val []byte) {
}

func nodeReplaceKidN(tree *BTree, new BNode, old BNode, idx uint16, kids ...BNode) {
}

func nodeSplit2(left BNode, right BNode, old BNode) {
}

func nodeSplit3(old BNode) (uint16, [3]BNode) {
	return 0, [3]BNode{}
}

func treeInsert(tree *BTree, node BNode, key []byte, val []byte) BNode {
	return nil
}

// Insert chèn hoặc cập nhật cặp (key, val) theo mô hình Copy-on-Write.
func (tree *BTree) Insert(key []byte, val []byte) {
}

// Get tra cứu giá trị gắn với key trong B+Tree.
func (tree *BTree) Get(key []byte) ([]byte, bool) {
	return nil, false
}
