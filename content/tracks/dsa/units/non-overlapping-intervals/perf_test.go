//go:build !race

package nonoverlappingintervals

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const blocks = 20000
	const n = blocks * 4
	backing := make([]int, n*2)
	intervals := make([][]int, n)

	// 20,000 khối tham lam bố trí xoay ngược và đảo trật tự bên trong từng khối
	// (mỗi khối có khoảng dài [base, base+9] làm bẫy tham lam theo start).
	idx := 0
	offsets := [4][2]int{
		{0, 9},
		{5, 9},
		{2, 6},
		{0, 3},
	}
	emitBlock := func(k int) {
		base := 10 * k
		for _, off := range offsets {
			backing[2*idx] = base + off[0]
			backing[2*idx+1] = base + off[1]
			intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
			idx++
		}
	}
	for k := blocks/2 - 1; k >= 0; k-- {
		emitBlock(k)
	}
	for k := blocks - 1; k >= blocks/2; k-- {
		emitBlock(k)
	}

	const want = blocks * 2
	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 khoảng (20,000 khối tham lam)",
		Kind:            "perf",
		InputDisplay:    "n = 80,000 khoảng chưa sắp xếp gồm 20,000 khối có khoảng dài bẫy tham lam",
		ExpectedDisplay: "40000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := eraseOverlapIntervals(intervals)
		return checkInt(got, want)
	})
}
