package longestincreasingsubsequence

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkLIS(got, want int) error {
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
		{"sample-1", "Ví dụ 1: mảng hỗn hợp kinh điển", []int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{"sample-2", "Ví dụ 2: có phần tử lặp giá trị", []int{0, 1, 0, 3, 2, 3}, 4},
		{"sample-3", "Ví dụ 3: toàn bộ phần tử bằng nhau", []int{7, 7, 7, 7, 7, 7, 7}, 1},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := lengthOfLIS(slices.Clone(tc.nums))
			return fmt.Sprintf("%d", got), checkLIS(got, tc.want)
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
		{"edge-single", "Biên 1 phần tử", "edge", []int{42}, 1},
		{"edge-decreasing", "Mảng giảm dần nghiêm ngặt", "edge", []int{9, 7, 5, 3, 1}, 1},
		{"edge-increasing", "Mảng tăng dần có số âm", "edge", []int{-5, -2, 0, 4, 8}, 5},
		{"hidden-negatives", "Số âm đan xen dương", "hidden", []int{-10, -3, -5, -1, 0, -2, 4}, 5},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := lengthOfLIS(slices.Clone(tc.nums))
			return fmt.Sprintf("%d", got), checkLIS(got, tc.want)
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
	if len(in.Nums) < 1 || len(in.Nums) > 100000 {
		t.Fatalf("độ dài nums phải nằm trong [1, 100000], nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := lengthOfLIS(slices.Clone(in.Nums))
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
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := lengthOfLIS(slices.Clone(in.Nums))
		return fmt.Sprintf("%d", got), checkLIS(got, want)
	})
}
