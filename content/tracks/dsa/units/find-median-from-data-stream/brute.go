//go:build ignore

package findmedianfromdatastream

import "slices"

// Cách thô: lưu slice gốc và sao chép rồi sắp xếp lại O(n log n) ở mỗi lần gọi FindMedian.
type MedianFinder struct {
	nums []int
}

func Constructor() MedianFinder {
	return MedianFinder{}
}

func (m *MedianFinder) AddNum(num int) {
	m.nums = append(m.nums, num)
}

func (m *MedianFinder) FindMedian() float64 {
	cp := slices.Clone(m.nums)
	slices.Sort(cp)
	n := len(cp)
	if n%2 == 1 {
		return float64(cp[n/2])
	}
	return (float64(cp[n/2-1]) + float64(cp[n/2])) / 2.0
}
