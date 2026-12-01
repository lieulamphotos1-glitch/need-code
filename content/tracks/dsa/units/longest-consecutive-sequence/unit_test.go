package longestconsecutivesequence

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want int
	}{
		{"sample-1", "Ví dụ 1: dãy [1, 2, 3, 4]", []int{100, 4, 200, 1, 3, 2}, 4},
		{"sample-2", "Ví dụ 2: dãy 0..8 có phần tử trùng", []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, 9},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := longestConsecutive(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		nums []int
		want int
	}{
		{"edge-empty", "Mảng rỗng", "edge", []int{}, 0},
		{"edge-single", "Mảng một phần tử", "edge", []int{42}, 1},
		{"edge-all-dup", "Mọi phần tử trùng nhau", "edge", []int{5, 5, 5, 5}, 1},
		{"edge-negative", "Dãy liên tiếp đi qua số âm và số 0", "edge", []int{-3, -2, -1, 0, 1, 10, 11}, 5},
		{"hidden-multi-streaks", "Nhiều dãy tách rời và giá trị âm", "hidden", []int{9, 1, 4, 7, 3, -1, 0, 5, 8, -1, 6}, 7},
		{"hidden-dup-in-streak", "Nhiều giá trị trùng nằm ngay trong dãy", "hidden", []int{1, 2, 0, 1, 2, 0, 3}, 4},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := longestConsecutive(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}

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
	if len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums không được vượt quá 200000, nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := longestConsecutive(slices.Clone(in.Nums))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(in.Nums)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := longestConsecutive(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
