package subsets

import "slices"

func subsets(nums []int) [][]int {
	res := make([][]int, 0, 1<<len(nums))
	path := make([]int, 0, len(nums))

	var dfs func(start int)
	dfs = func(start int) {
		snap := slices.Clone(path)
		if snap == nil {
			snap = []int{}
		}
		res = append(res, snap)

		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}

	dfs(0)
	return res
}
