package gomapsandsets

import "slices"

func UniqueSorted(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	seen := make(map[int]struct{}, len(nums))
	for _, x := range nums {
		seen[x] = struct{}{}
	}
	out := make([]int, 0, len(seen))
	for x := range seen {
		out = append(out, x)
	}
	slices.Sort(out)
	return out
}

func Intersection(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return []int{}
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	setA := make(map[int]struct{}, len(a))
	for _, x := range a {
		setA[x] = struct{}{}
	}
	common := make(map[int]struct{})
	for _, x := range b {
		if _, ok := setA[x]; ok {
			common[x] = struct{}{}
		}
	}
	out := make([]int, 0, len(common))
	for x := range common {
		out = append(out, x)
	}
	slices.Sort(out)
	return out
}

func MostFrequentKey(words []string) string {
	if len(words) == 0 {
		return ""
	}
	freq := make(map[string]int, len(words))
	for _, w := range words {
		freq[w]++
	}
	bestKey := ""
	bestCount := 0
	for w, count := range freq {
		if count > bestCount || (count == bestCount && w < bestKey) {
			bestKey = w
			bestCount = count
		}
	}
	return bestKey
}
