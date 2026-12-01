package nonoverlappingintervals

import (
	"cmp"
	"slices"
)

func eraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) <= 1 {
		return 0
	}
	slices.SortFunc(intervals, func(a, b []int) int {
		return cmp.Compare(a[1], b[1])
	})
	removed := 0
	prevEnd := intervals[0][1]
	for _, iv := range intervals[1:] {
		if iv[0] < prevEnd {
			removed++
		} else {
			prevEnd = iv[1]
		}
	}
	return removed
}
