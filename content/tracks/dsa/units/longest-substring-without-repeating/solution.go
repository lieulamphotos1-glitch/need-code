package longestsubstringwithoutrepeating

func lengthOfLongestSubstring(s string) int {
	var lastSeen [128]int
	for i := range lastSeen {
		lastSeen[i] = -1
	}
	l, best := 0, 0
	for r := 0; r < len(s); r++ {
		c := s[r]
		if lastSeen[c] >= l {
			l = lastSeen[c] + 1
		}
		lastSeen[c] = r
		if cur := r - l + 1; cur > best {
			best = cur
		}
	}
	return best
}
