package searchinsertposition

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runInsertCase(t *testing.T, id, name, kind string, nums []int, target, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(nums), target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := searchInsert(slices.Clone(nums), target)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("vị trí chèn không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runInsertCase(t, "sample-1", "Ví dụ 1: target tồn tại trong mảng", "sample", []int{1, 3, 5, 6}, 5, 2)
	runInsertCase(t, "sample-2", "Ví dụ 2: chèn vào giữa mảng", "sample", []int{1, 3, 5, 6}, 2, 1)
	runInsertCase(t, "sample-3", "Ví dụ 3: chèn vào sau phần tử cuối", "sample", []int{1, 3, 5, 6}, 7, 4)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runInsertCase(t, "edge-before-first", "Chèn vào đầu mảng (nhỏ hơn mọi phần tử)", "edge", []int{1, 3, 5, 6}, 0, 0)
	runInsertCase(t, "edge-empty", "Mảng rỗng trả về chỉ số 0", "edge", []int{}, 42, 0)
	runInsertCase(t, "edge-single-lt", "Mảng một phần tử: chèn trước", "edge", []int{5}, 2, 0)
	runInsertCase(t, "edge-single-eq", "Mảng một phần tử: khớp chính xác", "edge", []int{5}, 5, 0)
	runInsertCase(t, "edge-single-gt", "Mảng một phần tử: chèn sau", "edge", []int{5}, 9, 1)
	runInsertCase(t, "hidden-neg", "Mảng chứa số âm", "hidden", []int{-10, -5, -2, 0, 4}, -6, 1)
	runInsertCase(t, "hidden-last-exact", "Khớp đúng phần tử cuối mảng", "hidden", []int{2, 4, 6, 8, 10}, 10, 4)
	runInsertCase(t, "hidden-even", "Mảng độ dài chẵn, chèn gần cuối", "hidden", []int{1, 3, 5, 7, 9, 11, 13, 15}, 12, 6)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Nums   []int `json:"nums"`
		Target int   `json:"target"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums không được vượt quá 200000, nhận %d", len(in.Nums))
	}
	for i := 1; i < len(in.Nums); i++ {
		if in.Nums[i] <= in.Nums[i-1] {
			t.Fatalf("đầu vào tùy chỉnh phải là mảng tăng dần nghiêm ngặt (lỗi tại chỉ số %d)", i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(searchInsert(slices.Clone(in.Nums), in.Target)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runInsertCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Nums, in.Target, want)
}
