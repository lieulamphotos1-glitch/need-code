//go:build !race

package dailytemperatures

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	temps := make([]int, n)
	want := make([]int, n)
	for i := 0; i < n-1; i++ {
		temps[i] = 99 - (i*69)/(n-1)
		want[i] = (n - 1) - i
	}
	temps[n-1] = 100
	want[n-1] = 0

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (giảm dần kèm đỉnh nóng ở cuối mảng)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, nhiệt độ giảm dần 99 -> 30 và tăng vọt lên 100 ở vị trí cuối",
		ExpectedDisplay: "mảng kết quả chính xác trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := dailyTemperatures(temps)
		return checkTemps(got, want)
	})
}
