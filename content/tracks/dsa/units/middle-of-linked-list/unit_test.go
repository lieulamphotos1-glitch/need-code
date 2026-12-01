package middleoflinkedlist

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runMiddleCase(t *testing.T, id, name, kind string, vals, wantVals []int) {
	t.Helper()
	head := ds.BuildList(vals)
	inputDisplay := ds.FormatList(head)
	expectedDisplay := ds.FormatList(ds.BuildList(wantVals))

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
		RenderHint:      "linked_list",
	}, func() (string, error) {
		got := middleNode(head)
		gotVals, hasCycle := ds.ListToSliceBounded(got, len(vals)+5)
		actual := ds.FormatList(got)
		if hasCycle {
			return actual, fmt.Errorf("danh sách trả về chứa chu trình vô hạn")
		}
		if !slices.Equal(gotVals, wantVals) {
			return actual, fmt.Errorf("kết quả sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runMiddleCase(t, "sample-1", "Ví dụ 1: độ dài lẻ (5 nút)", "sample", []int{1, 2, 3, 4, 5}, []int{3, 4, 5})
	runMiddleCase(t, "sample-2", "Ví dụ 2: độ dài chẵn (6 nút, lấy nút giữa thứ hai)", "sample", []int{1, 2, 3, 4, 5, 6}, []int{4, 5, 6})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runMiddleCase(t, "edge-empty", "Danh sách rỗng (nil)", "edge", []int{}, []int{})
	runMiddleCase(t, "edge-single", "Danh sách chỉ có 1 nút", "edge", []int{42}, []int{42})
	runMiddleCase(t, "edge-two", "Danh sách có 2 nút", "edge", []int{10, 20}, []int{20})
	runMiddleCase(t, "hidden-dup", "Các nút trùng giá trị", "hidden", []int{7, 7, 7, 7, 7}, []int{7, 7, 7})
	runMiddleCase(t, "hidden-neg", "Chứa số âm và độ dài chẵn lớn hơn", "hidden", []int{-5, -1, 0, 4, 9, 12, 15, 20}, []int{9, 12, 15, 20})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Head []int `json:"head"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Head) > 100000 {
		t.Fatalf("độ dài danh sách không được vượt quá 100000, nhận %d", len(in.Head))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := middleNode(ds.BuildList(in.Head))
		if err := testkit.WriteCustomExpected(ds.ListToSlice(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runMiddleCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Head, want)
}
