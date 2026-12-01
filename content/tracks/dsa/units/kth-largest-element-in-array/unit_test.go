package kthlargestelementinarray

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkKthLargest(got, want int) error {
	if got != want {
		return fmt.Errorf("phần tử lớn thứ k không khớp: nhận %d, kỳ vọng %d", got, want)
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
		{"sample-1", "Ví dụ 1: mảng không trùng lặp", []int{3, 2, 1, 5, 6, 4}, 2, 5},
		{"sample-2", "Ví dụ 2: mảng có nhiều phần tử trùng nhau", []int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findKthLargest(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkKthLargest(got, tc.want)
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
		{"edge-single", "Mảng một phần tử duy nhất", "edge", []int{42}, 1, 42},
		{"edge-k-equals-1", "k = 1 (tìm phần tử lớn nhất toàn mảng)", "edge", []int{-10, 7, 3, 99, 12}, 1, 99},
		{"edge-k-equals-n", "k = n (tìm phần tử nhỏ nhất toàn mảng)", "edge", []int{-10, 7, 3, 99, 12}, 5, -10},
		{"edge-all-negative", "Toàn bộ mảng là số âm", "edge", []int{-5, -1, -9, -3, -2}, 2, -2},
		{"edge-all-equal", "Tất cả phần tử bằng nhau", "edge", []int{8, 8, 8, 8, 8}, 3, 8},
		{"hidden-ascending", "Mảng đã sắp xếp tăng dần", "hidden", []int{1, 2, 3, 4, 5, 6, 7, 8}, 3, 6},
		{"hidden-descending", "Mảng đã sắp xếp giảm dần", "hidden", []int{8, 7, 6, 5, 4, 3, 2, 1}, 6, 3},
		{"hidden-dup-boundary", "Nhiều giá trị trùng nhau đúng tại vị trí biên k", "hidden", []int{10, 5, 5, 5, 1, 20, 5, 15}, 4, 5},
		{"hidden-extremes", "Giá trị âm dương gần biên 10^9", "hidden", []int{-1000000000, 1000000000, 0, 500000000, -500000000}, 2, 500000000},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findKthLargest(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkKthLargest(got, tc.want)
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
		t.Fatalf("k phải nằm trong [1, %d], nhận %d", len(in.Nums), in.K)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := findKthLargest(slices.Clone(in.Nums), in.K)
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
		got := findKthLargest(slices.Clone(in.Nums), in.K)
		return testkit.MustJSON(got), checkKthLargest(got, want)
	})
}
