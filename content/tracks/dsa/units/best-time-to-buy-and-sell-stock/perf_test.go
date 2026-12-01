//go:build !race

package besttimetobuyandsellstock

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	prices := make([]int, n)
	for i := 0; i < n-2; i++ {
		prices[i] = n - i + 10
	}
	prices[n-2] = 1
	prices[n-1] = 1000000
	want := 999999

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (cặp mua bán tối ưu ở cuối mảng)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, giảm dần rồi tăng vọt tại hai ngày cuối",
		ExpectedDisplay: "999999 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := maxProfit(prices)
		return checkMaxProfit(got, want)
	})
}
