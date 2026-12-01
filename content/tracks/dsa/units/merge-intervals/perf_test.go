//go:build !race

package mergeintervals

import (
	"fmt"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const clusters = 40000
	const n = clusters * 2
	backing := make([]int, n*2)
	intervals := make([][]int, n)

	// Xây 40,000 cụm chồng lấn theo hai đoạn xoay ngược (không tăng dần, không giảm đơn điệu)
	// để buộc giải thuật phải sắp xếp O(n log n) còn brute O(n^2) chắc chắn bị TLE.
	idx := 0
	emitCluster := func(k int) {
		backing[2*idx] = 10 * k
		backing[2*idx+1] = 10*k + 4
		intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
		idx++

		backing[2*idx] = 10*k + 2
		backing[2*idx+1] = 10*k + 6
		intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
		idx++
	}
	for k := clusters/2 - 1; k >= 0; k-- {
		emitCluster(k)
	}
	for k := clusters - 1; k >= clusters/2; k-- {
		emitCluster(k)
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 khoảng chưa sắp xếp (40,000 cụm gộp)",
		Kind:            "perf",
		InputDisplay:    "n = 80,000 khoảng chưa sắp xếp gồm 40,000 cặp chồng lấn rời nhau",
		ExpectedDisplay: "40,000 khoảng đã gộp đúng thứ tự trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := merge(intervals)
		if len(got) != clusters {
			return fmt.Errorf("số khoảng sau khi gộp không khớp: nhận %d, kỳ vọng %d", len(got), clusters)
		}
		for k := 0; k < clusters; k++ {
			if len(got[k]) != 2 || got[k][0] != 10*k || got[k][1] != 10*k+6 {
				return fmt.Errorf("sai tại cụm %d: nhận %v, kỳ vọng [%d %d]", k, got[k], 10*k, 10*k+6)
			}
		}
		return nil
	})
}
