package reverselinkedlist

import "needcode/content/ds"

func reverseList(head *ds.ListNode) *ds.ListNode {
	var prev *ds.ListNode
	cur := head
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev = cur
		cur = next
	}
	return prev
}
