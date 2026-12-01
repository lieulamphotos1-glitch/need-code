package gasstation

func canCompleteCircuit(gas []int, cost []int) int {
	if len(gas) == 0 || len(gas) != len(cost) {
		return -1
	}
	totalTank := 0
	curTank := 0
	start := 0
	for i := 0; i < len(gas); i++ {
		diff := gas[i] - cost[i]
		totalTank += diff
		curTank += diff
		if curTank < 0 {
			start = i + 1
			curTank = 0
		}
	}
	if totalTank < 0 {
		return -1
	}
	return start
}
