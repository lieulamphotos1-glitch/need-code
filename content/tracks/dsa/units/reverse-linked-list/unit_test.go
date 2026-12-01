package reverselinkedlist

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runReverseCase(t *testing.T, id, name, kind string, vals, wantVals []int) {
	t.Helper()
	head := ds.BuildList(vals)
	// Chụp hiển thị đầu vào trước khi hàm sửa đổi các con trỏ Next tại chỗ.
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
		got := reverseList(head)
		gotVals, hasCycle := ds.ListToSliceBounded(got, len(vals)+5)
		actual := ds.FormatList(got)
		if hasCycle {
			return actual, fmt.Errorf("danh sách trả về chứa chu trình vô hạn (kiểm tra lại liên kết đuôi trỏ về nil)")
		}
		if !slices.Equal(gotVals, wantVals) {
			return actual, fmt.Errorf("kết quả sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runReverseCase(t, "sample-1", "Ví dụ 1: 5 nút tăng dần", "sample", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1})
	runReverseCase(t, "sample-2", "Ví dụ 2: 2 nút", "sample", []int{1, 2}, []int{2, 1})
	runReverseCase(t, "sample-3", "Ví dụ 3: danh sách rỗng", "sample", []int{}, []int{})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runReverseCase(t, "edge-single", "Một nút duy nhất", "edge", []int{99}, []int{99})
	runReverseCase(t, "hidden-neg", "Chứa số âm và số 0", "hidden", []int{-3, 0, 5, -1}, []int{-1, 5, 0, -3})
	runReverseCase(t, "hidden-palindrome", "Danh sách đối xứng", "hidden", []int{1, 2, 3, 2, 1}, []int{1, 2, 3, 2, 1})
	runReverseCase(t, "hidden-longer", "Danh sách 10 phần tử", "hidden", []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}, []int{100, 90, 80, 70, 60, 50, 40, 30, 20, 10})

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
		ans := reverseList(ds.BuildList(in.Head))
		if err := testkit.WriteCustomExpected(ds.ListToSlice(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runReverseCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Head, want)
}
