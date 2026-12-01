package kthsmallestelementinbst

import "needcode/content/ds"

func kthSmallest(root *ds.TreeNode, k int) int {
	var stack []*ds.TreeNode
	cur := root
	for cur != nil || len(stack) > 0 {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		k--
		if k == 0 {
			return cur.Val
		}
		cur = cur.Right
	}
	return 0
}
