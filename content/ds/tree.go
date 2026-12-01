package ds

import (
	"encoding/json"
	"fmt"
)

// TreeNode la nut cay nhi phan dung chung cho cac bai Trees.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// IntPtr tao con tro int tien loi khi khoi tao mang level-order.
func IntPtr(v int) *int {
	return &v
}

// BuildTree dung cay nhi phan tu mang level-order co nil.
func BuildTree(vals []*int) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}
	root := &TreeNode{Val: *vals[0]}
	queue := []*TreeNode{root}
	i := 1
	for len(queue) > 0 && i < len(vals) {
		cur := queue[0]
		queue = queue[1:]
		if i < len(vals) && vals[i] != nil {
			cur.Left = &TreeNode{Val: *vals[i]}
			queue = append(queue, cur.Left)
		}
		i++
		if i < len(vals) && vals[i] != nil {
			cur.Right = &TreeNode{Val: *vals[i]}
			queue = append(queue, cur.Right)
		}
		i++
	}
	return root
}

// BuildTreeJSON giai ma chuoi JSON mang level-order dang [3,9,20,null,null,15,7] thanh cay nhi phan.
func BuildTreeJSON(raw string) (*TreeNode, error) {
	var vals []*int
	if err := json.Unmarshal([]byte(raw), &vals); err != nil {
		return nil, fmt.Errorf("khong doc duoc cay nhi phan JSON: %w", err)
	}
	return BuildTree(vals), nil
}

// TreeToSlice chuyen cay nhi phan sang mang level-order va cat nil du o cuoi.
func TreeToSlice(root *TreeNode) []*int {
	if root == nil {
		return []*int{}
	}
	out := make([]*int, 0)
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == nil {
			out = append(out, nil)
			continue
		}
		v := cur.Val
		out = append(out, &v)
		queue = append(queue, cur.Left, cur.Right)
	}
	for len(out) > 0 && out[len(out)-1] == nil {
		out = out[:len(out)-1]
	}
	return out
}

// TreeToJSON chuyen cay nhi phan sang chuoi JSON level-order de hien thi va so sanh.
func TreeToJSON(root *TreeNode) string {
	raw, _ := json.Marshal(TreeToSlice(root))
	return string(raw)
}

// TreesEqual so sanh cau truc va gia tri hai cay nhi phan.
func TreesEqual(a, b *TreeNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil || a.Val != b.Val {
		return false
	}
	return TreesEqual(a.Left, b.Left) && TreesEqual(a.Right, b.Right)
}

// FindNode tim nut dau tien co gia tri bang val trong cay nhi phan.
func FindNode(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Val == val {
		return root
	}
	if left := FindNode(root.Left, val); left != nil {
		return left
	}
	return FindNode(root.Right, val)
}
