//go:build !race

package topkfrequentelements

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		k    = 8000
		lowU = 12000
	)
	// n = 8,000 * 8 + 12,000 * 3 = 100,000 phần tử, 20,000 giá trị phân biệt.
	// Đúng k = 8,000 giá trị đầu (0..7999) có tần suất 8 > 3, nên tập kết quả là duy nhất.
	nums := make([]int, 0, k*8+lowU*3)
	want := make([]int, k)
	for i := 0; i < k; i++ {
		for rep := 0; rep < 8; rep++ {
			nums = append(nums, i)
		}
		want[i] = i
	}
	for i := 0; i < lowU; i++ {
		v := k + i
		nums = append(nums, v, v, v)
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000, k = 8,000 (20,000 giá trị phân biệt)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, k = 8,000, u = 20,000",
		ExpectedDisplay: "đúng tập 8,000 phần tử tần suất cao nhất trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := topKFrequent(nums, k)
		if len(got) != k {
			return fmt.Errorf("cần trả về đúng %d phần tử, nhận %d", k, len(got))
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			return fmt.Errorf("tập top-k không khớp kỳ vọng")
		}
		return nil
	})
}
