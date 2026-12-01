//go:build ignore

package byodb

// LNode biểu diễn một trang 4KB của Free List trên đĩa: | next (8B) | pointers (n*8B) | unused |.
type LNode []byte

const FREE_LIST_HEADER = 8
const FREE_LIST_CAP = (BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 8

func (node LNode) getNext() uint64 {
	return 0
}

func (node LNode) setNext(next uint64) {
}

func (node LNode) getPtr(idx int) uint64 {
	return 0
}

func (node LNode) setPtr(idx int, ptr uint64) {
}

func seq2idx(seq uint64) int {
	return int(seq % FREE_LIST_CAP)
}

// FreeList quản lý danh sách các trang 4KB đã giải phóng ngay trên đĩa.
type FreeList struct {
	get      func(uint64) []byte
	new      func([]byte) uint64
	set      func(uint64) []byte
	headPage uint64
	headSeq  uint64
	tailPage uint64
	tailSeq  uint64
	maxSeq   uint64
}

func (fl *FreeList) SetMaxSeq() {
}

func (fl *FreeList) PopHead() uint64 {
	return 0
}

func (fl *FreeList) PushTail(ptr uint64) {
}
