//go:build ignore

package byodb

import (
	"errors"
	"os"
)

const DB_SIG = "BuildYourOwnDB06"

// mmapInitSize là kích thước phân đoạn mmap khởi tạo (mặc định 64MB như sách; bài test có thể giảm để thử mở rộng chunk).
var mmapInitSize = 64 << 20

var errNotImplemented = errors.New("chưa cài đặt")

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

func (db *KV) Open() error {
	return errNotImplemented
}

func (db *KV) Close() error {
	return nil
}

func (db *KV) Get(key []byte) ([]byte, bool) {
	return nil, false
}

func (db *KV) Set(key []byte, val []byte) error {
	return errNotImplemented
}

func (db *KV) Del(key []byte) (bool, error) {
	return false, errNotImplemented
}
