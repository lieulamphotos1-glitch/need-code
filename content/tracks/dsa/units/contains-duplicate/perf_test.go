//go:build !race

package containsduplicate

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	nums := make([]int, n)
	for i := 0; i < n-1; i++ {
		nums[i] = i
	}
	nums[n-1] = n - 2

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (cặp trùng ở cuối mảng)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, mọi phần tử phân biệt trừ hai phần tử cuối bằng nhau",
		ExpectedDisplay: "true trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := containsDuplicate(nums)
		return checkBool(got, true)
	})
}
