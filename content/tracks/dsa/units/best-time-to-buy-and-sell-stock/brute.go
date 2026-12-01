//go:build ignore

package besttimetobuyandsellstock

func maxProfit(prices []int) int {
	best := 0
	for i := 0; i < len(prices); i++ {
		for j := i + 1; j < len(prices); j++ {
			if profit := prices[j] - prices[i]; profit > best {
				best = profit
			}
		}
	}
	return best
}
