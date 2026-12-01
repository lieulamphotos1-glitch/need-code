package laststoneweight

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkStoneWeight(got, want int) error {
	if got != want {
		return fmt.Errorf("trọng lượng còn lại không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		stones []int
		want   int
	}{
		{"sample-1", "Ví dụ 1: chuỗi va chạm nhiều lượt", []int{2, 7, 4, 1, 8, 1}, 1},
		{"sample-2", "Ví dụ 2: chỉ có một viên đá", []int{1}, 1},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("stones=%s", testkit.MustJSON(tc.stones)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := lastStoneWeight(slices.Clone(tc.stones))
			return testkit.MustJSON(got), checkStoneWeight(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		stones []int
		want   int
	}{
		{"edge-two-equal", "Hai viên đá bằng nhau triệt tiêu hoàn toàn", "edge", []int{5, 5}, 0},
		{"edge-two-diff", "Hai viên đá chênh lệch trọng lượng", "edge", []int{10, 3}, 7},
		{"edge-all-equal-odd", "Số lẻ viên đá cùng trọng lượng", "edge", []int{4, 4, 4}, 4},
		{"edge-all-equal-even", "Số chẵn viên đá cùng trọng lượng", "edge", []int{3, 3, 3, 3}, 0},
		{"hidden-chain", "Chuỗi va chạm tạo ra viên đá trung gian mới", "hidden", []int{31, 26, 33, 21, 40}, 9},
		{"hidden-descending", "Dãy giảm dần liên tiếp từ 10 về 1", "hidden", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, 1},
		{"hidden-large-values", "Trọng lượng lớn với nhiều cặp gần bằng nhau", "hidden", []int{1000, 999, 500, 499, 1}, 1},
		{"hidden-duplicates", "Nhiều giá trị trùng lặp xen kẽ", "hidden", []int{7, 6, 7, 6, 9}, 3},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("stones=%s", testkit.MustJSON(tc.stones)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := lastStoneWeight(slices.Clone(tc.stones))
			return testkit.MustJSON(got), checkStoneWeight(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Stones []int `json:"stones"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Stones) < 1 || len(in.Stones) > 100000 {
		t.Fatalf("số viên đá phải nằm trong [1, 100000], nhận %d", len(in.Stones))
	}
	for i, w := range in.Stones {
		if w < 1 || w > 1000000000 {
			t.Fatalf("trọng lượng stones[%d] phải nằm trong [1, 10^9], nhận %d", i, w)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := lastStoneWeight(slices.Clone(in.Stones))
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
		InputDisplay:    fmt.Sprintf("stones=%s", testkit.MustJSON(in.Stones)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := lastStoneWeight(slices.Clone(in.Stones))
		return testkit.MustJSON(got), checkStoneWeight(got, want)
	})
}
