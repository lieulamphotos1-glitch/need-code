//go:build !race

package trappingrainwater

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 100000
	mid := n / 2
	height := make([]int, n)
	height[0] = 10000
	height[mid] = 20000
	height[n-1] = 10000
	want := 0
	for i := 1; i < n-1; i++ {
		if i == mid {
			continue
		}
		h := (i * 37) % 1000
		height[i] = h
		want += 10000 - h
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 cột (hai lòng chảo lớn)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, biên cao 10,000 và đỉnh giữa 20,000",
		ExpectedDisplay: fmt.Sprintf("%d trong <= 200ms", want),
	}, 200*time.Millisecond, func() error {
		got := trap(height)
		if got != want {
			return fmt.Errorf("lượng nước sai: nhận %d, kỳ vọng %d", got, want)
		}
		return nil
	})
}
