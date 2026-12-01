package insertinterval

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneIntervals(in [][]int) [][]int {
	if in == nil {
		return nil
	}
	out := make([][]int, len(in))
	for i, iv := range in {
		out[i] = slices.Clone(iv)
	}
	return out
}

func checkIntervals(got, want [][]int) error {
	if len(got) != len(want) {
		return fmt.Errorf("số lượng khoảng không khớp: nhận %d (%s), kỳ vọng %d (%s)", len(got), testkit.MustJSON(got), len(want), testkit.MustJSON(want))
	}
	for i := range want {
		if len(got[i]) != 2 || got[i][0] != want[i][0] || got[i][1] != want[i][1] {
			return fmt.Errorf("sai tại vị trí %d: nhận %v, kỳ vọng %v", i, got[i], want[i])
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id          string
		name        string
		intervals   [][]int
		newInterval []int
		want        [][]int
	}{
		{
			"sample-1",
			"Ví dụ 1: gộp với khoảng đầu tiên",
			[][]int{{1, 3}, {6, 9}},
			[]int{2, 5},
			[][]int{{1, 5}, {6, 9}},
		},
		{
			"sample-2",
			"Ví dụ 2: gộp liên tiếp nhiều khoảng ở giữa",
			[][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}},
			[]int{4, 8},
			[][]int{{1, 2}, {3, 10}, {12, 16}},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("intervals=%s, newInterval=%s", testkit.MustJSON(tc.intervals), testkit.MustJSON(tc.newInterval)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := insert(cloneIntervals(tc.intervals), slices.Clone(tc.newInterval))
			return testkit.MustJSON(got), checkIntervals(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id          string
		name        string
		kind        string
		intervals   [][]int
		newInterval []int
		want        [][]int
	}{
		{"edge-empty", "Danh sách gốc rỗng", "edge", [][]int{}, []int{5, 7}, [][]int{{5, 7}}},
		{"edge-before-all", "Chèn vào đầu không chồng lấn", "edge", [][]int{{3, 5}, {7, 9}}, []int{0, 1}, [][]int{{0, 1}, {3, 5}, {7, 9}}},
		{"edge-after-all", "Chèn vào cuối không chồng lấn", "edge", [][]int{{1, 2}, {4, 5}}, []int{8, 10}, [][]int{{1, 2}, {4, 5}, {8, 10}}},
		{"edge-cover-all", "Khoảng mới bao trùm toàn bộ danh sách", "edge", [][]int{{2, 3}, {5, 7}, {9, 11}}, []int{1, 15}, [][]int{{1, 15}}},
		{"edge-inside-one", "Khoảng mới nằm gọn trong một khoảng sẵn có", "edge", [][]int{{1, 10}}, []int{3, 6}, [][]int{{1, 10}}},
		{"hidden-touch-bridge", "Khoảng mới chạm biên nối liền hai khoảng kề", "hidden", [][]int{{1, 3}, {6, 9}}, []int{3, 6}, [][]int{{1, 9}}},
		{"hidden-zero-length", "Khoảng mới độ dài bằng 0 nằm tách rời", "hidden", [][]int{{1, 5}}, []int{0, 0}, [][]int{{0, 0}, {1, 5}}},
		{"hidden-zero-touch", "Khoảng mới độ dài bằng 0 chạm biên phải", "hidden", [][]int{{1, 5}}, []int{5, 5}, [][]int{{1, 5}}},
		{"hidden-gap-middle", "Chèn vào khe trống giữa hai khoảng không cần gộp", "hidden", [][]int{{1, 2}, {8, 10}}, []int{4, 6}, [][]int{{1, 2}, {4, 6}, {8, 10}}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("intervals=%s, newInterval=%s", testkit.MustJSON(tc.intervals), testkit.MustJSON(tc.newInterval)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := insert(cloneIntervals(tc.intervals), slices.Clone(tc.newInterval))
			return testkit.MustJSON(got), checkIntervals(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Intervals   [][]int `json:"intervals"`
		NewInterval []int   `json:"new_interval"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Intervals) > 200000 {
		t.Fatalf("số lượng khoảng không được vượt quá 200000, nhận %d", len(in.Intervals))
	}
	if len(in.NewInterval) != 2 || in.NewInterval[0] > in.NewInterval[1] {
		t.Fatalf("new_interval phải có đúng 2 phần tử với start <= end, nhận %v", in.NewInterval)
	}
	for i, iv := range in.Intervals {
		if len(iv) != 2 || iv[0] > iv[1] {
			t.Fatalf("intervals[%d] phải có đúng 2 phần tử với start <= end, nhận %v", i, iv)
		}
		if i > 0 && in.Intervals[i-1][1] >= iv[0] {
			t.Fatalf("intervals phải được sắp xếp tăng dần và không chồng lấn tại vị trí %d", i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := insert(cloneIntervals(in.Intervals), slices.Clone(in.NewInterval))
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
		InputDisplay:    fmt.Sprintf("intervals=%s, newInterval=%s", testkit.MustJSON(in.Intervals), testkit.MustJSON(in.NewInterval)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := insert(cloneIntervals(in.Intervals), slices.Clone(in.NewInterval))
		return testkit.MustJSON(got), checkIntervals(got, want)
	})
}
