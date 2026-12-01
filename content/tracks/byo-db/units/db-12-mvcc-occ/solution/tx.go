//go:build ignore

package byodb

import (
	"bytes"
	"slices"
	"sort"
)

const (
	FLAG_DELETED = byte(1)
	FLAG_UPDATED = byte(2)
)

// KVTX (Ch12): tách riêng snapshot bất biến, cây pending cục bộ, phiên bản và tập đọc OCC.
type KVTX struct {
	db       *KV
	snapshot BTree
	pending  BTree
	version  uint64
	reads    []KeyRange
	done     bool
}

// CombinedIter hợp nhất các cập nhật chưa commit trong KVTX.pending lên trên KVTX.snapshot.
type CombinedIter struct {
	top     *BIter
	bot     *BIter
	dir     int
	tx      *KVTX
	readIdx int
}

func (it *CombinedIter) step(b *BIter) {
	if it.dir > 0 {
		b.Next()
	} else {
		b.Prev()
	}
}

func (it *CombinedIter) skipDeleted() {
	for it.top != nil && it.top.Valid() {
		tk, tv := it.top.Deref()
		if it.bot != nil && it.bot.Valid() {
			bk, _ := it.bot.Deref()
			c := bytes.Compare(tk, bk) * it.dir
			if c > 0 {
				// Khóa của bot đứng trước top: bot thắng, không bị che bởi xóa
				return
			}
			if len(tv) > 0 && tv[0] == FLAG_DELETED {
				it.step(it.top)
				if c == 0 {
					it.step(it.bot)
				}
				continue
			}
			return
		}
		if len(tv) > 0 && tv[0] == FLAG_DELETED {
			it.step(it.top)
			continue
		}
		return
	}
}

func (it *CombinedIter) Valid() bool {
	return (it.top != nil && it.top.Valid()) || (it.bot != nil && it.bot.Valid())
}

func (it *CombinedIter) peekCurrent() ([]byte, []byte, bool) {
	topOK := it.top != nil && it.top.Valid()
	botOK := it.bot != nil && it.bot.Valid()
	if topOK && botOK {
		tk, tv := it.top.Deref()
		bk, bv := it.bot.Deref()
		c := bytes.Compare(tk, bk) * it.dir
		if c <= 0 {
			assert(len(tv) > 0 && tv[0] == FLAG_UPDATED)
			return tk, tv[1:], true
		}
		return bk, bv, false
	}
	if topOK {
		tk, tv := it.top.Deref()
		assert(len(tv) > 0 && tv[0] == FLAG_UPDATED)
		return tk, tv[1:], true
	}
	bk, bv := it.bot.Deref()
	return bk, bv, false
}

func (it *CombinedIter) recordKey(k []byte) {
	if it.tx == nil || it.readIdx < 0 || it.readIdx >= len(it.tx.reads) {
		return
	}
	r := &it.tx.reads[it.readIdx]
	if bytes.Compare(k, r.start) < 0 {
		r.start = slices.Clone(k)
	}
	if bytes.Compare(k, r.stop) > 0 {
		r.stop = slices.Clone(k)
	}
}

func (it *CombinedIter) Deref() ([]byte, []byte) {
	assert(it.Valid())
	k, v, _ := it.peekCurrent()
	it.recordKey(k)
	return k, v
}

func (it *CombinedIter) advance(stepDir int) {
	if !it.Valid() {
		return
	}
	it.dir = stepDir
	topOK := it.top != nil && it.top.Valid()
	botOK := it.bot != nil && it.bot.Valid()
	if topOK && botOK {
		tk, _ := it.top.Deref()
		bk, _ := it.bot.Deref()
		c := bytes.Compare(tk, bk) * stepDir
		if c < 0 {
			it.step(it.top)
		} else if c > 0 {
			it.step(it.bot)
		} else {
			it.step(it.top)
			it.step(it.bot)
		}
	} else if topOK {
		it.step(it.top)
	} else if botOK {
		it.step(it.bot)
	}
	it.skipDeleted()
}

func (it *CombinedIter) Next() {
	it.advance(+1)
}

func (it *CombinedIter) Prev() {
	it.advance(-1)
}

func oldestOngoing(kv *KV, excludeVer uint64, excludeOnce bool) uint64 {
	found := false
	oldest := kv.version
	skipped := false
	for _, v := range kv.ongoing {
		if excludeOnce && !skipped && v == excludeVer {
			skipped = true
			continue
		}
		if !found || versionBefore(v, oldest) {
			oldest = v
			found = true
		}
	}
	if !found {
		return kv.version
	}
	return oldest
}

func finishOngoingLocked(kv *KV, ver uint64) {
	for i, v := range kv.ongoing {
		if v == ver {
			kv.ongoing = append(kv.ongoing[:i], kv.ongoing[i+1:]...)
			break
		}
	}
	oldest := oldestOngoing(kv, 0, false)
	kv.free.maxVer = oldest
	// Cắt tỉa các mục history không còn giao dịch đang mở nào cũ hơn chúng
	trim := 0
	for trim < len(kv.history) && !versionBefore(oldest, kv.history[trim].version) {
		trim++
	}
	if trim > 0 {
		kv.history = append([]CommittedTX(nil), kv.history[trim:]...)
	}
}

func rangesOverlap(reads []KeyRange, writes []KeyRange) bool {
	if len(reads) == 0 || len(writes) == 0 {
		return false
	}
	for _, r := range reads {
		idx := sort.Search(len(writes), func(i int) bool {
			return bytes.Compare(writes[i].stop, r.start) >= 0
		})
		if idx < len(writes) && bytes.Compare(writes[idx].start, r.stop) <= 0 {
			return true
		}
	}
	return false
}

// detectConflicts kiểm tra xem tx.reads có chồng lấn với các giao dịch đã commit sau tx.version hay không.
func detectConflicts(kv *KV, tx *KVTX) bool {
	for i := len(kv.history) - 1; i >= 0; i-- {
		if !versionBefore(tx.version, kv.history[i].version) {
			break
		}
		if rangesOverlap(tx.reads, kv.history[i].writes) {
			return true
		}
	}
	return false
}

// Begin khởi tạo giao dịch MVCC đọc không khóa bằng snapshot gốc và bản sao lát cắt chunks.
func (kv *KV) Begin(tx *KVTX) {
	kv.mutex.Lock()
	defer kv.mutex.Unlock()

	tx.db = kv
	tx.done = false
	tx.reads = nil
	tx.version = kv.version
	kv.ongoing = append(kv.ongoing, tx.version)

	// Bản chụp bất biến: root cố định + slice chunks riêng tránh data race với extendMmap
	tx.snapshot.root = kv.tree.root
	chunks := slices.Clone(kv.mmap.chunks)
	tx.snapshot.get = func(ptr uint64) []byte {
		return mmapRead(ptr, chunks)
	}

	// B+Tree cục bộ trong bộ nhớ để ghi đệm các cập nhật chưa commit
	var pages [][]byte
	tx.pending.root = 0
	tx.pending.get = func(ptr uint64) []byte {
		return pages[ptr-1]
	}
	tx.pending.new = func(node []byte) uint64 {
		cp := make([]byte, BTREE_PAGE_SIZE)
		copy(cp, node)
		pages = append(pages, cp)
		return uint64(len(pages))
	}
	tx.pending.del = func(uint64) {}
}

// Abort kết thúc giao dịch mà không ghi xuống đĩa (an toàn khi gọi lặp qua defer).
func (kv *KV) Abort(tx *KVTX) {
	kv.mutex.Lock()
	defer kv.mutex.Unlock()
	if tx.done || tx.db == nil {
		return
	}
	tx.done = true
	finishOngoingLocked(kv, tx.version)
}

// Commit kiểm tra xung đột OCC, gộp tx.pending vào kv.tree, ghi bền vững và cập nhật history.
func (kv *KV) Commit(tx *KVTX) error {
	kv.mutex.Lock()
	defer kv.mutex.Unlock()
	if tx.done {
		return nil
	}
	tx.done = true
	defer finishOngoingLocked(kv, tx.version)

	// Giao dịch chỉ đọc không có cập nhật pending -> kết thúc ngay không cần ghi đĩa hay kiểm xung đột
	if tx.pending.root == 0 {
		return nil
	}

	if detectConflicts(kv, tx) {
		return ErrTxConflict
	}

	meta := saveMeta(kv)
	kv.free.curVer = kv.version + 1
	kv.free.maxVer = oldestOngoing(kv, tx.version, true)

	var writes []KeyRange
	for it := tx.pending.Seek([]byte{0x00}, CMP_GE); it.Valid(); it.Next() {
		k, v := it.Deref()
		kCopy := slices.Clone(k)
		writes = append(writes, KeyRange{start: kCopy, stop: kCopy})
		assert(len(v) > 0)
		switch v[0] {
		case FLAG_UPDATED:
			kv.tree.Update(&UpdateReq{Key: kCopy, Val: slices.Clone(v[1:]), Mode: MODE_UPSERT})
		case FLAG_DELETED:
			kv.tree.Delete(&DeleteReq{Key: kCopy})
		default:
			panic("cờ pending không hợp lệ")
		}
	}

	kv.version++
	if err := updateOrRevert(kv, meta); err != nil {
		return err
	}
	if len(writes) > 0 {
		kv.history = append(kv.history, CommittedTX{
			version: kv.version,
			writes:  writes,
		})
	}
	return nil
}

func (tx *KVTX) getNoTrack(key []byte) ([]byte, bool) {
	val, ok := tx.pending.Get(key)
	switch {
	case ok && len(val) > 0 && val[0] == FLAG_UPDATED:
		return slices.Clone(val[1:]), true
	case ok && len(val) > 0 && val[0] == FLAG_DELETED:
		return nil, false
	case !ok:
		return tx.snapshot.Get(key)
	default:
		panic("trạng thái pending không hợp lệ")
	}
}

func (tx *KVTX) Get(key []byte) ([]byte, bool) {
	k := slices.Clone(key)
	tx.reads = append(tx.reads, KeyRange{start: k, stop: k})
	return tx.getNoTrack(key)
}

func (tx *KVTX) Seek(key []byte, cmp int) *CombinedIter {
	k := slices.Clone(key)
	readIdx := len(tx.reads)
	tx.reads = append(tx.reads, KeyRange{start: k, stop: k})

	dir := +1
	if cmp < 0 {
		dir = -1
	}
	it := &CombinedIter{
		top:     tx.pending.Seek(key, cmp),
		bot:     tx.snapshot.Seek(key, cmp),
		dir:     dir,
		tx:      tx,
		readIdx: readIdx,
	}
	it.skipDeleted()
	return it
}

func (tx *KVTX) Update(req *UpdateReq) bool {
	assert(len(req.Key) != 0)
	assert(len(req.Key) <= BTREE_MAX_KEY_SIZE)
	assert(len(req.Val) <= BTREE_MAX_VAL_SIZE-1)

	k := slices.Clone(req.Key)
	tx.reads = append(tx.reads, KeyRange{start: k, stop: k})

	oldVal, existed := tx.getNoTrack(req.Key)
	req.Added = false
	req.Updated = false
	req.Old = nil

	if existed {
		if req.Mode == MODE_INSERT_ONLY {
			return false
		}
		req.Old = oldVal
		req.Updated = true
	} else {
		if req.Mode == MODE_UPDATE_ONLY {
			return false
		}
		req.Added = true
		req.Updated = true
	}

	flagged := make([]byte, 1+len(req.Val))
	flagged[0] = FLAG_UPDATED
	copy(flagged[1:], req.Val)
	tx.pending.Update(&UpdateReq{Key: k, Val: flagged, Mode: MODE_UPSERT})
	return true
}

func (tx *KVTX) Del(req *DeleteReq) bool {
	if req == nil || len(req.Key) == 0 {
		return false
	}
	k := slices.Clone(req.Key)
	tx.reads = append(tx.reads, KeyRange{start: k, stop: k})

	oldVal, existed := tx.getNoTrack(req.Key)
	req.Old = nil
	if !existed {
		return false
	}
	req.Old = oldVal
	tx.pending.Update(&UpdateReq{Key: k, Val: []byte{FLAG_DELETED}, Mode: MODE_UPSERT})
	return true
}
