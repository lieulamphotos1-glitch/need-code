//go:build !race

package kclosestpointstoorigin

import (
	"math/rand/v2"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	const (
		n = 100000
		k = 100
	)
	points := make([][]int, n)
	want := make([][]int, k)
	// 100 điểm gần nhất bất đối xứng (2, 1)..(101, 1) có d^2 trong [5, 10202].
	for i := 0; i < k; i++ {
		pt := []int{i + 2, 1}
		points[i] = pt
		want[i] = []int{pt[0], pt[1]}
	}
	// 99,900 điểm còn lại nằm ở góc phần tư xa với d^2 >= 80,000, tách biệt hoàn toàn với top 100.
	for j := 0; j < n-k; j++ {
		x := 200 + (j % 9800)
		y := 200 + (j/9800)*10
		points[k+j] = []int{x, y}
	}
	rng := rand.New(rand.NewPCG(127, 2026))
	rng.Shuffle(n, func(i, j int) {
		points[i], points[j] = points[j], points[i]
	})

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-100k-k100",
		Name:            "Hiệu năng: n = 100,000, k = 100 (khoảng cách tách biệt xác định)",
		Kind:            "perf",
		InputDisplay:    "n = 100,000 điểm xáo trộn xác định; k = 100",
		ExpectedDisplay: "Đúng 100 điểm gần nhất trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := kClosest(points, k)
		return checkKClosest(got, want)
	})
}
