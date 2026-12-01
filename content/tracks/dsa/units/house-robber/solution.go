package houserobber

func rob(nums []int) int {
	prev2, prev1 := 0, 0
	for _, x := range nums {
		cur := max(prev1, prev2+x)
		prev2, prev1 = prev1, cur
	}
	return prev1
}
