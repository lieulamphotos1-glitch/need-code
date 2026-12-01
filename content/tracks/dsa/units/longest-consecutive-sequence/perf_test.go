//go:build !race

package longestconsecutivesequence

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		streakLen = 15000
		isolated  = 5000
	)
	// n = 100,000: dãy liên tiếp 15,000 phần tử ngược thứ tự (lặp 6 lần = 90,000) + 5,000 giá trị rời rạc (lặp 2 lần = 10,000).
	// Brute force thiếu kiểm tra !set[x-1] phải thực hiện hơn 112 triệu phép tra cứu map (>= 1000ms TLE),
	// trong khi lời giải O(n) duyệt trên set chỉ tốn vài mili-giây.
	nums := make([]int, 0, streakLen*6+isolated*2)
	for rep := 0; rep < 6; rep++ {
		for i := streakLen - 1; i >= 0; i-- {
			nums = append(nums, 100000+i)
		}
	}
	for rep := 0; rep < 2; rep++ {
		for i := 0; i < isolated; i++ {
			nums = append(nums, i*2)
		}
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (dãy liên tiếp 15,000 phần tử có trùng lặp)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000, dãy liên tiếp dài 15,000 ngược thứ tự + giá trị rời rạc",
		ExpectedDisplay: "15000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := longestConsecutive(nums)
		return checkInt(got, streakLen)
	})
}
