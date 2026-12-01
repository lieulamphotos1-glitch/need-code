//go:build ignore

package longestsubstringwithoutrepeating

func allUnique(s string, l, r int) bool {
	var seen [128]bool
	for k := l; k <= r; k++ {
		c := s[k]
		if seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

func lengthOfLongestSubstring(s string) int {
	best := 0
	for i := 0; i < len(s); i++ {
		for j := i; j < len(s); j++ {
			if allUnique(s, i, j) {
				if cur := j - i + 1; cur > best {
					best = cur
				}
			}
		}
	}
	return best
}
