//go:build ignore

package jumpgameii

func jump(nums []int) int {
	n := len(nums)
	if n <= 1 {
		return 0
	}
	const inf = 1 << 30
	dp := make([]int, n)
	for i := 1; i < n; i++ {
		dp[i] = inf
	}
	for i := 0; i < n-1; i++ {
		if dp[i] == inf {
			continue
		}
		limit := i + nums[i]
		if limit >= n {
			limit = n - 1
		}
		nextCost := dp[i] + 1
		for j := i + 1; j <= limit; j++ {
			if nextCost < dp[j] {
				dp[j] = nextCost
			}
		}
	}
	return dp[n-1]
}
