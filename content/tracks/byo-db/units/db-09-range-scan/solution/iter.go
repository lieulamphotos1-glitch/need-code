//go:build ignore

package byodb

import "bytes"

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

// Valid kiểm tra iterator đang trỏ tới một khóa thật hợp lệ (không vượt biên và không ở khóa sentinel rỗng).
func (iter *BIter) Valid() bool {
	if len(iter.path) == 0 {
		return false
	}
	last := len(iter.path) - 1
	if iter.pos[last] >= iter.path[last].nkeys() {
		return false
	}
	return len(iter.path[last].getKey(iter.pos[last])) > 0
}

// Deref trả về cặp (key, val) tại vị trí hiện tại của iterator.
func (iter *BIter) Deref() ([]byte, []byte) {
	assert(iter.Valid())
	last := len(iter.path) - 1
	node := iter.path[last]
	idx := iter.pos[last]
	return node.getKey(idx), node.getVal(idx)
}

func iterNext(iter *BIter, level int) bool {
	if iter.pos[level]+1 < iter.path[level].nkeys() {
		iter.pos[level]++
	} else if level > 0 {
		if !iterNext(iter, level-1) {
			return false
		}
	} else {
		last := len(iter.pos) - 1
		iter.pos[last] = iter.path[last].nkeys()
		return false
	}
	if level+1 < len(iter.pos) {
		node := iter.path[level]
		kid := BNode(iter.tree.get(node.getPtr(iter.pos[level])))
		iter.path[level+1] = kid
		iter.pos[level+1] = 0
	}
	return true
}

func iterPrev(iter *BIter, level int) bool {
	if iter.pos[level] > 0 {
		iter.pos[level]--
	} else if level > 0 {
		if !iterPrev(iter, level-1) {
			return false
		}
	} else {
		last := len(iter.pos) - 1
		iter.pos[last] = iter.path[last].nkeys()
		return false
	}
	if level+1 < len(iter.pos) {
		node := iter.path[level]
		kid := BNode(iter.tree.get(node.getPtr(iter.pos[level])))
		iter.path[level+1] = kid
		iter.pos[level+1] = kid.nkeys() - 1
	}
	return true
}

// Next dịch iterator sang khóa kế tiếp theo thứ tự tăng dần.
func (iter *BIter) Next() {
	if len(iter.path) == 0 {
		return
	}
	last := len(iter.path) - 1
	if iter.pos[last] >= iter.path[last].nkeys() {
		return
	}
	iterNext(iter, last)
}

// Prev dịch iterator về khóa liền trước theo thứ tự giảm dần.
func (iter *BIter) Prev() {
	if len(iter.path) == 0 {
		return
	}
	last := len(iter.path) - 1
	if iter.pos[last] >= iter.path[last].nkeys() {
		return
	}
	iterPrev(iter, last)
}

// SeekLE tìm vị trí lớn nhất có khóa <= key trên B+Tree.
func (tree *BTree) SeekLE(key []byte) *BIter {
	iter := &BIter{tree: tree}
	for ptr := tree.root; ptr != 0; {
		node := BNode(tree.get(ptr))
		idx := nodeLookupLE(node, key)
		iter.path = append(iter.path, node)
		iter.pos = append(iter.pos, idx)
		if node.btype() == BNODE_NODE {
			ptr = node.getPtr(idx)
		} else {
			ptr = 0
		}
	}
	return iter
}

// Seek định vị iterator tới khóa đầu tiên thỏa toán tử so sánh cmp (CMP_GE/GT/LE/LT).
func (tree *BTree) Seek(key []byte, cmp int) *BIter {
	iter := tree.SeekLE(key)
	if len(iter.path) == 0 {
		return iter
	}
	if !iter.Valid() {
		// Đang dừng tại khóa sentinel rỗng "" (nhỏ hơn mọi khóa thật)
		if cmp == CMP_GE || cmp == CMP_GT {
			iter.Next()
		}
		return iter
	}
	cur, _ := iter.Deref()
	c := bytes.Compare(cur, key)
	switch cmp {
	case CMP_LE:
		// SeekLE đã bảo đảm cur <= key
	case CMP_LT:
		if c == 0 {
			iter.Prev()
		}
	case CMP_GE:
		if c < 0 {
			iter.Next()
		}
	case CMP_GT:
		// cur <= key nên khóa kế tiếp chắc chắn > key
		iter.Next()
	default:
		panic("toán tử so sánh cmp không hợp lệ")
	}
	return iter
}

func cmpOK(key []byte, cmp int, ref []byte) bool {
	r := bytes.Compare(key, ref)
	switch cmp {
	case CMP_GE:
		return r >= 0
	case CMP_GT:
		return r > 0
	case CMP_LE:
		return r <= 0
	case CMP_LT:
		return r < 0
	default:
		panic("toán tử so sánh cmp không hợp lệ")
	}
}
