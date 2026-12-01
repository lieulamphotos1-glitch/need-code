//go:build ignore

package climbingstairs

func climbStairs(n int) int {
	if n <= 0 {
		return 0
	}
	if n <= 2 {
		return n
	}
	return climbStairs(n-1) + climbStairs(n-2)
}
