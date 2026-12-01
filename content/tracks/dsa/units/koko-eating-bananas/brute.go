//go:build ignore

package kokoeatingbananas

func minEatingSpeed(piles []int, h int) int {
	maxPile := 0
	for _, p := range piles {
		if p > maxPile {
			maxPile = p
		}
	}
	limit := int64(h)
	for k := 1; k <= maxPile; k++ {
		mk := int64(k)
		var hours int64
		for _, p := range piles {
			hours += (int64(p) + mk - 1) / mk
			if hours > limit {
				break
			}
		}
		if hours <= limit {
			return k
		}
	}
	return maxPile
}
