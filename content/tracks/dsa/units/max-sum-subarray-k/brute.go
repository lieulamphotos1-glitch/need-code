//go:build ignore

package maxsumsubarrayk

func maxSumSubarrayK(nums []int, k int) int {
	if k <= 0 || k > len(nums) {
		return 0
	}
	best := 0
	for i := 0; i <= len(nums)-k; i++ {
		sum := 0
		for j := i; j < i+k; j++ {
			sum += nums[j]
		}
		if i == 0 || sum > best {
			best = sum
		}
	}
	return best
}
