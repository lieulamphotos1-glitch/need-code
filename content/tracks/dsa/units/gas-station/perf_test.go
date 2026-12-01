//go:build !race

package gasstation

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	gas := make([]int, n)
	cost := make([]int, n)
	for i := 0; i < n-2; i++ {
		gas[i] = 1
		cost[i] = 1
	}
	gas[n-2] = 0
	cost[n-2] = 2
	gas[n-1] = 3
	cost[n-1] = 1
	want := n - 1

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (trạm xuất phát duy nhất tại n - 1)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, gas[i] = cost[i] = 1 cho i < n - 2, điểm bắt đầu duy nhất tại 99999",
		ExpectedDisplay: "99999 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := canCompleteCircuit(gas, cost)
		return checkInt(got, want)
	})
}
