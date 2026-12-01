package containsduplicate

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want bool
	}{
		{"sample-1", "Ví dụ 1: có phần tử trùng", []int{1, 2, 3, 1}, true},
		{"sample-2", "Ví dụ 2: mọi phần tử phân biệt", []int{1, 2, 3, 4}, false},
		{"sample-3", "Ví dụ 3: nhiều giá trị lặp lại", []int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}, true},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := containsDuplicate(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkBool(got, tc.want)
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
		want bool
	}{
		{"edge-empty", "Mảng rỗng", "edge", []int{}, false},
		{"edge-single", "Mảng một phần tử", "edge", []int{42}, false},
		{"edge-neg-extreme", "Số âm cực trị -10^9 trùng nhau", "edge", []int{-1000000000, 0, 1000000000, -1000000000}, true},
		{"hidden-tail-dup", "Hai phần tử trùng ở cuối mảng", "hidden", []int{10, 20, 30, 40, 50, 50}, true},
		{"hidden-neg-distinct", "Các số âm liên tiếp phân biệt", "hidden", []int{-5, -4, -3, -2, -1, 0}, false},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := containsDuplicate(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkBool(got, tc.want)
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
		ans := containsDuplicate(slices.Clone(in.Nums))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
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
		got := containsDuplicate(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
