//go:build !race

package longestrepeatingcharacterreplacement

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n    = 80000
		k    = 50
		step = 1000
	)
	buf := make([]byte, n)
	for i := 0; i < n; i++ {
		if i > 0 && i%step == 0 {
			buf[i] = 'B'
		} else {
			buf[i] = 'A'
		}
	}
	s := string(buf)
	want := (k + 1) * step

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000, k = 50",
		Kind:            "perf",
		InputDisplay:    "len(s) = 80,000, k = 50 (chủ đạo 'A' xen kẽ 'B' mỗi 1,000 vị trí)",
		ExpectedDisplay: "51000 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := characterReplacement(s, k)
		return checkCharReplacement(got, want)
	})
}
