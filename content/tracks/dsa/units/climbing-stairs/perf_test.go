//go:build !race

package climbingstairs

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 44
	const want = 1134903170

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-44",
		Name:            "Hiệu năng: n = 44 (chặn đệ quy mũ O(2^n))",
		Kind:            "perf",
		InputDisplay:    "n = 44",
		ExpectedDisplay: "1134903170 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := climbStairs(n)
		return checkClimbStairs(got, want)
	})
}
