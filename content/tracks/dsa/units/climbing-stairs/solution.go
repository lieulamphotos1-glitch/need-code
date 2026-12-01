package climbingstairs

func climbStairs(n int) int {
	if n <= 0 {
		return 0
	}
	if n <= 2 {
		return n
	}
	prev2, prev1 := 1, 2
	for i := 3; i <= n; i++ {
		prev2, prev1 = prev1, prev2+prev1
	}
	return prev1
}
