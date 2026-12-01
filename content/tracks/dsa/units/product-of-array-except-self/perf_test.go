//go:build !race

package productofarrayexceptself

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			nums[i] = 1
		} else {
			nums[i] = -1
		}
	}
	nums[0] = 2
	nums[n/2] = 3
	nums[n-1] = -2
	// Có đúng 50,000 số âm (-1 và -2) nên tích toàn mảng = 2 * 3 * 2 * (+1) = 12, không bao giờ tràn số.
	const total = 12
	want := make([]int, n)
	for i := 0; i < n; i++ {
		want[i] = total / nums[i]
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (tích tiền tố và hậu tố O(n))",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, phần tử xen kẽ 1/-1 cùng hệ số 2, 3, -2",
		ExpectedDisplay: "mảng tích 100,000 phần tử trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := productExceptSelf(nums)
		if !slices.Equal(got, want) {
			return fmt.Errorf("mảng tích kích thước 100,000 không khớp kỳ vọng")
		}
		return nil
	})
}
