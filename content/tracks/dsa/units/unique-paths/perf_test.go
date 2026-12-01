//go:build !race

package uniquepaths

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const m = 18
	const n = 18
	const want = 2333606220

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-18x18",
		Name:            "Hiệu năng: lưới 18 x 18 (chặn đệ quy mũ O(2^(m+n)))",
		Kind:            "perf",
		InputDisplay:    "m = 18, n = 18",
		ExpectedDisplay: "2333606220 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := uniquePaths(m, n)
		return checkUniquePaths(got, want)
	})
}
