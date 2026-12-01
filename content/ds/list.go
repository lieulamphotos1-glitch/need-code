package ds

import (
	"encoding/json"
	"fmt"
)

// ListNode la nut danh sach lien ket don dung chung cho các bai Linked List.
type ListNode struct {
	Val  int
	Next *ListNode
}

// BuildList tao danh sach lien ket don tu mang so nguyen.
func BuildList(vals []int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

// BuildCyclicList tao danh sach lien ket co chu trinh tai vi tri pos (pos < 0 la khong chu trinh).
func BuildCyclicList(vals []int, pos int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	nodes := make([]*ListNode, len(vals))
	for i, v := range vals {
		nodes[i] = &ListNode{Val: v}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}
	if pos >= 0 && pos < len(nodes) {
		nodes[len(nodes)-1].Next = nodes[pos]
	}
	return nodes[0]
}

// ListToSliceBounded duyet danh sach co chan chu trinh va gioi han so nut.
func ListToSliceBounded(head *ListNode, limit int) ([]int, bool) {
	if limit <= 0 {
		limit = 100000
	}
	seen := make(map[*ListNode]struct{})
	out := make([]int, 0)
	for cur := head; cur != nil; cur = cur.Next {
		if _, ok := seen[cur]; ok {
			return out, true
		}
		if len(out) >= limit {
			return out, true
		}
		seen[cur] = struct{}{}
		out = append(out, cur.Val)
	}
	return out, false
}

// ListToSlice chuyen danh sach lien ket khong chu trinh thanh mang gia tri.
func ListToSlice(head *ListNode) []int {
	vals, _ := ListToSliceBounded(head, 100000)
	return vals
}

// ListsEqual so sanh hai danh sach lien ket (tu choi danh sach co chu trinh).
func ListsEqual(a, b *ListNode) bool {
	va, cycA := ListToSliceBounded(a, 100000)
	vb, cycB := ListToSliceBounded(b, 100000)
	if cycA || cycB || len(va) != len(vb) {
		return false
	}
	for i := range va {
		if va[i] != vb[i] {
			return false
		}
	}
	return true
}

// FormatList bieu dien danh sach lien ket duoi dang chuoi JSON mang cho giao dien.
func FormatList(head *ListNode) string {
	vals, cyc := ListToSliceBounded(head, 1000)
	raw, _ := json.Marshal(vals)
	if cyc {
		return fmt.Sprintf("%s (co chu trinh)", string(raw))
	}
	return string(raw)
}
