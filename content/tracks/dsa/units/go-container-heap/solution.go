package gocontainerheap

import "container/heap"

type maxIntHeap []int

func (h maxIntHeap) Len() int           { return len(h) }
func (h maxIntHeap) Less(i, j int) bool { return h[i] > h[j] }
func (h maxIntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *maxIntHeap) Push(x any) {
	*h = append(*h, x.(int))
}

func (h *maxIntHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func TopKSmallest(nums []int, k int) []int {
	if k <= 0 || len(nums) == 0 {
		return []int{}
	}
	if k > len(nums) {
		k = len(nums)
	}
	h := make(maxIntHeap, 0, k)
	for _, x := range nums {
		if len(h) < k {
			heap.Push(&h, x)
		} else if x < h[0] {
			h[0] = x
			heap.Fix(&h, 0)
		}
	}
	out := make([]int, len(h))
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = heap.Pop(&h).(int)
	}
	return out
}

type mergeNode struct {
	val     int
	listIdx int
	elemIdx int
}

type mergeMinHeap []mergeNode

func (h mergeMinHeap) Len() int           { return len(h) }
func (h mergeMinHeap) Less(i, j int) bool { return h[i].val < h[j].val }
func (h mergeMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *mergeMinHeap) Push(x any) {
	*h = append(*h, x.(mergeNode))
}

func (h *mergeMinHeap) Pop() any {
	old := *h
	n := len(old)
	v := old[n-1]
	*h = old[:n-1]
	return v
}

func MergeKSorted(lists [][]int) []int {
	total := 0
	h := make(mergeMinHeap, 0, len(lists))
	for i, list := range lists {
		total += len(list)
		if len(list) > 0 {
			h = append(h, mergeNode{val: list[0], listIdx: i, elemIdx: 0})
		}
	}
	if total == 0 {
		return []int{}
	}
	heap.Init(&h)
	out := make([]int, 0, total)
	for len(h) > 0 {
		top := heap.Pop(&h).(mergeNode)
		out = append(out, top.val)
		nextIdx := top.elemIdx + 1
		if nextIdx < len(lists[top.listIdx]) {
			heap.Push(&h, mergeNode{
				val:     lists[top.listIdx][nextIdx],
				listIdx: top.listIdx,
				elemIdx: nextIdx,
			})
		}
	}
	return out
}
