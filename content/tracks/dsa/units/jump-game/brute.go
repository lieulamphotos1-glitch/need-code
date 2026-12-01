//go:build ignore

package jumpgame

func canJump(nums []int) bool {
	n := len(nums)
	if n <= 1 {
		return true
	}
	dp := make([]bool, n)
	dp[n-1] = true
	for i := n - 2; i >= 0; i-- {
		limit := i + nums[i]
		if limit >= n-1 {
			limit = n - 1
		}
		for j := i + 1; j <= limit; j++ {
			if dp[j] {
				dp[i] = true
				break
			}
		}
	}
	return dp[0]
}
