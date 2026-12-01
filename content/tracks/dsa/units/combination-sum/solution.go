package combinationsum

import "slices"

func combinationSum(candidates []int, target int) [][]int {
	sorted := slices.Clone(candidates)
	slices.Sort(sorted)

	var res [][]int
	path := make([]int, 0)

	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			res = append(res, slices.Clone(path))
			return
		}
		for i := start; i < len(sorted); i++ {
			if sorted[i] > remain {
				break
			}
			path = append(path, sorted[i])
			dfs(i, remain-sorted[i])
			path = path[:len(path)-1]
		}
	}

	dfs(0, target)
	if res == nil {
		return [][]int{}
	}
	return res
}
