package maximumsubarray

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
		{"sample-1", "Ví dụ 1: mảng hỗn hợp âm dương", []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{"sample-2", "Ví dụ 2: mảng một phần tử dương", []int{1}, 1},
		{"sample-3", "Ví dụ 3: toàn mảng là nghiệm tối ưu", []int{5, 4, -1, 7, 8}, 23},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxSubArray(slices.Clone(tc.nums))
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
		{"edge-all-negative", "Mảng toàn số âm (tránh khởi tạo best = 0)", "edge", []int{-8, -3, -6, -2, -5, -4}, -2},
		{"edge-single-negative", "Một phần tử âm duy nhất", "edge", []int{-7}, -7},
		{"edge-all-zeros", "Toàn số 0", "edge", []int{0, 0, 0}, 0},
		{"hidden-prefix-reset", "Cắt bỏ tiền tố âm để mở mảng con mới", "hidden", []int{2, -5, 4, -1, 3}, 6},
		{"hidden-bridge-negative", "Giữ lại số âm nhỏ vì tổng tiền tố vẫn dương", "hidden", []int{4, -1, 2, -2, 5}, 8},
		{"hidden-large-sum", "Tổng lớn với phần tử sát biên 10^4", "hidden", []int{10000, 10000, -1, 10000}, 29999},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxSubArray(slices.Clone(tc.nums))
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
	if len(in.Nums) < 1 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [1, 200000], nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := maxSubArray(slices.Clone(in.Nums))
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
		got := maxSubArray(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
