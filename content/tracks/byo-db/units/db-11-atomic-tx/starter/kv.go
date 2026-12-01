//go:build ignore

package byodb

import (
	"errors"
	"os"
)

const DB_SIG = "BuildYourOwnDB07"

var mmapInitSize = 64 << 20

var errNotImplemented = errors.New("chưa cài đặt")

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

func (db *KV) Open() error  { return errNotImplemented }
func (db *KV) Close() error { return nil }
