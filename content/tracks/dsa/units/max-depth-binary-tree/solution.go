package maxdepthbinarytree

import "needcode/content/ds"

func maxDepth(root *ds.TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
}
