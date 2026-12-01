package removenthnodefromend

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runRemoveCase(t *testing.T, id, name, kind string, vals []int, n int, wantVals []int) {
	t.Helper()
	head := ds.BuildList(vals)
	inputDisplay := fmt.Sprintf("head=%s, n=%d", ds.FormatList(head), n)
	expectedDisplay := ds.FormatList(ds.BuildList(wantVals))

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
		RenderHint:      "linked_list",
	}, func() (string, error) {
		got := removeNthFromEnd(head, n)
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
	runRemoveCase(t, "sample-1", "Ví dụ 1: xóa nút thứ 2 từ cuối", "sample", []int{1, 2, 3, 4, 5}, 2, []int{1, 2, 3, 5})
	runRemoveCase(t, "sample-2", "Ví dụ 2: danh sách 1 nút, xóa nút duy nhất", "sample", []int{1}, 1, []int{})
	runRemoveCase(t, "sample-3", "Ví dụ 3: xóa nút cuối cùng", "sample", []int{1, 2}, 1, []int{1})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runRemoveCase(t, "edge-remove-head-2", "Xóa đúng nút head (2 nút, n = 2)", "edge", []int{1, 2}, 2, []int{2})
	runRemoveCase(t, "edge-remove-head-4", "Xóa đúng nút head trên danh sách 4 nút", "edge", []int{10, 20, 30, 40}, 4, []int{20, 30, 40})
	runRemoveCase(t, "hidden-remove-tail", "Xóa nút cuối của danh sách 5 nút", "hidden", []int{5, 4, 3, 2, 1}, 1, []int{5, 4, 3, 2})
	runRemoveCase(t, "hidden-dup-vals", "Xóa nút giữa khi có giá trị trùng lặp", "hidden", []int{7, 7, 8, 7, 9}, 3, []int{7, 7, 7, 9})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Head []int `json:"head"`
		N    int   `json:"n"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Head) < 1 || len(in.Head) > 100000 {
		t.Fatalf("độ dài danh sách phải nằm trong [1, 100000], nhận %d", len(in.Head))
	}
	if in.N < 1 || in.N > len(in.Head) {
		t.Fatalf("n phải nằm trong [1, %d], nhận %d", len(in.Head), in.N)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := removeNthFromEnd(ds.BuildList(in.Head), in.N)
		if err := testkit.WriteCustomExpected(ds.ListToSlice(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runRemoveCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Head, in.N, want)
}
