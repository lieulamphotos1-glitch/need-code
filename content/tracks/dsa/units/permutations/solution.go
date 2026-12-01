package permutations

import "slices"

func permute(nums []int) [][]int {
	n := len(nums)
	fact := 1
	for i := 2; i <= n; i++ {
		fact *= i
	}
	res := make([][]int, 0, fact)
	path := make([]int, 0, n)
	used := make([]bool, n)

	var dfs func()
	dfs = func() {
		if len(path) == n {
			res = append(res, slices.Clone(path))
			return
		}
		for i := 0; i < n; i++ {
			if used[i] {
				continue
			}
			used[i] = true
			path = append(path, nums[i])
			dfs()
			path = path[:len(path)-1]
			used[i] = false
		}
	}

	dfs()
	return res
}
