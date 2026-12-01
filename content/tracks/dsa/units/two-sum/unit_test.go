package twosum

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkTwoSum(nums []int, target int, got, want []int) error {
	if len(got) != 2 {
		return fmt.Errorf("cần trả về đúng 2 chỉ số, nhận %v", got)
	}
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("chỉ số không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	if got[0] == got[1] || got[0] < 0 || got[0] >= len(nums) || got[1] < 0 || got[1] >= len(nums) {
		return fmt.Errorf("chỉ số ngoài phạm vi hoặc trùng nhau: %v", got)
	}
	if nums[got[0]]+nums[got[1]] != target {
		return fmt.Errorf("nums[%d] + nums[%d] != %d", got[0], got[1], target)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		nums   []int
		target int
		want   []int
	}{
		{"sample-1", "Ví dụ 1: cặp đầu mảng", []int{2, 7, 11, 15}, 9, []int{0, 1}},
		{"sample-2", "Ví dụ 2: cặp giữa/cuối mảng", []int{3, 2, 4}, 6, []int{1, 2}},
		{"sample-3", "Ví dụ 3: hai phần tử trùng giá trị", []int{3, 3}, 6, []int{0, 1}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(tc.nums), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := twoSum(slices.Clone(tc.nums), tc.target)
			return testkit.MustJSON(got), checkTwoSum(tc.nums, tc.target, got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		nums   []int
		target int
		want   []int
	}{
		{"edge-neg", "Số âm và tổng bằng 0", "edge", []int{-5, 10, 5, 2}, 0, []int{0, 2}},
		{"edge-extreme", "Giá trị lớn gần 10^9", "edge", []int{1000000000, -1000000000, 7, 3}, 0, []int{0, 1}},
		{"hidden-dup", "Tránh tự ghép nums[i] với chính nó", "hidden", []int{4, 1, 9, 4}, 8, []int{0, 3}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(tc.nums), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := twoSum(slices.Clone(tc.nums), tc.target)
			return testkit.MustJSON(got), checkTwoSum(tc.nums, tc.target, got, tc.want)
		})
	}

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
	if len(in.Nums) < 2 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [2, 200000], nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := twoSum(slices.Clone(in.Nums), in.Target)
		if len(ans) != 2 {
			t.Fatalf("đầu vào tùy chỉnh không có cặp nghiệm hợp lệ cho target=%d", in.Target)
		}
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("nums=%s, target=%d", testkit.MustJSON(in.Nums), in.Target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := twoSum(slices.Clone(in.Nums), in.Target)
		return testkit.MustJSON(got), checkTwoSum(in.Nums, in.Target, got, want)
	})
}
