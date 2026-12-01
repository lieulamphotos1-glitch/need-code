package subtreeofanothertree

import "needcode/content/ds"

func isSubtree(root *ds.TreeNode, subRoot *ds.TreeNode) bool {
	if subRoot == nil {
		return true
	}
	if root == nil {
		return false
	}
	if isIdentical(root, subRoot) {
		return true
	}
	return isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot)
}

func isIdentical(a, b *ds.TreeNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil || a.Val != b.Val {
		return false
	}
	return isIdentical(a.Left, b.Left) && isIdentical(a.Right, b.Right)
}
