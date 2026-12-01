//go:build ignore

package byodb

import (
	"bytes"
	"fmt"
	"testing"

	"needcode/content/testkit"
	"needcode/content/trace"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-leaf-bnode",
		Name:            "Đóng gói và giải mã nút lá 4KB BNode với 3 cặp KV",
		Kind:            "sample",
		InputDisplay:    "leaf: (\"\" -> \"\"), (\"alpha\" -> \"100\"), (\"beta\" -> \"2000\")",
		ExpectedDisplay: "btype=2, nkeys=3, getKey/getVal khớp và nbytes đúng chính xác",
	}, func() (string, error) {
		node := BNode(make([]byte, BTREE_PAGE_SIZE))
		node.setHeader(BNODE_LEAF, 3)
		nodeAppendKV(node, 0, 0, nil, nil)
		nodeAppendKV(node, 1, 0, []byte("alpha"), []byte("100"))
		nodeAppendKV(node, 2, 0, []byte("beta"), []byte("2000"))

		// Luôn phát khung hình giải mã trang 4KB thật (kể cả khi sắp báo lỗi)
		trace.BNode("Trang lá mẫu sau khi gọi nodeAppendKV (3 mục)", 1, node)

		if node.btype() != BNODE_LEAF || node.nkeys() != 3 {
			return fmt.Sprintf("type=%d,nkeys=%d", node.btype(), node.nkeys()),
				fmt.Errorf("header sai: nhận btype=%d nkeys=%d", node.btype(), node.nkeys())
		}
		if string(node.getKey(1)) != "alpha" || string(node.getVal(1)) != "100" {
			return "", fmt.Errorf("KV[1] sai: (%q, %q)", node.getKey(1), node.getVal(1))
		}
		if string(node.getKey(2)) != "beta" || string(node.getVal(2)) != "2000" {
			return "", fmt.Errorf("KV[2] sai: (%q, %q)", node.getKey(2), node.getVal(2))
		}
		// Header(4) + Ptrs(24) + Offsets(6) + KV0(4) + KV1(4+5+3=12) + KV2(4+4+4=12) = 62
		const wantBytes = 4 + 3*8 + 3*2 + 4 + 12 + 12
		if node.nbytes() != wantBytes {
			return fmt.Sprintf("nbytes=%d", node.nbytes()), fmt.Errorf("nbytes=%d, kỳ vọng %d", node.nbytes(), wantBytes)
		}
		return fmt.Sprintf("btype=leaf, nkeys=3, nbytes=%d", node.nbytes()), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "internal-node-pointers",
		Name:            "Đọc/ghi con trỏ 64-bit và khóa phân cách trên nút nội (BNODE_NODE)",
		Kind:            "hidden",
		InputDisplay:    "internal: (ptr=11, k=\"\"), (ptr=22, k=\"k10\"), (ptr=33, k=\"k50\")",
		ExpectedDisplay: "btype=1, ptrs=[11,22,33], keys=[\"\",\"k10\",\"k50\"]",
	}, func() (string, error) {
		node := BNode(make([]byte, BTREE_PAGE_SIZE))
		node.setHeader(BNODE_NODE, 3)
		nodeAppendKV(node, 0, 11, nil, nil)
		nodeAppendKV(node, 1, 22, []byte("k10"), nil)
		nodeAppendKV(node, 2, 33, []byte("k50"), nil)

		trace.BNode("Nút nội 3 nhánh con", 7, node)

		if node.btype() != BNODE_NODE || node.nkeys() != 3 {
			return "", fmt.Errorf("header nút nội sai")
		}
		wantPtrs := []uint64{11, 22, 33}
		wantKeys := []string{"", "k10", "k50"}
		for i := uint16(0); i < 3; i++ {
			if node.getPtr(i) != wantPtrs[i] || string(node.getKey(i)) != wantKeys[i] || len(node.getVal(i)) != 0 {
				return "", fmt.Errorf("mục %d sai: ptr=%d k=%q v=%q", i, node.getPtr(i), node.getKey(i), node.getVal(i))
			}
		}
		return fmt.Sprintf("ptrs=[11,22,33], nbytes=%d", node.nbytes()), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "append-range-copy",
		Name:            "nodeAppendRange sao chép dải KV và cập nhật chuẩn bảng offsets",
		Kind:            "hidden",
		InputDisplay:    "copy 3 mục [1..3] từ nút cũ sang vị trí [1..3] của nút mới sau mục chèn mới",
		ExpectedDisplay: "toàn bộ 4 mục khớp khóa, giá trị, con trỏ và nbytes",
	}, func() (string, error) {
		old := BNode(make([]byte, BTREE_PAGE_SIZE))
		old.setHeader(BNODE_LEAF, 4)
		nodeAppendKV(old, 0, 100, []byte("k0"), []byte("v0"))
		nodeAppendKV(old, 1, 101, []byte("k1"), []byte("val-111"))
		nodeAppendKV(old, 2, 102, []byte("k2"), []byte("val-2222"))
		nodeAppendKV(old, 3, 103, []byte("k3"), []byte("v3"))

		dst := BNode(make([]byte, BTREE_PAGE_SIZE))
		dst.setHeader(BNODE_LEAF, 4)
		nodeAppendKV(dst, 0, 999, []byte("new-first"), []byte("payload"))
		nodeAppendRange(dst, old, 1, 1, 3)

		trace.BNode("Trang mới sau nodeAppendRange", 2, dst)

		if string(dst.getKey(0)) != "new-first" || string(dst.getVal(0)) != "payload" || dst.getPtr(0) != 999 {
			return "", fmt.Errorf("mục 0 bị ghi đè sai")
		}
		for i := uint16(1); i < 4; i++ {
			if dst.getPtr(i) != old.getPtr(i) || !bytes.Equal(dst.getKey(i), old.getKey(i)) || !bytes.Equal(dst.getVal(i), old.getVal(i)) {
				return "", fmt.Errorf("mục %d sau nodeAppendRange không khớp", i)
			}
		}
		return fmt.Sprintf("nkeys=%d, nbytes=%d", dst.nkeys(), dst.nbytes()), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "max-kv-size-fit",
		Name:            "Cặp KV tối đa (1000B key + 3000B val) vừa khít trang 4096B",
		Kind:            "edge",
		InputDisplay:    "key=1000B, val=3000B trên 1 trang lá",
		ExpectedDisplay: "nbytes=4018 <= 4096 và đọc lại nguyên vẹn",
	}, func() (string, error) {
		bigKey := bytes.Repeat([]byte("K"), BTREE_MAX_KEY_SIZE)
		bigVal := bytes.Repeat([]byte("V"), BTREE_MAX_VAL_SIZE)
		node := BNode(make([]byte, BTREE_PAGE_SIZE))
		node.setHeader(BNODE_LEAF, 1)
		nodeAppendKV(node, 0, 0, bigKey, bigVal)
		if node.nbytes() != 4+8+2+4+BTREE_MAX_KEY_SIZE+BTREE_MAX_VAL_SIZE || node.nbytes() > BTREE_PAGE_SIZE {
			return fmt.Sprintf("nbytes=%d", node.nbytes()), fmt.Errorf("kích thước biên lớn sai: %d", node.nbytes())
		}
		if !bytes.Equal(node.getKey(0), bigKey) || !bytes.Equal(node.getVal(0), bigVal) {
			return "", fmt.Errorf("dữ liệu key/val 4000B đọc lại không khớp")
		}
		return fmt.Sprintf("nbytes=%d <= %d", node.nbytes(), BTREE_PAGE_SIZE), nil
	})
}
