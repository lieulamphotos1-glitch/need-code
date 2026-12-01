//go:build !race

package meetingroomsii

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const windows = 800
	const perWindow = 100
	const n = windows * perWindow
	backing := make([]int, n*2)
	intervals := make([][]int, n)

	// Xây 800 khung giờ bố trí xoay ngược chưa sắp xếp; khung w = 500 đạt đỉnh 50 cuộc họp đồng thời,
	// các khung còn lại đạt đỉnh 20.
	idx := 0
	emitWindow := func(w int) {
		base := w * 1000
		if w == 500 {
			for j := 49; j >= 0; j-- {
				backing[2*idx] = base + 600 + 2*j
				backing[2*idx+1] = base + 600 + 2*j + 1
				intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
				idx++
			}
			for i := 49; i >= 0; i-- {
				backing[2*idx] = base + i
				backing[2*idx+1] = base + 500 + i
				intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
				idx++
			}
		} else {
			for j := 79; j >= 0; j-- {
				backing[2*idx] = base + 300 + 2*j
				backing[2*idx+1] = base + 300 + 2*j + 1
				intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
				idx++
			}
			for i := 19; i >= 0; i-- {
				backing[2*idx] = base + i
				backing[2*idx+1] = base + 200 + i
				intervals[idx] = backing[2*idx : 2*idx+2 : 2*idx+2]
				idx++
			}
		}
	}
	for w := windows/2 - 1; w >= 0; w-- {
		emitWindow(w)
	}
	for w := windows - 1; w >= windows/2; w-- {
		emitWindow(w)
	}

	const want = 50
	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 cuộc họp (đỉnh đồng thời 50 phòng)",
		Kind:            "perf",
		InputDisplay:    "n = 80,000 cuộc họp phân bố trên 800 khung giờ chưa sắp xếp",
		ExpectedDisplay: "50 phòng trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := minMeetingRooms(intervals)
		return checkInt(got, want)
	})
}
