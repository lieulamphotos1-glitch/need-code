package houserobber

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkRob(got, want int) error {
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
		{"sample-1", "Ví dụ 1: dãy 4 ngôi nhà", []int{1, 2, 3, 1}, 4},
		{"sample-2", "Ví dụ 2: dãy 5 ngôi nhà", []int{2, 7, 9, 3, 1}, 12},
		{"sample-3", "Ví dụ 3: bỏ qua liền 2 ngôi nhà giữa", []int{2, 1, 1, 2}, 4},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := rob(slices.Clone(tc.nums))
			return fmt.Sprintf("%d", got), checkRob(got, tc.want)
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
		{"edge-single", "Biên 1 ngôi nhà", "edge", []int{5}, 5},
		{"edge-two", "Biên 2 ngôi nhà chọn lớn hơn", "edge", []int{2, 9}, 9},
		{"edge-zeros", "Toàn bộ giá trị bằng 0", "edge", []int{0, 0, 0, 0}, 0},
		{"hidden-mixed", "Dãy pha trộn có nhà giá trị đột biến", "hidden", []int{6, 7, 1, 30, 8, 2, 4}, 41},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := rob(slices.Clone(tc.nums))
			return fmt.Sprintf("%d", got), checkRob(got, tc.want)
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
	for i, v := range in.Nums {
		if v < 0 {
			t.Fatalf("nums[%d] không được âm, nhận %d", i, v)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := rob(slices.Clone(in.Nums))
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
		got := rob(slices.Clone(in.Nums))
		return fmt.Sprintf("%d", got), checkRob(got, want)
	})
}
