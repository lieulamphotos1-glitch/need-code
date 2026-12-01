package houserobberii

func robCircle(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	return max(robLinear(nums[:n-1]), robLinear(nums[1:]))
}

func robLinear(nums []int) int {
	prev2, prev1 := 0, 0
	for _, x := range nums {
		cur := max(prev1, prev2+x)
		prev2, prev1 = prev1, cur
	}
	return prev1
}
