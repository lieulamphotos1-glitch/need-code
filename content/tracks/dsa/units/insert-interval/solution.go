package insertinterval

func insert(intervals [][]int, newInterval []int) [][]int {
	res := make([][]int, 0, len(intervals)+1)
	start, end := newInterval[0], newInterval[1]
	i, n := 0, len(intervals)

	for i < n && intervals[i][1] < start {
		res = append(res, []int{intervals[i][0], intervals[i][1]})
		i++
	}
	for i < n && intervals[i][0] <= end {
		start = min(start, intervals[i][0])
		end = max(end, intervals[i][1])
		i++
	}
	res = append(res, []int{start, end})
	for i < n {
		res = append(res, []int{intervals[i][0], intervals[i][1]})
		i++
	}
	return res
}
