//go:build ignore

package longestrepeatingcharacterreplacement

func characterReplacement(s string, k int) int {
	best := 0
	for i := 0; i < len(s); i++ {
		var freq [26]int
		maxFreq := 0
		for j := i; j < len(s); j++ {
			idx := s[j] - 'A'
			freq[idx]++
			if freq[idx] > maxFreq {
				maxFreq = freq[idx]
			}
			length := j - i + 1
			if length-maxFreq > k {
				break
			}
			if length > best {
				best = length
			}
		}
	}
	return best
}
