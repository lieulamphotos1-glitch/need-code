//go:build !race

package rottingoranges

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const rows, cols = 300, 300
	grid := make([][]int, rows)
	for r := 0; r < rows; r++ {
		grid[r] = make([]int, cols)
	}
	// Dựng hành lang ngoằn ngoèo trên lưới 300x300: 150 hàng chẵn (45,000 ô) + 149 ô nối ở hàng lẻ = 45,149 ô.
	// Ô (0,0) hỏng ban đầu nên cần đúng 45,148 phút để lây tới cuối hành lang.
	for r := 0; r < rows; r += 2 {
		for c := 0; c < cols; c++ {
			grid[r][c] = 1
		}
		if r+1 < rows-1 {
			if (r/2)%2 == 0 {
				grid[r+1][cols-1] = 1
			} else {
				grid[r+1][0] = 1
			}
		}
	}
	grid[0][0] = 2
	const want = 45148

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-300x300-serpentine",
		Name:            "Hiệu năng: lưới 300x300 hành lang ngoằn ngoèo (45,148 phút)",
		Kind:            "perf",
		InputDisplay:    "grid 300x300 dạng hành lang nối dài (1 nguồn tại (0,0), 45,148 cam tươi)",
		ExpectedDisplay: "45148 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := orangesRotting(grid)
		return checkMinutes(got, want)
	})
}
