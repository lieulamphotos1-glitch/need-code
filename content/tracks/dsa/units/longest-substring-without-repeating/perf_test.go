//go:build !race

package longestsubstringwithoutrepeating

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n      = 100000
		period = 60
		tail   = 65
	)
	buf := make([]byte, n)
	for i := 0; i < n-tail; i++ {
		buf[i] = byte(33 + (i % period))
	}
	for i := 0; i < tail; i++ {
		buf[n-tail+i] = byte(33 + i)
	}
	s := string(buf)
	want := tail

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k",
		Name:            "Hiệu năng: n = 100,000 (khối lặp 60 ký tự ASCII + đuôi 65 ký tự phân biệt)",
		Kind:            "perf",
		InputDisplay:    "len(s) = 100,000 (chu kỳ 60 ký tự ASCII, đoạn tối ưu 65 ở cuối)",
		ExpectedDisplay: "65 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := lengthOfLongestSubstring(s)
		return checkLongestSubstr(got, want)
	})
}
