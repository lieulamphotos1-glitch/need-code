//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"testing"

	"needcode/content/testkit"
	"needcode/content/trace"
)

type memTree struct {
	tree  BTree
	pages map[uint64][]byte
	next  uint64
}

func newMemTree() *memTree {
	c := &memTree{
		pages: make(map[uint64][]byte),
		next:  1,
	}
	c.tree.get = func(ptr uint64) []byte {
		p, ok := c.pages[ptr]
		assert(ok)
		return p
	}
	c.tree.new = func(node []byte) uint64 {
		assert(BNode(node).nbytes() <= BTREE_PAGE_SIZE)
		ptr := c.next
		c.next++
		cp := make([]byte, BTREE_PAGE_SIZE)
		copy(cp, node)
		c.pages[ptr] = cp
		return ptr
	}
	c.tree.del = func(ptr uint64) {
		_, ok := c.pages[ptr]
		assert(ok)
		delete(c.pages, ptr)
	}
	return c
}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-insert-update-get",
		Name:            "Chèn, cập nhật ghi đè và tra cứu Get cơ bản trên B+Tree",
		Kind:            "sample",
		InputDisplay:    "Insert(a=1, b=2, c=3), Update(b=22)",
		ExpectedDisplay: "Get(a)=1, Get(b)=22, Get(c)=3, Get(z)=miss",
	}, func() (string, error) {
		c := newMemTree()
		c.tree.Insert([]byte("b"), []byte("2"))
		c.tree.Insert([]byte("a"), []byte("1"))
		c.tree.Insert([]byte("c"), []byte("3"))
		c.tree.Insert([]byte("b"), []byte("22"))

		trace.BTree("B+Tree sau 4 thao tác chèn/cập nhật cơ bản", c.tree.root, c.tree.get)

		for k, want := range map[string]string{"a": "1", "b": "22", "c": "3"} {
			got, ok := c.tree.Get([]byte(k))
			if !ok || string(got) != want {
				return string(got), fmt.Errorf("Get(%q) = (%q,%v), kỳ vọng %q", k, got, ok, want)
			}
		}
		if _, ok := c.tree.Get([]byte("z")); ok {
			return "", fmt.Errorf("khóa không tồn tại z phải trả false")
		}
		return fmt.Sprintf("root=%d, pages=%d", c.tree.root, len(c.pages)), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "multi-level-splits-and-no-leak",
		Name:            "Chèn 400 khóa kích hoạt tách nhiều tầng (nodeSplit2) và không rò rỉ trang cũ",
		Kind:            "hidden",
		InputDisplay:    "400 khóa x 48B giá trị (đảo chiều & chèn xen kẽ)",
		ExpectedDisplay: "cây >= 2 tầng, 100% khóa đọc đúng và số trang sống == số trang reachable",
	}, func() (string, error) {
		c := newMemTree()
		ref := make(map[string]string)
		for i := 0; i < 400; i++ {
			k := fmt.Sprintf("k-%04d", (i*73)%400)
			v := fmt.Sprintf("val-%04d-%s", i, bytes.Repeat([]byte("x"), 36))
			c.tree.Insert([]byte(k), []byte(v))
			ref[k] = v
		}

		trace.BTree("B+Tree đa tầng sau 400 khóa (tách nhiều trang)", c.tree.root, c.tree.get)

		if c.tree.root == 0 {
			return "", fmt.Errorf("root không được bằng 0")
		}
		if BNode(c.tree.get(c.tree.root)).btype() != BNODE_NODE {
			return "", fmt.Errorf("400 khóa 48B bắt buộc phải tách thành cây ít nhất 2 tầng")
		}
		for k, want := range ref {
			got, ok := c.tree.Get([]byte(k))
			if !ok || string(got) != want {
				return "", fmt.Errorf("Get(%q) sai: nhận (%q,%v), kỳ vọng %q", k, got, ok, want)
			}
		}
		// Đếm trang reachable từ root để kiểm tra không rò rỉ trang trong c.pages
		reachable := make(map[uint64]bool)
		var walk func(ptr uint64) error
		walk = func(ptr uint64) error {
			if reachable[ptr] {
				return fmt.Errorf("trùng tham chiếu trang %d", ptr)
			}
			reachable[ptr] = true
			node := BNode(c.tree.get(ptr))
			if node.nbytes() > BTREE_PAGE_SIZE {
				return fmt.Errorf("trang %d vượt 4096B (%d)", ptr, node.nbytes())
			}
			for i := uint16(1); i < node.nkeys(); i++ {
				if bytes.Compare(node.getKey(i-1), node.getKey(i)) >= 0 {
					return fmt.Errorf("trang %d mất thứ tự khóa tại vị trí %d", ptr, i)
				}
			}
			if node.btype() == BNODE_NODE {
				for i := uint16(0); i < node.nkeys(); i++ {
					if err := walk(node.getPtr(i)); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err := walk(c.tree.root); err != nil {
			return "", err
		}
		if len(reachable) != len(c.pages) {
			return fmt.Sprintf("reachable=%d, live=%d", len(reachable), len(c.pages)),
				fmt.Errorf("rò rỉ trang cũ: reachable=%d != live=%d (quên tree.del?)", len(reachable), len(c.pages))
		}
		return fmt.Sprintf("keys=%d, live_pages=%d", len(ref), len(c.pages)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-node-split-3-large-kv",
		Name:            "Kích hoạt nodeSplit3 khi chèn cặp KV gần 4000B vào giữa trang gần đầy",
		Kind:            "edge",
		InputDisplay:    "20 khóa ~180B rồi chèn khóa biên 900B + value 2900B vào giữa",
		ExpectedDisplay: "tất cả trang <= 4096B và 100% khóa đọc chính xác",
	}, func() (string, error) {
		c := newMemTree()
		ref := make(map[string]string)
		for i := 0; i < 20; i++ {
			k := fmt.Sprintf("m-%02d", i*2)
			v := string(bytes.Repeat([]byte{'a' + byte(i%26)}, 175))
			c.tree.Insert([]byte(k), []byte(v))
			ref[k] = v
		}
		hugeKey := "m-19-" + string(bytes.Repeat([]byte("K"), 895))
		hugeVal := string(bytes.Repeat([]byte("V"), 2900))
		c.tree.Insert([]byte(hugeKey), []byte(hugeVal))
		ref[hugeKey] = hugeVal

		trace.BTree("B+Tree sau ca biên nodeSplit3 (khóa 900B + value 2900B)", c.tree.root, c.tree.get)

		for pid, raw := range c.pages {
			if BNode(raw).nbytes() > BTREE_PAGE_SIZE {
				return "", fmt.Errorf("trang %d vượt 4096B sau split3: %d", pid, BNode(raw).nbytes())
			}
		}
		for k, want := range ref {
			got, ok := c.tree.Get([]byte(k))
			if !ok || string(got) != want {
				return "", fmt.Errorf("sai giá trị cho khóa len=%d", len(k))
			}
		}
		return fmt.Sprintf("pages=%d, huge_kv_ok=true", len(c.pages)), nil
	})
}
