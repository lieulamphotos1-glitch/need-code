package besttimetobuyandsellstock

func maxProfit(prices []int) int {
	if len(prices) < 2 {
		return 0
	}
	l := 0
	best := 0
	for r := 1; r < len(prices); r++ {
		if prices[r] < prices[l] {
			l = r
		} else if profit := prices[r] - prices[l]; profit > best {
			best = profit
		}
	}
	return best
}
