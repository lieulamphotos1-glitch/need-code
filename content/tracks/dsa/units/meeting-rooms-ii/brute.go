//go:build ignore

package meetingroomsii

func minMeetingRooms(intervals [][]int) int {
	maxRooms := 0
	for _, cur := range intervals {
		t := cur[0]
		active := 0
		for _, iv := range intervals {
			if iv[0] <= t && t < iv[1] {
				active++
			}
		}
		if active > maxRooms {
			maxRooms = active
		}
	}
	return maxRooms
}
