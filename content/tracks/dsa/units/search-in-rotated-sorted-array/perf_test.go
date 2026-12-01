//go:build !race

package searchinrotatedsortedarray

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n       = 100000
		pivot   = 63000
		queries = 50000
	)
	nums := make([]int, n)
	rightLen := n - pivot
	for i := 0; i < pivot; i++ {
		nums[i] = (rightLen + i) * 2
	}
	for i := pivot; i < n; i++ {
		nums[i] = (i - pivot) * 2
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k-50kq",
		Name:            "Hiệu năng: n = 100,000 mảng xoay với 50,000 truy vấn",
		Kind:            "perf",
		InputDisplay:    "n = 100,000 phần tử xoay tại 63,000, 50,000 truy vấn vùng cuối và không tồn tại",
		ExpectedDisplay: "50,000 truy vấn đúng trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		for q := 0; q < queries; q++ {
			idx := n - 1 - (q & 1023)
			if q&1 == 0 {
				target := nums[idx]
				if got := searchRotated(nums, target); got != idx {
					return fmt.Errorf("truy vấn %d (target=%d): nhận %d, kỳ vọng %d", q, target, got, idx)
				}
			} else {
				target := nums[idx] + 1
				if got := searchRotated(nums, target); got != -1 {
					return fmt.Errorf("truy vấn %d (target=%d): nhận %d, kỳ vọng -1", q, target, got)
				}
			}
		}
		return nil
	})
}
