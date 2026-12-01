//go:build ignore

package lrucache

type lruEntry struct {
	key int
	val int
}

type LRUCache struct {
	cap     int
	entries []lruEntry
}

func Constructor(capacity int) LRUCache {
	return LRUCache{
		cap:     capacity,
		entries: make([]lruEntry, 0, capacity),
	}
}

func (c *LRUCache) moveToBack(idx int) {
	e := c.entries[idx]
	copy(c.entries[idx:], c.entries[idx+1:])
	c.entries[len(c.entries)-1] = e
}

func (c *LRUCache) Get(key int) int {
	for i := range c.entries {
		if c.entries[i].key == key {
			val := c.entries[i].val
			c.moveToBack(i)
			return val
		}
	}
	return -1
}

func (c *LRUCache) Put(key int, value int) {
	for i := range c.entries {
		if c.entries[i].key == key {
			c.entries[i].val = value
			c.moveToBack(i)
			return
		}
	}
	if len(c.entries) == c.cap {
		copy(c.entries, c.entries[1:])
		c.entries = c.entries[:len(c.entries)-1]
	}
	c.entries = append(c.entries, lruEntry{key: key, val: value})
}
