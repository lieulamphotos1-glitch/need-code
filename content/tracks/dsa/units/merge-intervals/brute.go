//go:build ignore

package mergeintervals

import (
	"cmp"
	"slices"
)

func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}
	merged := make([][]int, 0, len(intervals))
	for _, iv := range intervals {
		start, end := iv[0], iv[1]
		for {
			found := false
			for i := 0; i < len(merged); i++ {
				if merged[i][0] <= end && start <= merged[i][1] {
					if merged[i][0] < start {
						start = merged[i][0]
					}
					if merged[i][1] > end {
						end = merged[i][1]
					}
					last := len(merged) - 1
					merged[i] = merged[last]
					merged = merged[:last]
					found = true
					break
				}
			}
			if !found {
				break
			}
		}
		merged = append(merged, []int{start, end})
	}
	slices.SortFunc(merged, func(a, b []int) int {
		return cmp.Compare(a[0], b[0])
	})
	return merged
}
