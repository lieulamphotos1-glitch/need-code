package minimumwindowsubstring

func minWindow(s string, t string) string {
	if len(t) == 0 || len(s) < len(t) {
		return ""
	}
	var need [128]int
	required := 0
	for i := 0; i < len(t); i++ {
		c := t[i]
		if need[c] == 0 {
			required++
		}
		need[c]++
	}

	var have [128]int
	formed := 0
	l := 0
	bestLen := len(s) + 1
	bestStart := 0

	for r := 0; r < len(s); r++ {
		c := s[r]
		if need[c] > 0 {
			have[c]++
			if have[c] == need[c] {
				formed++
			}
		}
		for formed == required {
			if curLen := r - l + 1; curLen < bestLen {
				bestLen = curLen
				bestStart = l
			}
			lc := s[l]
			if need[lc] > 0 {
				if have[lc] == need[lc] {
					formed--
				}
				have[lc]--
			}
			l++
		}
	}
	if bestLen > len(s) {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
