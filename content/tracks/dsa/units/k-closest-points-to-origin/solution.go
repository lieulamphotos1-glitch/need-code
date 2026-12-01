package kclosestpointstoorigin

import "container/heap"

type pointDist struct {
	dist int64
	pt   []int
}

type maxPointHeap []pointDist

func (h maxPointHeap) Len() int           { return len(h) }
func (h maxPointHeap) Less(i, j int) bool { return h[i].dist > h[j].dist }
func (h maxPointHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxPointHeap) Push(x any) {
	*h = append(*h, x.(pointDist))
}

func (h *maxPointHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func distSq(p []int) int64 {
	x := int64(p[0])
	y := int64(p[1])
	return x*x + y*y
}

func kClosest(points [][]int, k int) [][]int {
	if k <= 0 || len(points) == 0 {
		return [][]int{}
	}
	if k >= len(points) {
		res := make([][]int, len(points))
		for i, p := range points {
			res[i] = []int{p[0], p[1]}
		}
		return res
	}

	h := make(maxPointHeap, k)
	for i := 0; i < k; i++ {
		h[i] = pointDist{dist: distSq(points[i]), pt: points[i]}
	}
	heap.Init(&h)

	for _, p := range points[k:] {
		d := distSq(p)
		if d < h[0].dist {
			h[0] = pointDist{dist: d, pt: p}
			heap.Fix(&h, 0)
		}
	}

	res := make([][]int, k)
	for i := 0; i < k; i++ {
		res[i] = []int{h[i].pt[0], h[i].pt[1]}
	}
	return res
}
