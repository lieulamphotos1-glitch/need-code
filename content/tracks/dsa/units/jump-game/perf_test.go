//go:build !race

package jumpgame

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 80000
	nums := make([]int, n)
	for i := 0; i < n-1; i++ {
		nums[i] = n - 2 - i
	}
	nums[n-1] = 0

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 (giảm dần dừng ngay trước đích, bẫy DP O(n^2))",
		Kind:            "perf",
		InputDisplay:    "n = 80,000, nums[i] = n - 2 - i (kẹt ngay tại chỉ số n - 2)",
		ExpectedDisplay: "false trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := canJump(nums)
		return checkBool(got, false)
	})
}
