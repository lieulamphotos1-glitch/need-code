package searchinrotatedsortedarray

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runSearchRotatedCase(t *testing.T, id, name, kind string, nums []int, target, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(nums), target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := searchRotated(slices.Clone(nums), target)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("chỉ số không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func validateRotatedUnique(nums []int) error {
	if len(nums) > 200000 {
		return fmt.Errorf("độ dài nums không được vượt quá 200000, nhận %d", len(nums))
	}
	if len(nums) <= 1 {
		return nil
	}
	drops := 0
	for i := 1; i < len(nums); i++ {
		if nums[i] == nums[i-1] {
			return fmt.Errorf("mảng không được chứa phần tử trùng lặp (tại chỉ số %d)", i)
		}
		if nums[i] < nums[i-1] {
			drops++
		}
	}
	if drops > 1 || (drops == 1 && nums[len(nums)-1] >= nums[0]) {
		return fmt.Errorf("đầu vào tùy chỉnh không phải mảng tăng dần nghiêm ngặt bị xoay hợp lệ")
	}
	return nil
}

func TestSample(t *testing.T) {
	runSearchRotatedCase(t, "sample-1", "Ví dụ 1: tìm thấy sau điểm gãy", "sample", []int{4, 5, 6, 7, 0, 1, 2}, 0, 4)
	runSearchRotatedCase(t, "sample-2", "Ví dụ 2: target không tồn tại", "sample", []int{4, 5, 6, 7, 0, 1, 2}, 3, -1)
	runSearchRotatedCase(t, "sample-3", "Ví dụ 3: mảng một phần tử không khớp", "sample", []int{1}, 0, -1)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runSearchRotatedCase(t, "edge-empty", "Mảng rỗng", "edge", []int{}, 5, -1)
	runSearchRotatedCase(t, "edge-single-hit", "Mảng một phần tử khớp target", "edge", []int{1}, 1, 0)
	runSearchRotatedCase(t, "edge-two-trap", "Bẫy dấu <= với hai phần tử xoay [3, 1], tìm 1", "edge", []int{3, 1}, 1, 1)
	runSearchRotatedCase(t, "edge-two-first", "Hai phần tử xoay [3, 1], tìm 3", "edge", []int{3, 1}, 3, 0)
	runSearchRotatedCase(t, "edge-not-rotated", "Mảng không bị xoay", "edge", []int{1, 2, 3, 4, 5}, 4, 3)
	runSearchRotatedCase(t, "edge-first-elem", "Target ở đầu mảng xoay", "edge", []int{4, 5, 6, 7, 0, 1, 2}, 4, 0)
	runSearchRotatedCase(t, "edge-last-elem", "Target ở cuối mảng xoay", "edge", []int{4, 5, 6, 7, 0, 1, 2}, 2, 6)
	runSearchRotatedCase(t, "hidden-pivot-right", "Điểm gãy nằm bên phải, tìm ở đoạn trái", "hidden", []int{5, 6, 7, 8, 9, 1, 2}, 6, 1)
	runSearchRotatedCase(t, "hidden-pivot-left", "Điểm gãy nằm bên trái, tìm ở đoạn phải", "hidden", []int{8, 1, 2, 3, 4, 5, 6}, 5, 5)
	runSearchRotatedCase(t, "hidden-neg", "Mảng xoay chứa số âm", "hidden", []int{-2, 0, 5, -10, -7, -4}, -7, 4)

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
	if err := validateRotatedUnique(in.Nums); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(searchRotated(slices.Clone(in.Nums), in.Target)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runSearchRotatedCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Nums, in.Target, want)
}
