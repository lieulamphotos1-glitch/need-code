//go:build ignore

package byodb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
)

const DB_SIG = "BuildYourOwnDB12"

var mmapInitSize = 64 << 20

// ErrTxConflict báo hiệu giao dịch bị hủy do xung đột đọc-ghi (OCC).
var ErrTxConflict = errors.New("transaction conflict")

// KeyRange biểu diễn một khoảng khóa đóng [start, stop] phục vụ phát hiện xung đột OCC.
type KeyRange struct {
	start []byte
	stop  []byte
}

// CommittedTX lưu phiên bản và tập khóa ghi đã sắp xếp của một giao dịch vừa commit.
type CommittedTX struct {
	version uint64
	writes  []KeyRange
}

// KV (Ch12): bổ sung version, ongoing, history và mutex cho MVCC + OCC.
type KV struct {
	Path string
	file *os.File
	tree BTree
	free FreeList
	mmap struct {
		total  int
		chunks [][]byte
	}
	page struct {
		flushed uint64
		nappend uint64
		updates map[uint64][]byte
	}
	version     uint64
	ongoing     []uint64
	history     []CommittedTX
	mutex       sync.Mutex
	failed      bool
	writeAtFn   func([]byte, int64) (int, error)
	fsyncFn     func(*os.File) error
	onPageWrite func(ptr uint64)
}

func (db *KV) writeAt(p []byte, off int64) (int, error) {
	if db.writeAtFn != nil {
		return db.writeAtFn(p, off)
	}
	return db.file.WriteAt(p, off)
}

func (db *KV) syncFile() error {
	if db.fsyncFn != nil {
		return db.fsyncFn(db.file)
	}
	return db.file.Sync()
}

func syncDir(path string) error {
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func mmapRead(ptr uint64, chunks [][]byte) []byte {
	start := uint64(0)
	for _, chunk := range chunks {
		end := start + uint64(len(chunk))/BTREE_PAGE_SIZE
		if ptr < end {
			offset := BTREE_PAGE_SIZE * (ptr - start)
			return chunk[offset : offset+BTREE_PAGE_SIZE]
		}
		start = end
	}
	panic("bad ptr")
}

func extendMmap(db *KV, size int) error {
	if size <= db.mmap.total {
		return nil
	}
	initSz := mmapInitSize
	if initSz < BTREE_PAGE_SIZE {
		initSz = BTREE_PAGE_SIZE
	}
	alloc := max(db.mmap.total, initSz)
	for db.mmap.total+alloc < size {
		alloc *= 2
	}
	chunk, err := syscall.Mmap(
		int(db.file.Fd()), int64(db.mmap.total), alloc,
		syscall.PROT_READ, syscall.MAP_SHARED,
	)
	if err != nil {
		return fmt.Errorf("mmap thất bại: %w", err)
	}
	db.mmap.total += alloc
	db.mmap.chunks = append(db.mmap.chunks, chunk)
	return nil
}

func saveMeta(db *KV) []byte {
	var data [72]byte
	copy(data[:16], []byte(DB_SIG))
	binary.LittleEndian.PutUint64(data[16:], db.tree.root)
	binary.LittleEndian.PutUint64(data[24:], db.page.flushed)
	binary.LittleEndian.PutUint64(data[32:], db.free.headPage)
	binary.LittleEndian.PutUint64(data[40:], db.free.headSeq)
	binary.LittleEndian.PutUint64(data[48:], db.free.tailPage)
	binary.LittleEndian.PutUint64(data[56:], db.free.tailSeq)
	binary.LittleEndian.PutUint64(data[64:], db.version)
	return data[:]
}

func loadMeta(db *KV, data []byte) {
	db.tree.root = binary.LittleEndian.Uint64(data[16:24])
	db.page.flushed = binary.LittleEndian.Uint64(data[24:32])
	db.free.headPage = binary.LittleEndian.Uint64(data[32:40])
	db.free.headSeq = binary.LittleEndian.Uint64(data[40:48])
	db.free.tailPage = binary.LittleEndian.Uint64(data[48:56])
	db.free.tailSeq = binary.LittleEndian.Uint64(data[56:64])
	db.version = binary.LittleEndian.Uint64(data[64:72])
	db.free.SetMaxSeq()
	db.free.maxVer = db.version
}

func readRoot(db *KV, fileSize int64) error {
	if fileSize == 0 {
		db.tree.root = 0
		db.page.flushed = 2
		db.free.headPage = 1
		db.free.tailPage = 1
		db.free.headSeq = 0
		db.free.tailSeq = 0
		db.free.maxSeq = 0
		db.version = 1
		db.free.maxVer = 1
		db.free.curVer = 1
		db.page.updates[1] = make([]byte, BTREE_PAGE_SIZE)
		return nil
	}
	if fileSize < BTREE_PAGE_SIZE || fileSize%BTREE_PAGE_SIZE != 0 {
		return fmt.Errorf("kích thước file DB không hợp lệ: %d", fileSize)
	}
	data := db.mmap.chunks[0]
	if !bytes.Equal(data[:16], []byte(DB_SIG)) {
		return errors.New("chữ ký DB_SIG không hợp lệ")
	}
	root := binary.LittleEndian.Uint64(data[16:24])
	used := binary.LittleEndian.Uint64(data[24:32])
	headPage := binary.LittleEndian.Uint64(data[32:40])
	tailPage := binary.LittleEndian.Uint64(data[48:56])
	bad := !(2 <= used && int64(used) <= fileSize/BTREE_PAGE_SIZE)
	bad = bad || !(root == 0 || root < used)
	bad = bad || !(1 <= headPage && headPage < used)
	bad = bad || !(1 <= tailPage && tailPage < used)
	if bad {
		return errors.New("siêu dữ liệu meta page không hợp lệ")
	}
	loadMeta(db, data[:72])
	return nil
}

func (db *KV) pageReadFile(ptr uint64) []byte {
	return mmapRead(ptr, db.mmap.chunks)
}

func (db *KV) pageRead(ptr uint64) []byte {
	if node, ok := db.page.updates[ptr]; ok {
		return node
	}
	return db.pageReadFile(ptr)
}

func (db *KV) pageAppend(node []byte) uint64 {
	assert(len(node) <= BTREE_PAGE_SIZE)
	page := make([]byte, BTREE_PAGE_SIZE)
	copy(page, node)
	ptr := db.page.flushed + db.page.nappend
	db.page.nappend++
	db.page.updates[ptr] = page
	return ptr
}

func (db *KV) pageAlloc(node []byte) uint64 {
	assert(len(node) <= BTREE_PAGE_SIZE)
	if ptr := db.free.PopHead(); ptr != 0 {
		page := make([]byte, BTREE_PAGE_SIZE)
		copy(page, node)
		db.page.updates[ptr] = page
		return ptr
	}
	return db.pageAppend(node)
}

func (db *KV) pageWrite(ptr uint64) []byte {
	if node, ok := db.page.updates[ptr]; ok {
		return node
	}
	node := make([]byte, BTREE_PAGE_SIZE)
	copy(node, db.pageReadFile(ptr))
	db.page.updates[ptr] = node
	return node
}

func writePages(db *KV) error {
	size := int(db.page.flushed+db.page.nappend) * BTREE_PAGE_SIZE
	if err := extendMmap(db, size); err != nil {
		return err
	}
	for ptr, node := range db.page.updates {
		if db.onPageWrite != nil {
			db.onPageWrite(ptr)
		}
		offset := int64(ptr) * BTREE_PAGE_SIZE
		if _, err := db.writeAt(node, offset); err != nil {
			return err
		}
	}
	db.page.flushed += db.page.nappend
	db.page.nappend = 0
	db.page.updates = make(map[uint64][]byte)
	return nil
}

func updateRoot(db *KV) error {
	if _, err := db.writeAt(saveMeta(db), 0); err != nil {
		return fmt.Errorf("ghi meta page thất bại: %w", err)
	}
	return nil
}

func updateFile(db *KV) error {
	if err := writePages(db); err != nil {
		return err
	}
	if err := db.syncFile(); err != nil {
		return err
	}
	if err := updateRoot(db); err != nil {
		return err
	}
	if err := db.syncFile(); err != nil {
		return err
	}
	db.free.SetMaxSeq()
	return nil
}

func updateOrRevert(db *KV, meta []byte) error {
	if db.failed {
		if _, err := db.writeAt(meta, 0); err != nil {
			return err
		}
		if err := db.syncFile(); err != nil {
			return err
		}
		db.failed = false
	}
	err := updateFile(db)
	if err != nil {
		db.failed = true
		loadMeta(db, meta)
		db.page.nappend = 0
		db.page.updates = make(map[uint64][]byte)
	}
	return err
}

func (db *KV) Open() error {
	db.mutex.Lock()
	defer db.mutex.Unlock()

	db.page.updates = make(map[uint64][]byte)
	_, statErr := os.Stat(db.Path)
	created := errors.Is(statErr, os.ErrNotExist)

	f, err := os.OpenFile(db.Path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	db.file = f
	if created {
		if err := syncDir(db.Path); err != nil {
			_ = db.closeLocked()
			return err
		}
	}

	fi, err := db.file.Stat()
	if err != nil {
		_ = db.closeLocked()
		return err
	}
	if fi.Size() > 0 {
		if err := extendMmap(db, int(fi.Size())); err != nil {
			_ = db.closeLocked()
			return err
		}
	}
	if err := readRoot(db, fi.Size()); err != nil {
		_ = db.closeLocked()
		return err
	}

	db.tree.get = db.pageRead
	db.tree.new = db.pageAlloc
	db.tree.del = db.free.PushTail

	db.free.get = db.pageRead
	db.free.new = db.pageAppend
	db.free.set = db.pageWrite
	return nil
}

func (db *KV) closeLocked() error {
	var firstErr error
	for _, chunk := range db.mmap.chunks {
		if err := syscall.Munmap(chunk); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	db.mmap.chunks = nil
	db.mmap.total = 0
	if db.file != nil {
		if err := db.file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		db.file = nil
	}
	return firstErr
}

func (db *KV) Close() error {
	db.mutex.Lock()
	defer db.mutex.Unlock()
	return db.closeLocked()
}
