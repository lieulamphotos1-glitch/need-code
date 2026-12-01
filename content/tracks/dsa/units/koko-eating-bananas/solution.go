package kokoeatingbananas

func minEatingSpeed(piles []int, h int) int {
	maxPile := 0
	for _, p := range piles {
		if p > maxPile {
			maxPile = p
		}
	}
	l, r := 1, maxPile
	limit := int64(h)
	for l < r {
		mid := l + (r-l)/2
		var hours int64
		for _, p := range piles {
			if p <= mid {
				hours++
			} else {
				hours += int64((p-1)/mid + 1)
			}
			if hours > limit {
				break
			}
		}
		if hours <= limit {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}
