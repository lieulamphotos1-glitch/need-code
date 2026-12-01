//go:build !race

package largestrectangle

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	heights := make([]int, n)
	for i := 0; i < n; i++ {
		heights[i] = i + 1
	}
	const want = (n / 2) * (n/2 + 1)

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (dốc tăng dần nghiêm ngặt)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, heights tăng dần đều từ 1 đến 100000",
		ExpectedDisplay: "2500050000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := largestRectangleArea(heights)
		return checkArea(got, want)
	})
}
