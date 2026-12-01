package topkfrequentelements

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int)
	maxFreq := 0
	for _, x := range nums {
		freq[x]++
		if freq[x] > maxFreq {
			maxFreq = freq[x]
		}
	}
	buckets := make([][]int, maxFreq+1)
	for val, count := range freq {
		buckets[count] = append(buckets[count], val)
	}
	res := make([]int, 0, k)
	for count := maxFreq; count >= 1 && len(res) < k; count-- {
		for _, val := range buckets[count] {
			res = append(res, val)
			if len(res) == k {
				break
			}
		}
	}
	return res
}
