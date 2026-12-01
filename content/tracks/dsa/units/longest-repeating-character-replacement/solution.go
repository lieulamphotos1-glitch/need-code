package longestrepeatingcharacterreplacement

func characterReplacement(s string, k int) int {
	var freq [26]int
	l, maxFreq, best := 0, 0, 0
	for r := 0; r < len(s); r++ {
		idx := s[r] - 'A'
		freq[idx]++
		if freq[idx] > maxFreq {
			maxFreq = freq[idx]
		}
		for (r-l+1)-maxFreq > k {
			freq[s[l]-'A']--
			l++
		}
		if cur := r - l + 1; cur > best {
			best = cur
		}
	}
	return best
}
