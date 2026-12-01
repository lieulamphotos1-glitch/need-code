package laststoneweight

import "container/heap"

type maxStoneHeap []int

func (h maxStoneHeap) Len() int           { return len(h) }
func (h maxStoneHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h maxStoneHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxStoneHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *maxStoneHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func lastStoneWeight(stones []int) int {
	h := make(maxStoneHeap, len(stones))
	copy(h, stones)
	heap.Init(&h)

	for len(h) > 1 {
		y := heap.Pop(&h).(int)
		x := heap.Pop(&h).(int)
		if y > x {
			heap.Push(&h, y-x)
		}
	}
	if len(h) == 0 {
		return 0
	}
	return h[0]
}
