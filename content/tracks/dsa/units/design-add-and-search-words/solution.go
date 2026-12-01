package designaddandsearchwords

type dictNode struct {
	children [26]*dictNode
	isEnd    bool
}

type WordDictionary struct {
	root *dictNode
}

func Constructor() WordDictionary {
	return WordDictionary{root: &dictNode{}}
}

func (d *WordDictionary) AddWord(word string) {
	if d.root == nil {
		d.root = &dictNode{}
	}
	cur := d.root
	for i := 0; i < len(word); i++ {
		idx := word[i] - 'a'
		if cur.children[idx] == nil {
			cur.children[idx] = &dictNode{}
		}
		cur = cur.children[idx]
	}
	cur.isEnd = true
}

func (d *WordDictionary) Search(word string) bool {
	return matchNode(d.root, word, 0)
}

func matchNode(node *dictNode, word string, idx int) bool {
	if node == nil {
		return false
	}
	if idx == len(word) {
		return node.isEnd
	}
	ch := word[idx]
	if ch == '.' {
		for _, child := range node.children {
			if child != nil && matchNode(child, word, idx+1) {
				return true
			}
		}
		return false
	}
	return matchNode(node.children[ch-'a'], word, idx+1)
}
