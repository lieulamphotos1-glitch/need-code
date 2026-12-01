package invertbinarytree

import "needcode/content/ds"

func invertTree(root *ds.TreeNode) *ds.TreeNode {
	if root == nil {
		return nil
	}
	root.Left, root.Right = invertTree(root.Right), invertTree(root.Left)
	return root
}
