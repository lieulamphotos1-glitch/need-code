package largestrectangle

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkArea(got, want int) error {
	if got != want {
		return fmt.Errorf("diện tích không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id      string
		name    string
		heights []int
		want    int
	}{
		{"sample-1", "Ví dụ 1: biểu đồ nhiều đỉnh cao thấp", []int{2, 1, 5, 6, 2, 3}, 10},
		{"sample-2", "Ví dụ 2: hai cột tăng dần", []int{2, 4}, 4},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(tc.heights)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := largestRectangleArea(slices.Clone(tc.heights))
			return testkit.MustJSON(got), checkArea(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id      string
		name    string
		kind    string
		heights []int
		want    int
	}{
		{"edge-single", "Một cột duy nhất", "edge", []int{7}, 7},
		{"edge-single-zero", "Một cột chiều cao 0", "edge", []int{0}, 0},
		{"edge-all-zeros", "Toàn bộ các cột bằng 0", "edge", []int{0, 0, 0, 0}, 0},
		{"edge-all-equal", "Tất cả các cột cùng chiều cao", "edge", []int{4, 4, 4, 4, 4}, 20},
		{"edge-ascending", "Chiều cao tăng dần nghiêm ngặt", "edge", []int{1, 2, 3, 4, 5}, 9},
		{"edge-descending", "Chiều cao giảm dần nghiêm ngặt", "edge", []int{5, 4, 3, 2, 1}, 9},
		{"hidden-zero-barrier", "Cột 0 chia đôi biểu đồ", "hidden", []int{2, 0, 2}, 2},
		{"hidden-dip-plateau", "Khối chữ nhật trải qua nhiều cột có hõm ở giữa", "hidden", []int{4, 2, 0, 3, 2, 5}, 6},
		{"hidden-three-bar-span", "Hình chữ nhật lớn nhất dựa trên cột thấp ở giữa", "hidden", []int{6, 2, 5, 4, 5, 1, 6}, 12},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(tc.heights)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := largestRectangleArea(slices.Clone(tc.heights))
			return testkit.MustJSON(got), checkArea(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Heights []int `json:"heights"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Heights) < 1 || len(in.Heights) > 200000 {
		t.Fatalf("độ dài heights phải nằm trong [1, 200000], nhận %d", len(in.Heights))
	}
	for i, h := range in.Heights {
		if h < 0 || h > 1000000000 {
			t.Fatalf("heights[%d] = %d nằm ngoài phạm vi [0, 10^9]", i, h)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := largestRectangleArea(slices.Clone(in.Heights))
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
		InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(in.Heights)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := largestRectangleArea(slices.Clone(in.Heights))
		return testkit.MustJSON(got), checkArea(got, want)
	})
}
