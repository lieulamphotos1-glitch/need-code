//go:build !race

package jumpgameii

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 80000
	nums := make([]int, n)
	for i := 0; i < n-2; i++ {
		nums[i] = n - 2 - i
	}
	nums[n-2] = 1
	nums[n-1] = 0

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 (bước nhảy lớn giảm dần, bẫy DP O(n^2))",
		Kind:            "perf",
		InputDisplay:    "n = 80,000, nums[i] = n - 2 - i với nums[n-2] = 1",
		ExpectedDisplay: "2 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := jump(nums)
		return checkInt(got, 2)
	})
}
