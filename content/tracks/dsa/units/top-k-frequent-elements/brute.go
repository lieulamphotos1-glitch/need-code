//go:build ignore

package topkfrequentelements

func topKFrequent(nums []int, k int) []int {
	freq := make(map[int]int, len(nums))
	for _, x := range nums {
		freq[x]++
	}
	res := make([]int, 0, k)
	for step := 0; step < k; step++ {
		bestVal := 0
		bestCnt := -1
		for val, cnt := range freq {
			if cnt > bestCnt {
				bestCnt = cnt
				bestVal = val
			}
		}
		res = append(res, bestVal)
		delete(freq, bestVal)
	}
	return res
}
