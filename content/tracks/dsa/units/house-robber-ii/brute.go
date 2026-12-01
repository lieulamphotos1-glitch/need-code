//go:build ignore

package houserobberii

func robCircle(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	return max(robLinearBrute(nums[:n-1], 0), robLinearBrute(nums[1:], 0))
}

func robLinearBrute(nums []int, i int) int {
	if i >= len(nums) {
		return 0
	}
	take := nums[i] + robLinearBrute(nums, i+2)
	skip := robLinearBrute(nums, i+1)
	return max(take, skip)
}
