//go:build !race

package houserobberii

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const n = 44
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		nums[i] = (i*7+3)%25 + 1
	}
	nums[0] = 50
	nums[n-1] = 50
	const want = 374

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-44",
		Name:            "Hiệu năng: n = 44 vòng tròn (chặn đệ quy mũ O(2^n))",
		Kind:            "perf",
		InputDisplay:    "n = 44 ngôi nhà vòng tròn (hai đầu mút giá trị cao)",
		ExpectedDisplay: "374 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := robCircle(nums)
		return checkRobCircle(got, want)
	})
}
