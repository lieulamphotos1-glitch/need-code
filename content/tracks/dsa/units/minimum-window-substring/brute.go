//go:build ignore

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

	bestLen := len(s) + 1
	bestStart := 0
	for i := 0; i < len(s); i++ {
		var have [128]int
		formed := 0
		for j := i; j < len(s); j++ {
			c := s[j]
			if need[c] > 0 {
				have[c]++
				if have[c] == need[c] {
					formed++
				}
			}
			if formed == required {
				if curLen := j - i + 1; curLen < bestLen {
					bestLen = curLen
					bestStart = i
				}
				break
			}
		}
	}
	if bestLen > len(s) {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
