//go:build !race

package longestincreasingsubsequence

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 50000
	nums := make([]int, n)
	x := 123456789
	for i := 0; i < n; i++ {
		x = (x*1103515245 + 12345) & 0x7fffffff
		nums[i] = x % 100000
	}
	const want = 440

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-50k",
		Name:            "Hiệu năng: n = 50,000 (chặn DP O(n^2))",
		Kind:            "perf",
		InputDisplay:    "n = 50,000 phần tử pha trộn tất định",
		ExpectedDisplay: "440 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := lengthOfLIS(nums)
		return checkLIS(got, want)
	})
}
