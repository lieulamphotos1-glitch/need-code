//go:build ignore

package byodb

import (
	"errors"
	"os"
)

const DB_SIG = "BuildYourOwnDB07"

var mmapInitSize = 64 << 20

var errNotImplemented = errors.New("chưa cài đặt")

// KV nâng cấp ở Chương 07: bổ sung FreeList, page.updates map và hook onPageWrite.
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
	failed      bool
	writeAtFn   func([]byte, int64) (int, error)
	fsyncFn     func(*os.File) error
	onPageWrite func(ptr uint64)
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
