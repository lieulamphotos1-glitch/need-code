//go:build ignore

package byodb

import (
	"bytes"
	"slices"
)

const (
	MODE_UPSERT      = 0 // chèn mới hoặc ghi đè
	MODE_UPDATE_ONLY = 1 // chỉ cập nhật khóa đã tồn tại
	MODE_INSERT_ONLY = 2 // chỉ chèn khóa mới
)

// UpdateReq đóng gói tham số và kết quả của thao tác cập nhật có chế độ trên BTree (Ch10 thêm Updated, Old).
type UpdateReq struct {
	tree    *BTree
	Added   bool   // vừa thêm khóa mới
	Updated bool   // đã thêm mới hoặc cập nhật khóa cũ
	Old     []byte // giá trị cũ trước khi cập nhật (để dọn secondary index)
	Key     []byte
	Val     []byte
	Mode    int
}

// BTree biểu diễn một cây B+Tree Copy-on-Write tách rời khỏi lớp lưu trữ vật lý.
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

func leafInsert(new BNode, old BNode, idx uint16, key []byte, val []byte) {
	new.setHeader(BNODE_LEAF, old.nkeys()+1)
	nodeAppendRange(new, old, 0, 0, idx)
	nodeAppendKV(new, idx, 0, key, val)
	nodeAppendRange(new, old, idx+1, idx, old.nkeys()-idx)
}

func leafUpdate(new BNode, old BNode, idx uint16, key []byte, val []byte) {
	new.setHeader(BNODE_LEAF, old.nkeys())
	nodeAppendRange(new, old, 0, 0, idx)
	nodeAppendKV(new, idx, 0, key, val)
	nodeAppendRange(new, old, idx+1, idx+1, old.nkeys()-(idx+1))
}

func nodeReplaceKidN(tree *BTree, new BNode, old BNode, idx uint16, kids ...BNode) {
	inc := uint16(len(kids))
	new.setHeader(BNODE_NODE, old.nkeys()+inc-1)
	nodeAppendRange(new, old, 0, 0, idx)
	for i, node := range kids {
		nodeAppendKV(new, idx+uint16(i), tree.new(node), node.getKey(0), nil)
	}
	nodeAppendRange(new, old, idx+inc, idx+1, old.nkeys()-(idx+1))
}

func nodeSplit2(left BNode, right BNode, old BNode) {
	nkeys := old.nkeys()
	assert(nkeys >= 2)
	leftBytes := func(nl uint16) uint32 {
		return uint32(HEADER) + 10*uint32(nl) + uint32(old.getOffset(nl))
	}
	rightBytes := func(nl uint16) uint32 {
		return uint32(HEADER) + 10*uint32(nkeys-nl) + uint32(old.getOffset(nkeys)-old.getOffset(nl))
	}

	nleft := nkeys / 2
	for nleft > 1 && leftBytes(nleft) > BTREE_PAGE_SIZE && rightBytes(nleft-1) <= BTREE_PAGE_SIZE {
		nleft--
	}
	for nleft < nkeys-1 && rightBytes(nleft) > BTREE_PAGE_SIZE {
		nleft++
	}
	assert(rightBytes(nleft) <= BTREE_PAGE_SIZE)

	left.setHeader(old.btype(), nleft)
	nodeAppendRange(left, old, 0, 0, nleft)
	right.setHeader(old.btype(), nkeys-nleft)
	nodeAppendRange(right, old, 0, nleft, nkeys-nleft)
}

func nodeSplit3(old BNode) (uint16, [3]BNode) {
	if old.nbytes() <= BTREE_PAGE_SIZE {
		page := BNode(make([]byte, BTREE_PAGE_SIZE))
		copy(page, old[:old.nbytes()])
		return 1, [3]BNode{page}
	}
	left := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
	right := BNode(make([]byte, BTREE_PAGE_SIZE))
	nodeSplit2(left, right, old)
	if left.nbytes() <= BTREE_PAGE_SIZE {
		leftFit := BNode(make([]byte, BTREE_PAGE_SIZE))
		copy(leftFit, left[:left.nbytes()])
		return 2, [3]BNode{leftFit, right}
	}
	leftleft := BNode(make([]byte, BTREE_PAGE_SIZE))
	middle := BNode(make([]byte, BTREE_PAGE_SIZE))
	nodeSplit2(leftleft, middle, left)
	assert(leftleft.nbytes() <= BTREE_PAGE_SIZE)
	return 3, [3]BNode{leftleft, middle, right}
}

func treeUpdate(req *UpdateReq, node BNode) BNode {
	idx := nodeLookupLE(node, req.Key)
	switch node.btype() {
	case BNODE_LEAF:
		if bytes.Equal(req.Key, node.getKey(idx)) {
			if req.Mode == MODE_INSERT_ONLY {
				return BNode{}
			}
			req.Old = slices.Clone(node.getVal(idx))
			req.Updated = true
			new := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
			leafUpdate(new, node, idx, req.Key, req.Val)
			return new
		}
		if req.Mode == MODE_UPDATE_ONLY {
			return BNode{}
		}
		req.Added = true
		req.Updated = true
		new := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
		leafInsert(new, node, idx+1, req.Key, req.Val)
		return new
	case BNODE_NODE:
		kptr := node.getPtr(idx)
		knode := treeUpdate(req, req.tree.get(kptr))
		if len(knode) == 0 {
			return BNode{}
		}
		nsplit, split := nodeSplit3(knode)
		req.tree.del(kptr)
		new := BNode(make([]byte, 2*BTREE_PAGE_SIZE))
		nodeReplaceKidN(req.tree, new, node, idx, split[:nsplit]...)
		return new
	default:
		panic("bad node!")
	}
}

// Update cập nhật khóa theo chế độ và ghi nhận trạng thái Added, Updated, Old.
func (tree *BTree) Update(req *UpdateReq) bool {
	assert(len(req.Key) != 0)
	assert(len(req.Key) <= BTREE_MAX_KEY_SIZE)
	assert(len(req.Val) <= BTREE_MAX_VAL_SIZE)

	req.tree = tree
	req.Added = false
	req.Updated = false
	req.Old = nil

	if tree.root == 0 {
		if req.Mode == MODE_UPDATE_ONLY {
			return false
		}
		root := BNode(make([]byte, BTREE_PAGE_SIZE))
		root.setHeader(BNODE_LEAF, 2)
		nodeAppendKV(root, 0, 0, nil, nil)
		nodeAppendKV(root, 1, 0, req.Key, req.Val)
		tree.root = tree.new(root)
		req.Added = true
		req.Updated = true
		return true
	}

	node := treeUpdate(req, tree.get(tree.root))
	if len(node) == 0 {
		return false
	}
	nsplit, split := nodeSplit3(node)
	tree.del(tree.root)
	if nsplit > 1 {
		root := BNode(make([]byte, BTREE_PAGE_SIZE))
		root.setHeader(BNODE_NODE, nsplit)
		for i, knode := range split[:nsplit] {
			ptr, k := tree.new(knode), knode.getKey(0)
			nodeAppendKV(root, uint16(i), ptr, k, nil)
		}
		tree.root = tree.new(root)
	} else {
		tree.root = tree.new(split[0])
	}
	return true
}

func (tree *BTree) Insert(key []byte, val []byte) {
	tree.Update(&UpdateReq{Key: key, Val: val, Mode: MODE_UPSERT})
}

func (tree *BTree) Get(key []byte) ([]byte, bool) {
	if tree.root == 0 || len(key) == 0 {
		return nil, false
	}
	ptr := tree.root
	for {
		node := BNode(tree.get(ptr))
		idx := nodeLookupLE(node, key)
		switch node.btype() {
		case BNODE_LEAF:
			if bytes.Equal(node.getKey(idx), key) {
				out := make([]byte, len(node.getVal(idx)))
				copy(out, node.getVal(idx))
				return out, true
			}
			return nil, false
		case BNODE_NODE:
			ptr = node.getPtr(idx)
		default:
			panic("bad node!")
		}
	}
}

func leafDelete(new BNode, old BNode, idx uint16) {
	new.setHeader(BNODE_LEAF, old.nkeys()-1)
	nodeAppendRange(new, old, 0, 0, idx)
	nodeAppendRange(new, old, idx, idx+1, old.nkeys()-(idx+1))
}

func nodeMerge(new BNode, left BNode, right BNode) {
	new.setHeader(left.btype(), left.nkeys()+right.nkeys())
	nodeAppendRange(new, left, 0, 0, left.nkeys())
	nodeAppendRange(new, right, left.nkeys(), 0, right.nkeys())
}

func nodeReplace2Kid(new BNode, old BNode, idx uint16, ptr uint64, key []byte) {
	new.setHeader(BNODE_NODE, old.nkeys()-1)
	nodeAppendRange(new, old, 0, 0, idx)
	nodeAppendKV(new, idx, ptr, key, nil)
	nodeAppendRange(new, old, idx+1, idx+2, old.nkeys()-(idx+2))
}

func shouldMerge(tree *BTree, node BNode, idx uint16, updated BNode) (int, BNode) {
	if updated.nbytes() > BTREE_PAGE_SIZE/4 {
		return 0, BNode{}
	}
	if idx > 0 {
		sibling := BNode(tree.get(node.getPtr(idx - 1)))
		if sibling.nbytes()+updated.nbytes()-HEADER <= BTREE_PAGE_SIZE {
			return -1, sibling
		}
	}
	if idx+1 < node.nkeys() {
		sibling := BNode(tree.get(node.getPtr(idx + 1)))
		if sibling.nbytes()+updated.nbytes()-HEADER <= BTREE_PAGE_SIZE {
			return +1, sibling
		}
	}
	return 0, BNode{}
}

func nodeDelete(tree *BTree, node BNode, idx uint16, key []byte) BNode {
	kptr := node.getPtr(idx)
	updated := treeDelete(tree, tree.get(kptr), key)
	if len(updated) == 0 {
		return BNode{}
	}
	tree.del(kptr)

	new := BNode(make([]byte, BTREE_PAGE_SIZE))
	mergeDir, sibling := shouldMerge(tree, node, idx, updated)
	switch {
	case mergeDir < 0:
		merged := BNode(make([]byte, BTREE_PAGE_SIZE))
		nodeMerge(merged, sibling, updated)
		tree.del(node.getPtr(idx - 1))
		nodeReplace2Kid(new, node, idx-1, tree.new(merged), merged.getKey(0))
	case mergeDir > 0:
		merged := BNode(make([]byte, BTREE_PAGE_SIZE))
		nodeMerge(merged, updated, sibling)
		tree.del(node.getPtr(idx + 1))
		nodeReplace2Kid(new, node, idx, tree.new(merged), merged.getKey(0))
	case mergeDir == 0 && updated.nkeys() == 0:
		assert(node.nkeys() == 1 && idx == 0)
		new.setHeader(BNODE_NODE, 0)
	case mergeDir == 0 && updated.nkeys() > 0:
		nodeReplaceKidN(tree, new, node, idx, updated)
	}
	return new
}

func treeDelete(tree *BTree, node BNode, key []byte) BNode {
	idx := nodeLookupLE(node, key)
	switch node.btype() {
	case BNODE_LEAF:
		if !bytes.Equal(key, node.getKey(idx)) {
			return BNode{}
		}
		new := BNode(make([]byte, BTREE_PAGE_SIZE))
		leafDelete(new, node, idx)
		return new
	case BNODE_NODE:
		return nodeDelete(tree, node, idx, key)
	default:
		panic("bad node!")
	}
}

func (tree *BTree) Delete(key []byte) bool {
	if len(key) == 0 || tree.root == 0 {
		return false
	}
	updated := treeDelete(tree, tree.get(tree.root), key)
	if len(updated) == 0 {
		return false
	}
	tree.del(tree.root)
	if updated.btype() == BNODE_NODE && updated.nkeys() == 1 {
		tree.root = updated.getPtr(0)
	} else {
		tree.root = tree.new(updated)
	}
	return true
}
