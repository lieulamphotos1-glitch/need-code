//go:build !race

package maxsumsubarrayk

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n = 100000
		k = 50000
	)
	nums := make([]int, n)
	for i := 0; i < n-k; i++ {
		nums[i] = (i % 11) - 5
	}
	for i := n - k; i < n; i++ {
		nums[i] = 100
	}
	want := 100 * k

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000, k = 50,000",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, k = 50,000 (khối cực đại nằm ở nửa cuối)",
		ExpectedDisplay: "5000000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := maxSumSubarrayK(nums, k)
		return checkMaxSum(got, want)
	})
}
