package productofarrayexceptself

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkSlice(got, want []int) error {
	if !slices.Equal(got, want) {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want []int
	}{
		{"sample-1", "Ví dụ 1: mảng số dương", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"sample-2", "Ví dụ 2: mảng có một số 0 và số âm", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := productExceptSelf(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkSlice(got, tc.want)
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
		want []int
	}{
		{"edge-two-zeros", "Có từ hai số 0 trở lên", "edge", []int{0, 0, 2, 3}, []int{0, 0, 0, 0}},
		{"edge-min-len", "Mảng độ dài tối thiểu 2 phần tử", "edge", []int{5, -2}, []int{-2, 5}},
		{"edge-zero-start", "Số 0 nằm ngay đầu mảng", "edge", []int{0, 4, 5}, []int{20, 0, 0}},
		{"hidden-all-neg", "Tất cả phần tử đều âm", "hidden", []int{-1, -2, -3, -4}, []int{-24, -12, -8, -6}},
		{"hidden-all-ones", "Toàn bộ mảng là số 1", "hidden", []int{1, 1, 1, 1, 1}, []int{1, 1, 1, 1, 1}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := productExceptSelf(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkSlice(got, tc.want)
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
	if len(in.Nums) < 2 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [2, 200000], nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := productExceptSelf(slices.Clone(in.Nums))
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
		InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(in.Nums)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := productExceptSelf(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkSlice(got, want)
	})
}
