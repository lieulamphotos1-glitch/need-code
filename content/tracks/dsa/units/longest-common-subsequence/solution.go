package longestcommonsubsequence

func longestCommonSubsequence(text1 string, text2 string) int {
	if len(text1) < len(text2) {
		text1, text2 = text2, text1
	}
	n := len(text2)
	prev := make([]int, n+1)
	cur := make([]int, n+1)
	for i := 1; i <= len(text1); i++ {
		c1 := text1[i-1]
		for j := 1; j <= n; j++ {
			if c1 == text2[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev
	}
	return prev[n]
}
