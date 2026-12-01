package longestconsecutivesequence

func longestConsecutive(nums []int) int {
	set := make(map[int]struct{})
	for _, x := range nums {
		set[x] = struct{}{}
	}
	best := 0
	for x := range set {
		if _, hasPrev := set[x-1]; hasPrev {
			continue
		}
		length := 1
		for {
			if _, ok := set[x+length]; !ok {
				break
			}
			length++
		}
		if length > best {
			best = length
		}
	}
	return best
}
