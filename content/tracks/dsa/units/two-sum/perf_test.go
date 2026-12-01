//go:build !race

package twosum

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	nums := make([]int, n)
	for i := 0; i < n-2; i++ {
		nums[i] = i*2 + 1
	}
	nums[n-2] = 500000000
	nums[n-1] = 500000001
	target := 1000000001
	want := []int{n - 2, n - 1}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (cặp nghiệm ở cuối mảng)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, cặp nghiệm tại [99998, 99999]",
		ExpectedDisplay: "[99998, 99999] trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := twoSum(nums, target)
		return checkTwoSum(nums, target, got, want)
	})
}
