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

func (db *KV) Open() error {
	return errNotImplemented
}

func (db *KV) Close() error {
	return nil
}

func (db *KV) Get(key []byte) ([]byte, bool) {
	return nil, false
}

// Update bổ sung ở Chương 08: thực thi UpdateReq và lưu bền vững xuống đĩa.
func (db *KV) Update(req *UpdateReq) (bool, error) {
	return false, errNotImplemented
}

func (db *KV) Set(key []byte, val []byte) error {
	_, err := db.Update(&UpdateReq{Key: key, Val: val, Mode: MODE_UPSERT})
	return err
}

func (db *KV) Del(key []byte) (bool, error) {
	return false, errNotImplemented
}
