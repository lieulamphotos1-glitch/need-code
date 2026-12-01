//go:build ignore

package byodb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

const DB_SIG = "BuildYourOwnDB06"

// mmapInitSize là kích thước phân đoạn mmap khởi tạo (mặc định 64MB như sách; bài test có thể giảm để thử mở rộng chunk).
var mmapInitSize = 64 << 20

// KV là kho khóa-giá trị bền vững trên đĩa sử dụng B+Tree Copy-on-Write và mmap.
type KV struct {
	Path string
	file *os.File
	tree BTree
	mmap struct {
		total  int
		chunks [][]byte
	}
	page struct {
		flushed uint64
		temp    [][]byte
	}
	failed    bool
	writeAtFn func([]byte, int64) (int, error)
	fsyncFn   func(*os.File) error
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
	var data [32]byte
	copy(data[:16], []byte(DB_SIG))
	binary.LittleEndian.PutUint64(data[16:], db.tree.root)
	binary.LittleEndian.PutUint64(data[24:], db.page.flushed)
	return data[:]
}

func loadMeta(db *KV, data []byte) {
	db.tree.root = binary.LittleEndian.Uint64(data[16:24])
	db.page.flushed = binary.LittleEndian.Uint64(data[24:32])
}

func readRoot(db *KV, fileSize int64) error {
	if fileSize == 0 {
		db.tree.root = 0
		db.page.flushed = 1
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
	bad := !(1 <= used && int64(used) <= fileSize/BTREE_PAGE_SIZE)
	bad = bad || !(root == 0 || root < used)
	if bad {
		return errors.New("siêu dữ liệu meta page không hợp lệ")
	}
	db.tree.root = root
	db.page.flushed = used
	return nil
}

func (db *KV) pageRead(ptr uint64) []byte {
	if ptr >= db.page.flushed {
		idx := ptr - db.page.flushed
		assert(int(idx) < len(db.page.temp))
		return db.page.temp[idx]
	}
	start := uint64(0)
	for _, chunk := range db.mmap.chunks {
		end := start + uint64(len(chunk))/BTREE_PAGE_SIZE
		if ptr < end {
			offset := BTREE_PAGE_SIZE * (ptr - start)
			return chunk[offset : offset+BTREE_PAGE_SIZE]
		}
		start = end
	}
	panic("bad ptr")
}

func (db *KV) pageAppend(node []byte) uint64 {
	assert(len(node) <= BTREE_PAGE_SIZE)
	page := make([]byte, BTREE_PAGE_SIZE)
	copy(page, node)
	ptr := db.page.flushed + uint64(len(db.page.temp))
	db.page.temp = append(db.page.temp, page)
	return ptr
}

func writePages(db *KV) error {
	size := int(db.page.flushed+uint64(len(db.page.temp))) * BTREE_PAGE_SIZE
	if err := extendMmap(db, size); err != nil {
		return err
	}
	for i, page := range db.page.temp {
		offset := int64(db.page.flushed+uint64(i)) * BTREE_PAGE_SIZE
		if _, err := db.writeAt(page, offset); err != nil {
			return err
		}
	}
	db.page.flushed += uint64(len(db.page.temp))
	db.page.temp = db.page.temp[:0]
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
	return db.syncFile()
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
		db.page.temp = db.page.temp[:0]
	}
	return err
}

func (db *KV) Open() error {
	_, statErr := os.Stat(db.Path)
	created := errors.Is(statErr, os.ErrNotExist)

	f, err := os.OpenFile(db.Path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	db.file = f
	if created {
		if err := syncDir(db.Path); err != nil {
			_ = db.Close()
			return err
		}
	}

	fi, err := db.file.Stat()
	if err != nil {
		_ = db.Close()
		return err
	}
	if fi.Size() > 0 {
		if err := extendMmap(db, int(fi.Size())); err != nil {
			_ = db.Close()
			return err
		}
	}
	if err := readRoot(db, fi.Size()); err != nil {
		_ = db.Close()
		return err
	}

	db.tree.get = db.pageRead
	db.tree.new = db.pageAppend
	db.tree.del = func(uint64) {}
	return nil
}

func (db *KV) Close() error {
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

func (db *KV) Get(key []byte) ([]byte, bool) {
	return db.tree.Get(key)
}

func (db *KV) Set(key []byte, val []byte) error {
	meta := saveMeta(db)
	db.tree.Insert(key, val)
	return updateOrRevert(db, meta)
}

func (db *KV) Del(key []byte) (bool, error) {
	meta := saveMeta(db)
	deleted := db.tree.Delete(key)
	if !deleted {
		return false, nil
	}
	if err := updateOrRevert(db, meta); err != nil {
		return false, err
	}
	return true, nil
}
