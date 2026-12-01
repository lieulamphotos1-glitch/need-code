//go:build !race

package binarysearchclassic

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n       = 100000
		queries = 50000
	)
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		nums[i] = i * 2
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k-50kq",
		Name:            "Hiệu năng: n = 100,000 với 50,000 truy vấn lặp lại",
		Kind:            "perf",
		InputDisplay:    "n = 100,000 phần tử đã sắp xếp, 50,000 truy vấn vùng cuối và không tồn tại",
		ExpectedDisplay: "50,000 truy vấn đúng trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		for q := 0; q < queries; q++ {
			if q&1 == 0 {
				idx := n - 1 - (q & 1023)
				target := idx * 2
				if got := search(nums, target); got != idx {
					return fmt.Errorf("truy vấn %d (target=%d): nhận %d, kỳ vọng %d", q, target, got, idx)
				}
			} else {
				target := (n-1-(q&1023))*2 + 1
				if got := search(nums, target); got != -1 {
					return fmt.Errorf("truy vấn %d (target=%d): nhận %d, kỳ vọng -1", q, target, got)
				}
			}
		}
		return nil
	})
}
