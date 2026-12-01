//go:build ignore

package gasstation

func canCompleteCircuit(gas []int, cost []int) int {
	n := len(gas)
	if n == 0 || n != len(cost) {
		return -1
	}
	for start := 0; start < n; start++ {
		tank := 0
		ok := true
		for step := 0; step < n; step++ {
			idx := start + step
			if idx >= n {
				idx -= n
			}
			tank += gas[idx] - cost[idx]
			if tank < 0 {
				ok = false
				break
			}
		}
		if ok {
			return start
		}
	}
	return -1
}
