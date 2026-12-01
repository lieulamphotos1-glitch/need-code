//go:build ignore

package indexlab

import (
	"fmt"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-sorted-array-basic",
		Name:            "Build sắp xếp khóa, giữ bản ghi sau cùng và tìm kiếm điểm O(log N)",
		Kind:            "sample",
		InputDisplay:    "[c:3, a:1, b:2, a:9]",
		ExpectedDisplay: "Get(a)=9, Get(b)=2, Get(z)=false",
	}, func() (string, error) {
		raw := []KVEntry{
			{Key: "c", Val: "3"},
			{Key: "a", Val: "1"},
			{Key: "b", Val: "2"},
			{Key: "a", Val: "9"},
		}
		orig := slices.Clone(raw)
		idx := NewSortedArrayIndex()
		idx.Build(raw)

		if !slices.Equal(raw, orig) {
			return "", fmt.Errorf("Build đã làm thay đổi slice đầu vào của người gọi")
		}
		vA, okA := idx.Get("a")
		vB, okB := idx.Get("b")
		_, okZ := idx.Get("z")
		if !okA || vA != "9" || !okB || vB != "2" || okZ {
			return fmt.Sprintf("a=(%q,%v), b=(%q,%v), z=%v", vA, okA, vB, okB, okZ),
				fmt.Errorf("kết quả Get sai")
		}
		return fmt.Sprintf("a=%s, b=%s, z=miss", vA, vB), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-range-scan",
		Name:            "RangeScan thực hiện Seek + Iterate đúng đoạn đóng [low, high]",
		Kind:            "sample",
		InputDisplay:    "keys=[a,c,e,g,i], RangeScan(b, g)",
		ExpectedDisplay: "[c, e, g]",
	}, func() (string, error) {
		idx := NewSortedArrayIndex()
		idx.Build([]KVEntry{
			{Key: "g", Val: "7"},
			{Key: "a", Val: "1"},
			{Key: "i", Val: "9"},
			{Key: "c", Val: "3"},
			{Key: "e", Val: "5"},
		})
		got := idx.RangeScan("b", "g")
		want := []KVEntry{{Key: "c", Val: "3"}, {Key: "e", Val: "5"}, {Key: "g", Val: "7"}}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("RangeScan sai: nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-empty-and-inverted-range",
		Name:            "Chỉ mục rỗng và khoảng rỗng low > high",
		Kind:            "edge",
		InputDisplay:    "empty Build + RangeScan(z, a)",
		ExpectedDisplay: "Get=false, RangeScan=[]",
	}, func() (string, error) {
		idx := NewSortedArrayIndex()
		idx.Build(nil)
		if _, ok := idx.Get("a"); ok {
			return "", fmt.Errorf("chỉ mục rỗng phải trả false")
		}
		if res := idx.RangeScan("a", "z"); len(res) != 0 {
			return testkit.MustJSON(res), fmt.Errorf("chỉ mục rỗng phải trả RangeScan rỗng")
		}
		idx.Build([]KVEntry{{Key: "k1", Val: "v1"}, {Key: "k2", Val: "v2"}})
		if res := idx.RangeScan("k9", "k0"); len(res) != 0 {
			return testkit.MustJSON(res), fmt.Errorf("low > high phải trả slice rỗng")
		}
		return "empty_ok=true", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-scale-5000",
		Name:            "Kiểm chứng Build, Get và RangeScan trên 5,000 khóa kèm ghi đè trùng khóa",
		Kind:            "hidden",
		InputDisplay:    "5,000 khóa xáo trộn + 500 bản ghi ghi đè",
		ExpectedDisplay: "tất cả Get và RangeScan chính xác theo thứ tự từ điển",
	}, func() (string, error) {
		entries := make([]KVEntry, 0, 5500)
		for i := 4999; i >= 0; i-- {
			entries = append(entries, KVEntry{
				Key: fmt.Sprintf("key-%05d", i),
				Val: fmt.Sprintf("v1-%d", i),
			})
		}
		for i := 0; i < 500; i++ {
			entries = append(entries, KVEntry{
				Key: fmt.Sprintf("key-%05d", i*10),
				Val: fmt.Sprintf("v2-%d", i*10),
			})
		}

		idx := NewSortedArrayIndex()
		idx.Build(entries)

		for i := 0; i < 5000; i += 100 {
			k := fmt.Sprintf("key-%05d", i)
			got, ok := idx.Get(k)
			want := fmt.Sprintf("v2-%d", i)
			if !ok || got != want {
				return got, fmt.Errorf("Get(%s) = (%q,%v), kỳ vọng %q", k, got, ok, want)
			}
		}

		gotRange := idx.RangeScan("key-01000", "key-01099")
		if len(gotRange) != 100 {
			return fmt.Sprintf("len=%d", len(gotRange)), fmt.Errorf("RangeScan kỳ vọng 100 phần tử, nhận %d", len(gotRange))
		}
		if gotRange[0].Key != "key-01000" || gotRange[0].Val != "v2-1000" || gotRange[99].Key != "key-01099" {
			return testkit.MustJSON(gotRange[0]), fmt.Errorf("biên RangeScan không khớp")
		}
		return fmt.Sprintf("range_len=%d", len(gotRange)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "tradeoff-recommendations",
		Name:            "Đánh đổi chọn cấu trúc chỉ mục theo đặc trưng khối lượng công việc (Ch 02)",
		Kind:            "hidden",
		InputDisplay:    "point_only_in_memory | write_heavy_append | oltp_mixed_range | unknown",
		ExpectedDisplay: "hashtable | lsm | bptree | empty",
	}, func() (string, error) {
		checks := []struct {
			in   string
			want string
		}{
			{"point_only_in_memory", "hashtable"},
			{"write_heavy_append", "lsm"},
			{"oltp_mixed_range", "bptree"},
			{"unknown_workload", ""},
		}
		for _, c := range checks {
			if got := RecommendIndex(c.in); got != c.want {
				return got, fmt.Errorf("RecommendIndex(%q) = %q, kỳ vọng %q", c.in, got, c.want)
			}
		}
		return "hashtable,lsm,bptree", nil
	})
}
