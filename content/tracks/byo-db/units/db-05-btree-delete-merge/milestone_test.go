//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"math/rand/v2"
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

func verifyInvariants(c *memTree, ref map[string]string) error {
	if c.tree.root == 0 {
		if len(ref) != 0 || len(c.pages) != 0 {
			return fmt.Errorf("root=0 nhưng ref=%d pages=%d", len(ref), len(c.pages))
		}
		return nil
	}
	reachable := make(map[uint64]bool)
	leafDepth := -1
	gotKeys := make(map[string]string)

	var walk func(ptr uint64, depth int, minKey []byte) error
	walk = func(ptr uint64, depth int, minKey []byte) error {
		if reachable[ptr] {
			return fmt.Errorf("chu trình/trùng tham chiếu trang %d", ptr)
		}
		reachable[ptr] = true
		raw, ok := c.pages[ptr]
		if !ok {
			return fmt.Errorf("con trỏ trang treo %d", ptr)
		}
		node := BNode(raw)
		if node.nbytes() > BTREE_PAGE_SIZE {
			return fmt.Errorf("trang %d vượt 4096B (%d)", ptr, node.nbytes())
		}
		if node.nkeys() == 0 {
			return fmt.Errorf("trang %d rỗng nkeys=0", ptr)
		}
		if minKey != nil && !bytes.Equal(node.getKey(0), minKey) {
			return fmt.Errorf("khóa đầu trang %d (%q) không khớp separator cha (%q)", ptr, node.getKey(0), minKey)
		}
		for i := uint16(1); i < node.nkeys(); i++ {
			if bytes.Compare(node.getKey(i-1), node.getKey(i)) >= 0 {
				return fmt.Errorf("trang %d mất thứ tự khóa tại %d", ptr, i)
			}
		}
		switch node.btype() {
		case BNODE_LEAF:
			if leafDepth == -1 {
				leafDepth = depth
			} else if leafDepth != depth {
				return fmt.Errorf("cây mất cân bằng: độ sâu lá %d != %d", depth, leafDepth)
			}
			for i := uint16(0); i < node.nkeys(); i++ {
				k := node.getKey(i)
				if len(k) == 0 {
					continue
				}
				gotKeys[string(k)] = string(node.getVal(i))
			}
		case BNODE_NODE:
			for i := uint16(0); i < node.nkeys(); i++ {
				if err := walk(node.getPtr(i), depth+1, node.getKey(i)); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("btype không hợp lệ tại trang %d: %d", ptr, node.btype())
		}
		return nil
	}

	if err := walk(c.tree.root, 0, []byte{}); err != nil {
		return err
	}
	if len(reachable) != len(c.pages) {
		return fmt.Errorf("rò rỉ trang: reachable=%d != live=%d", len(reachable), len(c.pages))
	}
	if len(gotKeys) != len(ref) {
		return fmt.Errorf("số lượng khóa lệch oracle: tree=%d != map=%d", len(gotKeys), len(ref))
	}
	for k, want := range ref {
		if got, ok := gotKeys[k]; !ok || got != want {
			return fmt.Errorf("khóa %q lệch oracle: tree=(%q,%v), want=%q", k, got, ok, want)
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-delete-basic",
		Name:            "Xóa khóa tồn tại và không tồn tại trên B+Tree",
		Kind:            "sample",
		InputDisplay:    "Insert(a,b,c) -> Delete(b)=true -> Delete(z)=false",
		ExpectedDisplay: "Get(b)=false, Get(a)=1, Get(c)=3",
	}, func() (string, error) {
		c := newMemTree()
		c.tree.Insert([]byte("a"), []byte("1"))
		c.tree.Insert([]byte("b"), []byte("2"))
		c.tree.Insert([]byte("c"), []byte("3"))

		if !c.tree.Delete([]byte("b")) {
			trace.BTree("Sau khi Delete(b) thất bại", c.tree.root, c.tree.get)
			return "", fmt.Errorf("Delete(b) phải trả về true")
		}
		if c.tree.Delete([]byte("z")) {
			return "", fmt.Errorf("Delete(z) phải trả về false")
		}
		trace.BTree("B+Tree sau Delete(b)", c.tree.root, c.tree.get)

		if _, ok := c.tree.Get([]byte("b")); ok {
			return "", fmt.Errorf("b vẫn còn sau khi xóa")
		}
		ref := map[string]string{"a": "1", "c": "3"}
		if err := verifyInvariants(c, ref); err != nil {
			return "", err
		}
		return fmt.Sprintf("root=%d, pages=%d", c.tree.root, len(c.pages)), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "merge-and-root-shrink",
		Name:            "Gộp trang dưới ngưỡng 1/4 và thu gọn chiều cao gốc về 1 lá",
		Kind:            "hidden",
		InputDisplay:    "chèn 260 khóa tách nhiều tầng rồi xóa 255 khóa",
		ExpectedDisplay: "gốc co về nút lá đơn, 5 khóa còn lại nguyên vẹn, 0 rò rỉ trang",
	}, func() (string, error) {
		c := newMemTree()
		ref := make(map[string]string)
		for i := 0; i < 260; i++ {
			k := fmt.Sprintf("item-%04d", i)
			v := fmt.Sprintf("payload-%04d-%s", i, bytes.Repeat([]byte("p"), 40))
			c.tree.Insert([]byte(k), []byte(v))
			ref[k] = v
		}
		trace.BTree("Trước khi xóa hàng loạt (đa tầng)", c.tree.root, c.tree.get)

		if BNode(c.tree.get(c.tree.root)).btype() != BNODE_NODE {
			return "", fmt.Errorf("260 khóa phải tạo cây đa tầng trước khi xóa")
		}
		for i := 5; i < 260; i++ {
			k := fmt.Sprintf("item-%04d", i)
			if !c.tree.Delete([]byte(k)) {
				return "", fmt.Errorf("Delete(%s) thất bại", k)
			}
			delete(ref, k)
		}
		trace.BTree("Sau khi xóa 255/260 khóa (đã gộp về 1 lá)", c.tree.root, c.tree.get)

		if err := verifyInvariants(c, ref); err != nil {
			return "", err
		}
		if len(c.pages) != 1 || BNode(c.tree.get(c.tree.root)).btype() != BNODE_LEAF {
			return fmt.Sprintf("pages=%d", len(c.pages)),
				fmt.Errorf("kỳ vọng cây co về đúng 1 trang lá, nhận %d trang", len(c.pages))
		}
		return fmt.Sprintf("remaining=5, pages=%d", len(c.pages)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "oracle-1500-mixed-ops",
		Name:            "Làn sóng 1,500 thao tác chèn/cập nhật/xóa ngẫu nhiên đối chiếu Go map oracle",
		Kind:            "hidden",
		InputDisplay:    "seed cố định, 1,500 lệnh hỗn hợp (Insert/Update/Delete) + xóa sạch cuối sóng",
		ExpectedDisplay: "100% khớp map oracle, cây cân bằng và 0 trang rò rỉ",
	}, func() (string, error) {
		rng := rand.New(rand.NewPCG(20261201, 5))
		c := newMemTree()
		ref := make(map[string]string)

		for step := 0; step < 1500; step++ {
			id := rng.IntN(320)
			k := fmt.Sprintf("k-%03d", id)
			op := rng.IntN(10)
			if op < 6 {
				vLen := 4 + rng.IntN(96)
				v := fmt.Sprintf("s%04d-%s", step, bytes.Repeat([]byte{'a' + byte(id%26)}, vLen))
				c.tree.Insert([]byte(k), []byte(v))
				ref[k] = v
			} else {
				_, existed := ref[k]
				deleted := c.tree.Delete([]byte(k))
				if deleted != existed {
					return "", fmt.Errorf("bước %d: Delete(%s)=%v nhưng oracle existed=%v", step, k, deleted, existed)
				}
				delete(ref, k)
			}
			if step%150 == 149 {
				if err := verifyInvariants(c, ref); err != nil {
					return "", fmt.Errorf("bước %d vi phạm bất biến: %w", step, err)
				}
			}
		}

		trace.BTree("B+Tree sau 1,500 thao tác hỗn hợp", c.tree.root, c.tree.get)

		if err := verifyInvariants(c, ref); err != nil {
			return "", err
		}
		// Xóa toàn bộ khóa còn lại để kiểm tra biên cây rỗng hoàn toàn
		for k := range ref {
			if !c.tree.Delete([]byte(k)) {
				return "", fmt.Errorf("xóa khóa cuối %s thất bại", k)
			}
			delete(ref, k)
		}
		if err := verifyInvariants(c, ref); err != nil {
			return "", fmt.Errorf("sau khi xóa sạch toàn bộ khóa: %w", err)
		}
		return fmt.Sprintf("ops=1500, final_pages=%d", len(c.pages)), nil
	})
}
