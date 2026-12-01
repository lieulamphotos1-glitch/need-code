//go:build ignore

package byodb

// LNode (Ch12): mỗi mục 16 byte | ptr (8B) | ver (8B) |.
type LNode []byte

const FREE_LIST_HEADER = 8
const FREE_LIST_CAP = (BTREE_PAGE_SIZE - FREE_LIST_HEADER) / 16

func (node LNode) getNext() uint64                     { return 0 }
func (node LNode) setNext(next uint64)                 {}
func (node LNode) getPtr(idx int) uint64               { return 0 }
func (node LNode) getVer(idx int) uint64               { return 0 }
func (node LNode) setItem(idx int, ptr, ver uint64)    {}
func seq2idx(seq uint64) int                           { return int(seq % FREE_LIST_CAP) }
func versionBefore(a, b uint64) bool                   { return int64(a-b) < 0 }

type FreeList struct {
	get      func(uint64) []byte
	new      func([]byte) uint64
	set      func(uint64) []byte
	headPage uint64
	headSeq  uint64
	tailPage uint64
	tailSeq  uint64
	maxSeq   uint64
	maxVer   uint64
	curVer   uint64
}

func (fl *FreeList) SetMaxSeq()          {}
func (fl *FreeList) PopHead() uint64     { return 0 }
func (fl *FreeList) PushTail(ptr uint64) {}
