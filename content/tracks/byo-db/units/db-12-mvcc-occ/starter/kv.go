//go:build ignore

package byodb

import (
	"errors"
	"os"
	"sync"
)

const DB_SIG = "BuildYourOwnDB12"

var mmapInitSize = 64 << 20

var ErrTxConflict = errors.New("transaction conflict")

var errNotImplemented = errors.New("chưa cài đặt")

type KeyRange struct {
	start []byte
	stop  []byte
}

type CommittedTX struct {
	version uint64
	writes  []KeyRange
}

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

func (db *KV) Open() error  { return errNotImplemented }
func (db *KV) Close() error { return nil }
