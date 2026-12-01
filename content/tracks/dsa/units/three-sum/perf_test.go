//go:build !race

package threesum

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	// Xây dựng mảng đối kháng n = 2,500:
	// - 2,497 phần tử phân biệt đều đồng dư 3 (mod 4), nửa âm nửa dương.
	// - 3 phần tử {-100000000, 0, 100000000} đồng dư 0 (mod 4).
	// Theo đồng dư mod 4, chỉ duy nhất bộ ba [-100000000, 0, 100000000] có tổng bằng 0.
	const n = 2500
	nums := make([]int, 0, n)
	const negCount = 1249
	const posCount = 1248
	for k := 1; k <= posCount; k++ {
		nums = append(nums, 4*k+3)
		nums = append(nums, -(4*k + 1))
	}
	nums = append(nums, -(4*negCount + 1))
	nums = append(nums, 100000000, -100000000, 0)
	want := [][]int{{-100000000, 0, 100000000}}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-2500",
		Name:            "Hiệu năng: n = 2,500 (mảng đối kháng âm-dương xen kẽ)",
		Kind:            "perf",
		InputDisplay:    "n = 2,500 phần tử phân biệt (đúng 1 bộ ba hợp lệ)",
		ExpectedDisplay: "[[-100000000,0,100000000]] trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := threeSum(nums)
		return checkThreeSum(got, want)
	})
}
