package twosumiisorted

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkTwoSumII(numbers []int, target int, got, want []int) error {
	if len(got) != 2 {
		return fmt.Errorf("cần trả về đúng 2 chỉ số 1-indexed, nhận %v", got)
	}
	if !slices.Equal(got, want) {
		return fmt.Errorf("chỉ số 1-indexed không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	if got[0] < 1 || got[0] >= got[1] || got[1] > len(numbers) {
		return fmt.Errorf("chỉ số 1-indexed không hợp lệ: %v", got)
	}
	if numbers[got[0]-1]+numbers[got[1]-1] != target {
		return fmt.Errorf("numbers[%d] + numbers[%d] != %d", got[0]-1, got[1]-1, target)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id      string
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{"sample-1", "Ví dụ 1: cặp ở đầu mảng", []int{2, 7, 11, 15}, 9, []int{1, 2}},
		{"sample-2", "Ví dụ 2: cặp ở hai đầu mảng", []int{2, 3, 4}, 6, []int{1, 3}},
		{"sample-3", "Ví dụ 3: có số âm", []int{-1, 0}, -1, []int{1, 2}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("numbers=%s, target=%d", testkit.MustJSON(tc.numbers), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := twoSumII(slices.Clone(tc.numbers), tc.target)
			return testkit.MustJSON(got), checkTwoSumII(tc.numbers, tc.target, got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id      string
		name    string
		kind    string
		numbers []int
		target  int
		want    []int
	}{
		{"edge-neg", "Mảng chứa nhiều số âm", "edge", []int{-10, -5, -2, 0, 4, 8}, -7, []int{2, 3}},
		{"edge-dup", "Hai phần tử trùng giá trị tạo nên target", "edge", []int{1, 3, 3, 8}, 6, []int{2, 3}},
		{"hidden-ends", "Cặp đối nhau ở hai biên ngoài cùng", "hidden", []int{-1000, -500, 0, 200, 1000}, 0, []int{1, 5}},
		{"hidden-middle", "Cặp nghiệm nằm sát nhau ở giữa mảng", "hidden", []int{1, 2, 4, 6, 8, 9, 14, 15}, 14, []int{4, 5}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("numbers=%s, target=%d", testkit.MustJSON(tc.numbers), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := twoSumII(slices.Clone(tc.numbers), tc.target)
			return testkit.MustJSON(got), checkTwoSumII(tc.numbers, tc.target, got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Numbers []int `json:"numbers"`
		Target  int   `json:"target"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Numbers) < 2 || len(in.Numbers) > 200000 {
		t.Fatalf("độ dài numbers phải nằm trong [2, 200000], nhận %d", len(in.Numbers))
	}
	if !slices.IsSorted(in.Numbers) {
		t.Fatalf("đầu vào tùy chỉnh phải là mảng đã sắp xếp không giảm")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := twoSumII(slices.Clone(in.Numbers), in.Target)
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
		InputDisplay:    fmt.Sprintf("numbers=%s, target=%d", testkit.MustJSON(in.Numbers), in.Target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := twoSumII(slices.Clone(in.Numbers), in.Target)
		return testkit.MustJSON(got), checkTwoSumII(in.Numbers, in.Target, got, want)
	})
}
