package kthlargestelementinarray

func siftDownMin(h []int, i int) {
	n := len(h)
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		smallest := left
		if right := left + 1; right < n && h[right] < h[left] {
			smallest = right
		}
		if h[i] <= h[smallest] {
			break
		}
		h[i], h[smallest] = h[smallest], h[i]
		i = smallest
	}
}

func findKthLargest(nums []int, k int) int {
	h := make([]int, k)
	copy(h, nums[:k])
	for i := k/2 - 1; i >= 0; i-- {
		siftDownMin(h, i)
	}

	for _, x := range nums[k:] {
		if x > h[0] {
			h[0] = x
			siftDownMin(h, 0)
		}
	}
	return h[0]
}
