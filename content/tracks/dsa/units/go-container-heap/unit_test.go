package gocontainerheap

import (
	"fmt"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-top-k-smallest",
		Name:            "TopKSmallest lấy k phần tử nhỏ nhất tăng dần và giữ nguyên đầu vào",
		Kind:            "sample",
		InputDisplay:    "nums=[7, 2, 9, 1, 5, 3], k=3",
		ExpectedDisplay: "[1, 2, 3]",
	}, func() (string, error) {
		orig := []int{7, 2, 9, 1, 5, 3}
		snapshot := slices.Clone(orig)
		got := TopKSmallest(orig, 3)
		want := []int{1, 2, 3}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		if !slices.Equal(orig, snapshot) {
			return testkit.MustJSON(orig), fmt.Errorf("đã làm thay đổi slice đầu vào nums: %v", orig)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-merge-k-sorted",
		Name:            "MergeKSorted gộp 3 mảng đã sắp xếp bằng min-heap",
		Kind:            "sample",
		InputDisplay:    "lists=[[1, 4, 5], [1, 3, 4], [2, 6]]",
		ExpectedDisplay: "[1, 1, 2, 3, 4, 4, 5, 6]",
	}, func() (string, error) {
		lists := [][]int{{1, 4, 5}, {1, 3, 4}, {2, 6}}
		got := MergeKSorted(lists)
		want := []int{1, 1, 2, 3, 4, 4, 5, 6}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-top-k-duplicates-and-negatives",
		Name:            "TopKSmallest xử lý số âm, trùng lặp và k lớn hơn độ dài mảng",
		Kind:            "hidden",
		InputDisplay:    "nums=[5, -2, 1, -2, 1, 0, -5, 3], k=4 và k=20",
		ExpectedDisplay: "[-5, -2, -2, 0] và toàn bộ mảng sắp xếp tăng dần",
	}, func() (string, error) {
		nums := []int{5, -2, 1, -2, 1, 0, -5, 3}
		snapshot := slices.Clone(nums)
		got4 := TopKSmallest(nums, 4)
		want4 := []int{-5, -2, -2, 0}
		if !slices.Equal(got4, want4) {
			return testkit.MustJSON(got4), fmt.Errorf("k=4 sai: nhận %v, kỳ vọng %v", got4, want4)
		}
		gotAll := TopKSmallest(nums, 20)
		wantAll := []int{-5, -2, -2, 0, 1, 1, 3, 5}
		if !slices.Equal(gotAll, wantAll) {
			return testkit.MustJSON(gotAll), fmt.Errorf("k>=len(nums) sai: nhận %v, kỳ vọng %v", gotAll, wantAll)
		}
		if !slices.Equal(nums, snapshot) {
			return testkit.MustJSON(nums), fmt.Errorf("đã làm thay đổi slice nums đầu vào")
		}
		return testkit.MustJSON(got4), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-merge-k-many-lists",
		Name:            "MergeKSorted gộp 50 mảng có độ dài không đều và chứa mảng rỗng",
		Kind:            "hidden",
		InputDisplay:    "50 mảng đã sắp xếp xen kẽ số âm, số trùng và mảng rỗng",
		ExpectedDisplay: "khớp hoàn toàn với kết quả gộp rồi sắp xếp",
	}, func() (string, error) {
		lists := make([][]int, 50)
		var want []int
		for i := 0; i < 50; i++ {
			if i%7 == 0 {
				lists[i] = []int{}
				continue
			}
			if i%11 == 0 {
				lists[i] = nil
				continue
			}
			length := (i % 9) + 1
			sub := make([]int, length)
			cur := -50 + i*2
			for j := 0; j < length; j++ {
				cur += (i + j) % 5
				sub[j] = cur
				want = append(want, cur)
			}
			lists[i] = sub
		}
		slices.Sort(want)
		got := MergeKSorted(lists)
		if !slices.Equal(got, want) {
			return fmt.Sprintf("len=%d", len(got)), fmt.Errorf("gộp 50 mảng sai (nhận len=%d, kỳ vọng len=%d)", len(got), len(want))
		}
		return fmt.Sprintf("len=%d", len(got)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-bounds-and-empty",
		Name:            "Biên k <= 0, mảng rỗng và danh sách toàn slice rỗng",
		Kind:            "edge",
		InputDisplay:    "TopKSmallest([3,1,2], 0/-5), MergeKSorted([[], nil, []]), MergeKSorted([[], [-3,0,4], nil])",
		ExpectedDisplay: "[], [], [-3, 0, 4]",
	}, func() (string, error) {
		if got := TopKSmallest([]int{3, 1, 2}, 0); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("k=0 phải trả về rỗng, nhận %v", got)
		}
		if got := TopKSmallest([]int{3, 1, 2}, -5); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("k âm phải trả về rỗng, nhận %v", got)
		}
		if got := TopKSmallest(nil, 3); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("nums=nil phải trả về rỗng, nhận %v", got)
		}
		if got := MergeKSorted(nil); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("MergeKSorted(nil) phải trả về rỗng, nhận %v", got)
		}
		if got := MergeKSorted([][]int{{}, nil, {}}); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("MergeKSorted toàn mảng rỗng phải trả về rỗng, nhận %v", got)
		}
		if got := MergeKSorted([][]int{{}, {-3, 0, 4}, nil}); !slices.Equal(got, []int{-3, 0, 4}) {
			return testkit.MustJSON(got), fmt.Errorf("MergeKSorted với 1 mảng có dữ liệu sai: nhận %v", got)
		}
		return "ok", nil
	})

	runPerf(t)
}
