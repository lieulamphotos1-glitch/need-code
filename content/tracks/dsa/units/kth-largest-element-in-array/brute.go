//go:build ignore

package kthlargestelementinarray

import "slices"

// Cách thô O(k * n): lặp k lần quét tuyến tính để chọn phần tử lớn nhất còn lại.
func findKthLargest(nums []int, k int) int {
	work := slices.Clone(nums)
	n := len(work)
	for step := 0; step < k; step++ {
		end := n - 1 - step
		maxIdx := 0
		for i := 1; i <= end; i++ {
			if work[i] > work[maxIdx] {
				maxIdx = i
			}
		}
		work[maxIdx], work[end] = work[end], work[maxIdx]
	}
	return work[n-k]
}
