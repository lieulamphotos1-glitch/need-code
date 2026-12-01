package lrucache

type lruNode struct {
	key  int
	val  int
	prev *lruNode
	next *lruNode
}

type LRUCache struct {
	cap   int
	items map[int]*lruNode
	head  *lruNode
	tail  *lruNode
}

func Constructor(capacity int) LRUCache {
	head := &lruNode{}
	tail := &lruNode{}
	head.next = tail
	tail.prev = head
	return LRUCache{
		cap:   capacity,
		items: make(map[int]*lruNode, capacity),
		head:  head,
		tail:  tail,
	}
}

func (c *LRUCache) remove(n *lruNode) {
	n.prev.next = n.next
	n.next.prev = n.prev
}

func (c *LRUCache) addFront(n *lruNode) {
	first := c.head.next
	n.prev = c.head
	n.next = first
	c.head.next = n
	first.prev = n
}

func (c *LRUCache) Get(key int) int {
	n, ok := c.items[key]
	if !ok {
		return -1
	}
	c.remove(n)
	c.addFront(n)
	return n.val
}

func (c *LRUCache) Put(key int, value int) {
	if n, ok := c.items[key]; ok {
		n.val = value
		c.remove(n)
		c.addFront(n)
		return
	}
	var n *lruNode
	if len(c.items) == c.cap {
		lru := c.tail.prev
		c.remove(lru)
		delete(c.items, lru.key)
		lru.key = key
		lru.val = value
		n = lru
	} else {
		n = &lruNode{key: key, val: value}
	}
	c.addFront(n)
	c.items[key] = n
}
