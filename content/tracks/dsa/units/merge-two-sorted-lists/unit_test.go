package mergetwosortedlists

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runMergeCase(t *testing.T, id, name, kind string, a, b, wantVals []int) {
	t.Helper()
	l1 := ds.BuildList(a)
	l2 := ds.BuildList(b)
	inputDisplay := fmt.Sprintf("list1=%s, list2=%s", ds.FormatList(l1), ds.FormatList(l2))
	expectedDisplay := ds.FormatList(ds.BuildList(wantVals))

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
		RenderHint:      "linked_list",
	}, func() (string, error) {
		got := mergeTwoLists(l1, l2)
		gotVals, hasCycle := ds.ListToSliceBounded(got, len(a)+len(b)+5)
		actual := ds.FormatList(got)
		if hasCycle {
			return actual, fmt.Errorf("danh sách sau khi trộn chứa chu trình vô hạn")
		}
		if !slices.Equal(gotVals, wantVals) {
			return actual, fmt.Errorf("kết quả sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runMergeCase(t, "sample-1", "Ví dụ 1: xen kẽ có giá trị trùng", "sample", []int{1, 2, 4}, []int{1, 3, 4}, []int{1, 1, 2, 3, 4, 4})
	runMergeCase(t, "sample-2", "Ví dụ 2: cả hai danh sách rỗng", "sample", []int{}, []int{}, []int{})
	runMergeCase(t, "sample-3", "Ví dụ 3: danh sách đầu rỗng", "sample", []int{}, []int{0}, []int{0})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runMergeCase(t, "edge-second-empty", "Danh sách thứ hai rỗng", "edge", []int{1, 5, 9}, []int{}, []int{1, 5, 9})
	runMergeCase(t, "edge-disjoint", "Hai khoảng giá trị tách biệt hoàn toàn", "edge", []int{1, 2, 3}, []int{10, 20, 30}, []int{1, 2, 3, 10, 20, 30})
	runMergeCase(t, "hidden-neg-dup", "Chứa số âm và phần tử trùng lặp", "hidden", []int{-10, -3, 0, 5}, []int{-10, -5, 0, 2, 8}, []int{-10, -10, -5, -3, 0, 0, 2, 5, 8})
	runMergeCase(t, "hidden-unequal", "Độ dài chênh lệch lớn", "hidden", []int{2}, []int{1, 3, 4, 5, 6}, []int{1, 2, 3, 4, 5, 6})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		List1 []int `json:"list1"`
		List2 []int `json:"list2"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.List1) > 100000 || len(in.List2) > 100000 {
		t.Fatalf("độ dài mỗi danh sách không được vượt quá 100000")
	}
	if !slices.IsSorted(in.List1) || !slices.IsSorted(in.List2) {
		t.Fatalf("cả list1 và list2 phải được sắp xếp không giảm")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := mergeTwoLists(ds.BuildList(in.List1), ds.BuildList(in.List2))
		if err := testkit.WriteCustomExpected(ds.ListToSlice(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runMergeCase(t, "custom-1", "Test tùy chỉnh", "custom", in.List1, in.List2, want)
}
