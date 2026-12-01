//go:build ignore

package kclosestpointstoorigin

func bruteDistSq(p []int) int64 {
	x := int64(p[0])
	y := int64(p[1])
	return x*x + y*y
}

// Cách thô O(n^2): sắp xếp chọn toàn bộ n điểm theo bình phương khoảng cách rồi lấy k điểm đầu.
func kClosest(points [][]int, k int) [][]int {
	if k <= 0 || len(points) == 0 {
		return [][]int{}
	}
	n := len(points)
	work := make([][]int, n)
	dists := make([]int64, n)
	for i, p := range points {
		work[i] = []int{p[0], p[1]}
		dists[i] = bruteDistSq(p)
	}
	for i := 0; i < n; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if dists[j] < dists[minIdx] {
				minIdx = j
			}
		}
		if minIdx != i {
			work[i], work[minIdx] = work[minIdx], work[i]
			dists[i], dists[minIdx] = dists[minIdx], dists[i]
		}
	}
	if k > n {
		k = n
	}
	return work[:k]
}
