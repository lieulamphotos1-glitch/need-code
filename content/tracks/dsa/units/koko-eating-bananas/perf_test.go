//go:build !race

package kokoeatingbananas

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n    = 50000
		h    = 55000
		want = 500000000
	)
	piles := make([]int, n)
	for i := 0; i < n; i++ {
		if i%10 == 0 {
			piles[i] = 1000000000
		} else {
			piles[i] = 499999000 + (i % 1001)
		}
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-50k-1e9",
		Name:            "Hiệu năng: n = 50,000 nải lớn đến 10^9 (đáp án k = 500,000,000)",
		Kind:            "perf",
		InputDisplay:    "n = 50,000, piles lên đến 10^9, h = 55,000",
		ExpectedDisplay: "500000000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := minEatingSpeed(piles, h)
		if got != want {
			return fmt.Errorf("tốc độ ăn không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return nil
	})
}
