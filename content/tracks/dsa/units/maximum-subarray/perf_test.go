//go:build !race

package maximumsubarray

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			nums[i] = -5
		} else {
			nums[i] = 3
		}
	}
	for i := 50001; i <= 51000; i++ {
		nums[i] = 10
	}
	nums[51001] = -5
	const want = 10000

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (mảng xen kẽ âm dương có đỉnh ở giữa)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, đoạn đỉnh 1,000 phần tử bằng 10 tại [50001..51000]",
		ExpectedDisplay: "10000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := maxSubArray(nums)
		return checkInt(got, want)
	})
}
