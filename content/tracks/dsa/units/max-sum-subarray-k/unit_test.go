package maxsumsubarrayk

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkMaxSum(got, want int) error {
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
		k    int
		want int
	}{
		{"sample-1", "Ví dụ 1: cửa sổ tối ưu ở giữa mảng", []int{2, 1, 5, 1, 3, 2}, 3, 9},
		{"sample-2", "Ví dụ 2: cửa sổ độ dài 2", []int{2, 3, 4, 1, 5}, 2, 7},
		{"sample-3", "Ví dụ 3: mảng toàn số âm", []int{-5, -2, -8, -1}, 2, -7},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxSumSubarrayK(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkMaxSum(got, tc.want)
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
		k    int
		want int
	}{
		{"edge-single", "Mảng 1 phần tử âm với k = 1", "edge", []int{-42}, 1, -42},
		{"edge-k-eq-n", "Cửa sổ bằng đúng độ dài mảng", "edge", []int{3, -1, 4, -2, 5}, 5, 9},
		{"edge-k-one", "k = 1 tìm phần tử lớn nhất", "edge", []int{-10, -3, -20, -1, -7}, 1, -1},
		{"edge-large-int", "Tổng vượt quá int32 cần int64", "edge", []int{1000000000, 1000000000, 1000000000, -5}, 3, 3000000000},
		{"hidden-tail", "Tổng lớn nhất nằm ở k phần tử cuối", "hidden", []int{1, 2, -10, 4, 5, 6}, 3, 15},
		{"hidden-head", "Tổng lớn nhất nằm ở k phần tử đầu", "hidden", []int{10, 8, -20, 3, 4, 5}, 2, 18},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxSumSubarrayK(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkMaxSum(got, tc.want)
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
		K    int   `json:"k"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Nums) < 1 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [1, 200000], nhận %d", len(in.Nums))
	}
	if in.K < 1 || in.K > len(in.Nums) {
		t.Fatalf("k phải nằm trong [1, len(nums)]=[1, %d], nhận %d", len(in.Nums), in.K)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := maxSumSubarrayK(slices.Clone(in.Nums), in.K)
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
		InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(in.Nums), in.K),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := maxSumSubarrayK(slices.Clone(in.Nums), in.K)
		return testkit.MustJSON(got), checkMaxSum(got, want)
	})
}
