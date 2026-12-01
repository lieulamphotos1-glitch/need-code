//go:build !race

package twosumiisorted

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	mid := n / 2
	numbers := make([]int, n)
	for i := 0; i < mid-1; i++ {
		numbers[i] = 2 * i
	}
	numbers[mid-1] = 500001
	numbers[mid] = 500003
	for i := mid + 1; i < n; i++ {
		numbers[i] = 1000000 + 2*i
	}
	target := numbers[mid-1] + numbers[mid]
	want := []int{mid, mid + 1}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (cặp nghiệm ở giữa mảng)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, cặp nghiệm 0-indexed tại [49999, 50000]",
		ExpectedDisplay: "[50000, 50001] trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := twoSumII(numbers, target)
		return checkTwoSumII(numbers, target, got, want)
	})
}
