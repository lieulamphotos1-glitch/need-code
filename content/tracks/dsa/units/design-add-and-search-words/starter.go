//go:build ignore

package designaddandsearchwords

type WordDictionary struct {
}

func Constructor() WordDictionary {
	return WordDictionary{}
}

func (d *WordDictionary) AddWord(word string) {
}

func (d *WordDictionary) Search(word string) bool {
	return false
}
