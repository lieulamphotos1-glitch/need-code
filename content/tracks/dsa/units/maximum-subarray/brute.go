//go:build ignore

package maximumsubarray

func maxSubArray(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	best := nums[0]
	for i := 0; i < len(nums); i++ {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum > best {
				best = sum
			}
		}
	}
	return best
}
