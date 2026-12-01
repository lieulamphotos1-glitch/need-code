package maxsumsubarrayk

func maxSumSubarrayK(nums []int, k int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	windowSum := 0
	for i := 0; i < k; i++ {
		windowSum += nums[i]
	}
	best := windowSum
	for r := k; r < len(nums); r++ {
		windowSum += nums[r] - nums[r-k]
		if windowSum > best {
			best = windowSum
		}
	}
	return best
}
