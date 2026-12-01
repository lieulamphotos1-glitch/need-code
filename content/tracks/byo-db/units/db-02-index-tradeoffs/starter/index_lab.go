//go:build ignore

package indexlab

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
	// Cài đặt sắp xếp ổn định trên bản sao và khử trùng lặp theo khóa.
}

// Get thực hiện point query bằng tìm kiếm nhị phân O(log N).
func (idx *SortedArrayIndex) Get(key string) (string, bool) {
	return "", false
}

// RangeScan thực hiện Seek(low) + Iterate trả về mọi phần tử có low <= Key <= high.
func (idx *SortedArrayIndex) RangeScan(low, high string) []KVEntry {
	return nil
}

// RecommendIndex chọn cấu trúc chỉ mục phù hợp nhất với từng đặc thù khối lượng công việc.
func RecommendIndex(workload string) string {
	return ""
}
