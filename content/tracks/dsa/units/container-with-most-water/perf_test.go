//go:build !race

package containerwithmostwater

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	height := make([]int, n)
	for i := 0; i < n; i++ {
		height[i] = (i % 1000) + 1
	}
	height[10000] = 10000
	height[90000] = 10000
	const want = 10000 * (90000 - 10000)

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 cột",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, hai cột cực đại cao 10,000 tại chỉ số 10,000 và 90,000",
		ExpectedDisplay: "800000000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := maxArea(height)
		if got != want {
			return fmt.Errorf("diện tích sai: nhận %d, kỳ vọng %d", got, want)
		}
		return nil
	})
}
