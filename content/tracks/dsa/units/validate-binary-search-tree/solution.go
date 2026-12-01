package validatebinarysearchtree

import "needcode/content/ds"

func isValidBST(root *ds.TreeNode) bool {
	return validate(root, nil, nil)
}

func validate(node, minNode, maxNode *ds.TreeNode) bool {
	if node == nil {
		return true
	}
	if minNode != nil && node.Val <= minNode.Val {
		return false
	}
	if maxNode != nil && node.Val >= maxNode.Val {
		return false
	}
	return validate(node.Left, minNode, node) && validate(node.Right, node, maxNode)
}
