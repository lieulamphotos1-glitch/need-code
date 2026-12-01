//go:build ignore

package indexlab

import (
	"cmp"
	"slices"
)

// KVEntry là một cặp khóa-giá trị đầu vào cho chỉ mục mảng sắp xếp.
type KVEntry struct {
	Key string
	Val string
}

// SortedArrayIndex minh họa chỉ mục dựa trên mảng đã sắp xếp (Chương 02).
type SortedArrayIndex struct {
	items []KVEntry
}

// NewSortedArrayIndex khởi tạo chỉ mục mảng sắp xếp rỗng.
func NewSortedArrayIndex() *SortedArrayIndex {
	return &SortedArrayIndex{}
}

// Build xây dựng mảng sắp xếp tăng dần theo Key, giữ giá trị sau cùng nếu trùng khóa.
func (idx *SortedArrayIndex) Build(entries []KVEntry) {
	if len(entries) == 0 {
		idx.items = nil
		return
	}
	cp := slices.Clone(entries)
	slices.SortStableFunc(cp, func(a, b KVEntry) int {
		return cmp.Compare(a.Key, b.Key)
	})
	dedup := make([]KVEntry, 0, len(cp))
	for _, e := range cp {
		if len(dedup) > 0 && dedup[len(dedup)-1].Key == e.Key {
			dedup[len(dedup)-1].Val = e.Val
			continue
		}
		dedup = append(dedup, e)
	}
	idx.items = dedup
}

// Get thực hiện point query bằng tìm kiếm nhị phân O(log N).
func (idx *SortedArrayIndex) Get(key string) (string, bool) {
	pos, ok := slices.BinarySearchFunc(idx.items, key, func(e KVEntry, target string) int {
		return cmp.Compare(e.Key, target)
	})
	if !ok {
		return "", false
	}
	return idx.items[pos].Val, true
}

// RangeScan thực hiện Seek(low) + Iterate trả về mọi phần tử có low <= Key <= high.
func (idx *SortedArrayIndex) RangeScan(low, high string) []KVEntry {
	if low > high || len(idx.items) == 0 {
		return []KVEntry{}
	}
	start, _ := slices.BinarySearchFunc(idx.items, low, func(e KVEntry, target string) int {
		return cmp.Compare(e.Key, target)
	})
	out := make([]KVEntry, 0)
	for i := start; i < len(idx.items) && idx.items[i].Key <= high; i++ {
		out = append(out, idx.items[i])
	}
	return out
}

// RecommendIndex chọn cấu trúc chỉ mục phù hợp nhất với từng đặc thù khối lượng công việc.
func RecommendIndex(workload string) string {
	switch workload {
	case "point_only_in_memory":
		return "hashtable"
	case "write_heavy_append":
		return "lsm"
	case "oltp_mixed_range":
		return "bptree"
	default:
		return ""
	}
}
