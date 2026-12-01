package reorderlist

import "needcode/content/ds"

func reorderList(head *ds.ListNode) {
	if head == nil || head.Next == nil {
		return
	}

	// 1. Tìm nút cuối của nửa đầu danh sách.
	slow, fast := head, head.Next
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// 2. Ngắt đôi danh sách và đảo ngược nửa sau tại chỗ.
	second := slow.Next
	slow.Next = nil
	var prev *ds.ListNode
	for second != nil {
		next := second.Next
		second.Next = prev
		prev = second
		second = next
	}

	// 3. Trộn xen kẽ nửa đầu và nửa sau đã đảo ngược.
	first, second := head, prev
	for second != nil {
		tmp1, tmp2 := first.Next, second.Next
		first.Next = second
		second.Next = tmp1
		first, second = tmp1, tmp2
	}
}
