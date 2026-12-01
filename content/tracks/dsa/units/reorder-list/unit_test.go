package reorderlist

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runReorderCase(t *testing.T, id, name, kind string, vals, wantVals []int) {
	t.Helper()
	head := ds.BuildList(vals)
	// Chụp hiển thị đầu vào TRƯỚC khi gọi hàm sửa đổi tại chỗ để không bao giờ bị ghi đè.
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
		reorderList(head)
		gotVals, hasCycle := ds.ListToSliceBounded(head, len(vals)+5)
		actual := ds.FormatList(head)
		if hasCycle {
			return actual, fmt.Errorf("danh sách sau khi sắp xếp lại chứa chu trình vô hạn (kiểm tra bước ngắt slow.Next = nil)")
		}
		if !slices.Equal(gotVals, wantVals) {
			return actual, fmt.Errorf("kết quả sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runReorderCase(t, "sample-1", "Ví dụ 1: độ dài chẵn (4 nút)", "sample", []int{1, 2, 3, 4}, []int{1, 4, 2, 3})
	runReorderCase(t, "sample-2", "Ví dụ 2: độ dài lẻ (5 nút)", "sample", []int{1, 2, 3, 4, 5}, []int{1, 5, 2, 4, 3})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runReorderCase(t, "edge-empty", "Danh sách rỗng (nil)", "edge", []int{}, []int{})
	runReorderCase(t, "edge-single", "Một nút duy nhất", "edge", []int{1}, []int{1})
	runReorderCase(t, "edge-two", "Hai nút giữ nguyên thứ tự", "edge", []int{1, 2}, []int{1, 2})
	runReorderCase(t, "edge-three", "Ba nút (1 -> 3 -> 2)", "edge", []int{1, 2, 3}, []int{1, 3, 2})
	runReorderCase(t, "hidden-six", "Độ dài chẵn 6 nút", "hidden", []int{10, 20, 30, 40, 50, 60}, []int{10, 60, 20, 50, 30, 40})
	runReorderCase(t, "hidden-dup", "Các nút trùng giá trị", "hidden", []int{2, 2, 1, 3, 1}, []int{2, 1, 2, 3, 1})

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
		head := ds.BuildList(in.Head)
		reorderList(head)
		if err := testkit.WriteCustomExpected(ds.ListToSlice(head)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runReorderCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Head, want)
}
