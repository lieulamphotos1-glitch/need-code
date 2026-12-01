package findminimuminrotatedsortedarray

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runFindMinCase(t *testing.T, id, name, kind string, nums []int, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(nums)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := findMin(slices.Clone(nums))
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("giá trị nhỏ nhất không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func validateRotatedUnique(nums []int) error {
	if len(nums) < 1 || len(nums) > 200000 {
		return fmt.Errorf("độ dài nums phải nằm trong [1, 200000], nhận %d", len(nums))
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
	runFindMinCase(t, "sample-1", "Ví dụ 1: xoay 3 lần", "sample", []int{3, 4, 5, 1, 2}, 1)
	runFindMinCase(t, "sample-2", "Ví dụ 2: xoay 4 lần", "sample", []int{4, 5, 6, 7, 0, 1, 2}, 0)
	runFindMinCase(t, "sample-3", "Ví dụ 3: mảng không bị xoay", "sample", []int{11, 13, 15, 17}, 11)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runFindMinCase(t, "edge-single", "Mảng một phần tử", "edge", []int{42}, 42)
	runFindMinCase(t, "edge-two-sorted", "Hai phần tử không xoay", "edge", []int{1, 2}, 1)
	runFindMinCase(t, "edge-two-rotated", "Hai phần tử bị xoay", "edge", []int{2, 1}, 1)
	runFindMinCase(t, "edge-min-at-tail", "Phần tử nhỏ nhất nằm ngay cuối mảng", "edge", []int{2, 3, 4, 5, 6, 1}, 1)
	runFindMinCase(t, "edge-min-at-one", "Phần tử nhỏ nhất nằm tại chỉ số 1", "edge", []int{10, -5, -2, 0, 3, 7}, -5)
	runFindMinCase(t, "hidden-all-neg", "Mảng toàn số âm bị xoay", "hidden", []int{-3, -1, -10, -8, -5}, -10)
	runFindMinCase(t, "hidden-mid-pivot", "Phần tử nhỏ nhất nằm chính giữa mảng", "hidden", []int{50, 60, 70, 80, 10, 20, 30, 40}, 10)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Nums []int `json:"nums"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if err := validateRotatedUnique(in.Nums); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(findMin(slices.Clone(in.Nums))); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runFindMinCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Nums, want)
}
