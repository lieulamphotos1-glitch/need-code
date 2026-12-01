package middleoflinkedlist

import "needcode/content/ds"

func middleNode(head *ds.ListNode) *ds.ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}
