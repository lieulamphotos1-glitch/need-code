//go:build ignore

package threesum

import "slices"

func threeSum(nums []int) [][]int {
	n := len(nums)
	seen := make(map[[3]int]struct{})
	res := make([][]int, 0)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				if nums[i]+nums[j]+nums[k] == 0 {
					t := []int{nums[i], nums[j], nums[k]}
					slices.Sort(t)
					key := [3]int{t[0], t[1], t[2]}
					if _, ok := seen[key]; !ok {
						seen[key] = struct{}{}
						res = append(res, t)
					}
				}
			}
		}
	}
	return res
}
