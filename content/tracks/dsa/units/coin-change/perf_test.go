//go:build !race

package coinchange

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	coins := []int{1, 2, 5}
	const amount = 40
	const want = 8

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-40",
		Name:            "Hiệu năng: coins=[1,2,5], amount=40 (chặn đệ quy mũ)",
		Kind:            "perf",
		InputDisplay:    "coins=[1, 2, 5], amount=40",
		ExpectedDisplay: "8 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := coinChange(coins, amount)
		return checkCoinChange(got, want)
	})
}
