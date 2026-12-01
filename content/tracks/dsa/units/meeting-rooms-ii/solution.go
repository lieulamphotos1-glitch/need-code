package meetingroomsii

import "slices"

func minMeetingRooms(intervals [][]int) int {
	n := len(intervals)
	if n == 0 {
		return 0
	}
	starts := make([]int, n)
	ends := make([]int, n)
	for i, iv := range intervals {
		starts[i] = iv[0]
		ends[i] = iv[1]
	}
	slices.Sort(starts)
	slices.Sort(ends)

	rooms, maxRooms := 0, 0
	e := 0
	for _, s := range starts {
		for e < n && ends[e] <= s {
			rooms--
			e++
		}
		rooms++
		if rooms > maxRooms {
			maxRooms = rooms
		}
	}
	return maxRooms
}
