package constructbinarytreefrompreorderinorder

import "needcode/content/ds"

func buildTree(preorder []int, inorder []int) *ds.TreeNode {
	if len(preorder) == 0 || len(preorder) != len(inorder) {
		return nil
	}
	nodes := make([]ds.TreeNode, len(preorder))
	root := &nodes[0]
	root.Val = preorder[0]
	stack := make([]*ds.TreeNode, 1, len(preorder))
	stack[0] = root
	inIdx := 0

	for i := 1; i < len(preorder); i++ {
		node := &nodes[i]
		node.Val = preorder[i]
		top := stack[len(stack)-1]
		if inIdx < len(inorder) && top.Val != inorder[inIdx] {
			top.Left = node
			stack = append(stack, node)
		} else {
			var parent *ds.TreeNode
			for len(stack) > 0 && inIdx < len(inorder) && stack[len(stack)-1].Val == inorder[inIdx] {
				parent = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				inIdx++
			}
			if parent != nil {
				parent.Right = node
			}
			stack = append(stack, node)
		}
	}
	return root
}
