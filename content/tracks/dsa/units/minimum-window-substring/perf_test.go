//go:build !race

package minimumwindowsubstring

import (
	"strings"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const tail = "XbXYcZ"
	s := strings.Repeat("a", 80000-len(tail)) + tail
	target := "XXYZ"
	want := tail

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-80k",
		Name:            "Hiệu năng: n = 80,000 (ký tự đích nằm ở cuối chuỗi)",
		Kind:            "perf",
		InputDisplay:    "len(s) = 80,000, t = \"XXYZ\" (cửa sổ khớp nằm ở 6 ký tự cuối)",
		ExpectedDisplay: "\"XbXYcZ\" trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := minWindow(s, target)
		return checkMinWindow(got, want)
	})
}
