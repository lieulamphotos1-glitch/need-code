//go:build !race

package houserobber

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 44
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		nums[i] = (i*7+3)%25 + 1
	}
	const want = 335

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-44",
		Name:            "Hiệu năng: n = 44 (chặn đệ quy mũ O(2^n))",
		Kind:            "perf",
		InputDisplay:    "n = 44 ngôi nhà tuyến tính",
		ExpectedDisplay: "335 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := rob(nums)
		return checkRob(got, want)
	})
}
