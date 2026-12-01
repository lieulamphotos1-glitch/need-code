//go:build ignore

package coinchange

func coinChange(coins []int, amount int) int {
	if amount < 0 {
		return -1
	}
	const impossible = 1 << 30
	var dfs func(rem int) int
	dfs = func(rem int) int {
		if rem == 0 {
			return 0
		}
		if rem < 0 {
			return impossible
		}
		best := impossible
		for _, c := range coins {
			if c <= 0 {
				continue
			}
			sub := dfs(rem - c)
			if sub+1 < best {
				best = sub + 1
			}
		}
		return best
	}
	ans := dfs(amount)
	if ans >= impossible {
		return -1
	}
	return ans
}
