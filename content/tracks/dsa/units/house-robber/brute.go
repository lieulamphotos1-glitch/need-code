//go:build ignore

package houserobber

func rob(nums []int) int {
	var dfs func(i int) int
	dfs = func(i int) int {
		if i >= len(nums) {
			return 0
		}
		take := nums[i] + dfs(i+2)
		skip := dfs(i + 1)
		return max(take, skip)
	}
	return dfs(0)
}
