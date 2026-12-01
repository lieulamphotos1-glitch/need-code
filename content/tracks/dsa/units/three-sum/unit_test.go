package threesum

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkThreeSum(got, want [][]int) error {
	for i, trip := range got {
		if len(trip) != 3 {
			return fmt.Errorf("bộ thứ %d không có đúng 3 phần tử: %v", i, trip)
		}
		if trip[0]+trip[1]+trip[2] != 0 {
			return fmt.Errorf("bộ thứ %d có tổng khác 0: %v", i, trip)
		}
	}
	if !testkit.EqualUnorderedNested(got, want) {
		return fmt.Errorf("tập bộ ba không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want [][]int
	}{
		{"sample-1", "Ví dụ 1: nhiều bộ ba và phần tử trùng", []int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{"sample-2", "Ví dụ 2: không có bộ ba hợp lệ", []int{0, 1, 1}, [][]int{}},
		{"sample-3", "Ví dụ 3: ba số 0", []int{0, 0, 0}, [][]int{{0, 0, 0}}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := threeSum(slices.Clone(tc.nums))
			if got == nil {
				got = [][]int{}
			}
			return testkit.MustJSON(got), checkThreeSum(got, tc.want)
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
		want [][]int
	}{
		{"edge-many-zeros", "Nhiều số 0 phải khử trùng thành đúng 1 bộ", "edge", []int{0, 0, 0, 0, 0}, [][]int{{0, 0, 0}}},
		{"edge-all-pos", "Toàn số dương", "edge", []int{1, 2, 3, 4, 5}, [][]int{}},
		{"edge-all-neg", "Toàn số âm", "edge", []int{-5, -4, -3, -2, -1}, [][]int{}},
		{"hidden-heavy-dup", "Khử trùng lặp ở cả l và r", "hidden", []int{-2, 0, 0, 2, 2}, [][]int{{-2, 0, 2}}},
		{
			"hidden-multi",
			"Nhiều tổ hợp trùng lặp phức tạp",
			"hidden",
			[]int{-4, -2, -2, -2, 0, 1, 2, 2, 2, 3, 3, 4, 4, 6, 6},
			[][]int{{-4, -2, 6}, {-4, 0, 4}, {-4, 1, 3}, {-4, 2, 2}, {-2, -2, 4}, {-2, 0, 2}},
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := threeSum(slices.Clone(tc.nums))
			if got == nil {
				got = [][]int{}
			}
			return testkit.MustJSON(got), checkThreeSum(got, tc.want)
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
	if len(in.Nums) < 3 || len(in.Nums) > 5000 {
		t.Fatalf("độ dài nums phải nằm trong [3, 5000], nhận %d", len(in.Nums))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := threeSum(slices.Clone(in.Nums))
		if ans == nil {
			ans = [][]int{}
		}
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want [][]int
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
		got := threeSum(slices.Clone(in.Nums))
		if got == nil {
			got = [][]int{}
		}
		return testkit.MustJSON(got), checkThreeSum(got, want)
	})
}
