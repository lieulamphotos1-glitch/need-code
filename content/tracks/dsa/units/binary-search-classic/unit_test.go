package binarysearchclassic

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runSearchCase(t *testing.T, id, name, kind string, nums []int, target, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(nums), target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := search(slices.Clone(nums), target)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("chỉ số không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runSearchCase(t, "sample-1", "Ví dụ 1: tìm thấy ở nửa phải", "sample", []int{-1, 0, 3, 5, 9, 12}, 9, 4)
	runSearchCase(t, "sample-2", "Ví dụ 2: không tồn tại trong mảng", "sample", []int{-1, 0, 3, 5, 9, 12}, 2, -1)
	runSearchCase(t, "sample-3", "Ví dụ 3: mảng một phần tử khớp target", "sample", []int{5}, 5, 0)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runSearchCase(t, "edge-empty", "Mảng rỗng", "edge", []int{}, 5, -1)
	runSearchCase(t, "edge-single-miss", "Mảng một phần tử không khớp", "edge", []int{5}, -5, -1)
	runSearchCase(t, "edge-first", "Target nằm ở đầu mảng", "edge", []int{-10, -3, 0, 4, 8, 15}, -10, 0)
	runSearchCase(t, "edge-last", "Target nằm ở cuối mảng", "edge", []int{-10, -3, 0, 4, 8, 15}, 15, 5)
	runSearchCase(t, "edge-too-small", "Target nhỏ hơn mọi phần tử", "edge", []int{1, 3, 5, 7, 9}, 0, -1)
	runSearchCase(t, "edge-too-large", "Target lớn hơn mọi phần tử", "edge", []int{1, 3, 5, 7, 9}, 100, -1)
	runSearchCase(t, "hidden-even", "Mảng độ dài chẵn, tìm ở giữa", "hidden", []int{-1000000000, -50, 0, 42, 999, 1000000000}, 42, 3)
	runSearchCase(t, "hidden-two-elems", "Mảng hai phần tử tìm phần tử thứ hai", "hidden", []int{2, 5}, 5, 1)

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
		if err := testkit.WriteCustomExpected(search(slices.Clone(in.Nums), in.Target)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runSearchCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Nums, in.Target, want)
}
