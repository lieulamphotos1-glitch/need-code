//go:build ignore

package byodb

import "encoding/binary"

// LNode (Ch12): mỗi mục gồm 16 byte | ptr (8B) | ver (8B) | để hoãn tái sử dụng trang cho MVCC.
type LNode []byte

const FREE_LIST_HEADER = 8
const FREE_LIST_CAP = (BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 16

func (node LNode) getNext() uint64 {
	return binary.LittleEndian.Uint64(node[0:8])
}

func (node LNode) setNext(next uint64) {
	binary.LittleEndian.PutUint64(node[0:8], next)
}

func (node LNode) getPtr(idx int) uint64 {
	offset := FREE_LIST_HEADER + 16*idx
	return binary.LittleEndian.Uint64(node[offset:])
}

func (node LNode) getVer(idx int) uint64 {
	offset := FREE_LIST_HEADER + 16*idx + 8
	return binary.LittleEndian.Uint64(node[offset:])
}

func (node LNode) setItem(idx int, ptr uint64, ver uint64) {
	offset := FREE_LIST_HEADER + 16*idx
	binary.LittleEndian.PutUint64(node[offset:], ptr)
	binary.LittleEndian.PutUint64(node[offset+8:], ver)
}

func seq2idx(seq uint64) int {
	return int(seq % FREE_LIST_CAP)
}

func versionBefore(a, b uint64) bool {
	return int64(a-b) < 0
}

// FreeList (Ch12): quản lý danh sách trang trống gắn số hiệu phiên bản cho MVCC Snapshot Isolation.
type FreeList struct {
	get      func(uint64) []byte
	new      func([]byte) uint64
	set      func(uint64) []byte
	headPage uint64
	headSeq  uint64
	tailPage uint64
	tailSeq  uint64
	maxSeq   uint64
	maxVer   uint64 // phiên bản cũ nhất đang được giữ bởi các TX ongoing
	curVer   uint64 // phiên bản của giao dịch đang commit
}

func (fl *FreeList) SetMaxSeq() {
	fl.maxSeq = fl.tailSeq
}

func flPop(fl *FreeList) (ptr uint64, head uint64) {
	if fl.headSeq == fl.maxSeq {
		return 0, 0
	}
	node := LNode(fl.get(fl.headPage))
	ver := node.getVer(seq2idx(fl.headSeq))
	if versionBefore(fl.maxVer, ver) {
		return 0, 0
	}
	ptr = node.getPtr(seq2idx(fl.headSeq))
	fl.headSeq++
	if seq2idx(fl.headSeq) == 0 {
		head, fl.headPage = fl.headPage, node.getNext()
		assert(fl.headPage != 0)
	}
	return ptr, head
}

func (fl *FreeList) PopHead() uint64 {
	ptr, head := flPop(fl)
	if head != 0 {
		fl.PushTail(head)
	}
	return ptr
}

func (fl *FreeList) PushTail(ptr uint64) {
	LNode(fl.set(fl.tailPage)).setItem(seq2idx(fl.tailSeq), ptr, fl.curVer)
	fl.tailSeq++
	if seq2idx(fl.tailSeq) == 0 {
		next, head := flPop(fl)
		if next == 0 {
			next = fl.new(make([]byte, BTREE_PAGE_SIZE))
		}
		LNode(fl.set(fl.tailPage)).setNext(next)
		fl.tailPage = next
		if head != 0 {
			LNode(fl.set(fl.tailPage)).setItem(0, head, fl.curVer)
			fl.tailSeq++
		}
	}
}
