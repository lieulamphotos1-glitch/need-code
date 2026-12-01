//go:build !race

package kthlargestelementinarray

import (
	"math/rand/v2"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n = 100000
		k = 50000
	)
	nums := make([]int, n)
	for i := 0; i < n; i++ {
		nums[i] = i + 1
	}
	rng := rand.New(rand.NewPCG(42, 127))
	rng.Shuffle(n, func(i, j int) {
		nums[i], nums[j] = nums[j], nums[i]
	})
	want := n - k + 1

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k-k50k",
		Name:            "Hiệu năng: n = 100,000, k = 50,000 (hoán vị ngẫu nhiên xác định)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000 phần tử hoán vị từ 1 đến 100,000; k = 50,000",
		ExpectedDisplay: "50001 trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := findKthLargest(nums, k)
		return checkKthLargest(got, want)
	})
}
