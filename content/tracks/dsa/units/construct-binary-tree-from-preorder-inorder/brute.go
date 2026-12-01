//go:build ignore

package constructbinarytreefrompreorderinorder

import "needcode/content/ds"

func buildTree(preorder []int, inorder []int) *ds.TreeNode {
	if len(preorder) == 0 || len(preorder) != len(inorder) {
		return nil
	}
	rootVal := preorder[0]
	mid := 0
	for mid < len(inorder) && inorder[mid] != rootVal {
		mid++
	}
	return &ds.TreeNode{
		Val:   rootVal,
		Left:  buildTree(preorder[1:1+mid], inorder[:mid]),
		Right: buildTree(preorder[1+mid:], inorder[mid+1:]),
	}
}
