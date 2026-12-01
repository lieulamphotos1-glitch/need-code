//go:build !race

package findminimuminrotatedsortedarray

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n        = 100000
		variants = 8
		queries  = 40000
	)
	arrays := make([][]int, variants)
	wants := make([]int, variants)
	for k := 0; k < variants; k++ {
		arr := make([]int, n)
		pos := n - 1 - k
		for i := 0; i < pos; i++ {
			arr[i] = 100 + i
		}
		for i := pos; i < n; i++ {
			arr[i] = -(k + 1) + (i - pos)
		}
		arrays[k] = arr
		wants[k] = -(k + 1)
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k-40kq",
		Name:            "Hiệu năng: n = 100,000 với 40,000 truy vấn mảng xoay",
		Kind:            "perf",
		InputDisplay:    "8 mảng xoay cỡ n = 100,000 (điểm gãy gần cuối), 40,000 lượt gọi findMin",
		ExpectedDisplay: "40,000 truy vấn đúng trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		for q := 0; q < queries; q++ {
			k := q & (variants - 1)
			if got := findMin(arrays[k]); got != wants[k] {
				return fmt.Errorf("lượt %d (biến thể %d): nhận %d, kỳ vọng %d", q, k, got, wants[k])
			}
		}
		return nil
	})
}
