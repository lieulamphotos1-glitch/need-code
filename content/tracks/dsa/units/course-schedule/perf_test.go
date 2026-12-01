//go:build !race

package courseschedule

import (
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const numCourses = 50000
	backing := make([]int, 2*(numCourses-1))
	prereqs := make([][]int, numCourses-1)
	for i := 1; i < numCourses; i++ {
		idx := (i - 1) * 2
		backing[idx] = i
		backing[idx+1] = i - 1
		prereqs[i-1] = backing[idx : idx+2]
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-50k-dag-chain",
		Name:            "Hiệu năng: numCourses = 50,000 chuỗi DAG không chu trình",
		Kind:            "perf",
		InputDisplay:    "numCourses = 50,000, chuỗi phụ thuộc 0 -> 1 -> 2 -> 49999",
		ExpectedDisplay: "true trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := canFinish(numCourses, prereqs)
		return checkBool(got, true)
	})
}
