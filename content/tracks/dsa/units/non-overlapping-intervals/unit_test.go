package nonoverlappingintervals

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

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

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id        string
		name      string
		intervals [][]int
		want      int
	}{
		{"sample-1", "Ví dụ 1: xóa 1 khoảng để hết chồng lấn", [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}, 1},
		{"sample-2", "Ví dụ 2: ba khoảng trùng hệt nhau", [][]int{{1, 2}, {1, 2}, {1, 2}}, 2},
		{"sample-3", "Ví dụ 3: hai khoảng chạm biên không cần xóa", [][]int{{1, 2}, {2, 3}}, 0},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := eraseOverlapIntervals(cloneIntervals(tc.intervals))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id        string
		name      string
		kind      string
		intervals [][]int
		want      int
	}{
		{"edge-single", "Một khoảng duy nhất", "edge", [][]int{{1, 5}}, 0},
		{"edge-long-cover", "Một khoảng rất dài bao trùm nhiều khoảng ngắn", "edge", [][]int{{1, 100}, {1, 11}, {11, 22}, {2, 12}}, 2},
		{"edge-negative", "Tọa độ âm có xen kẽ chồng lấn", "edge", [][]int{{-52, 31}, {-73, -26}, {82, 97}, {-65, -11}, {-62, -49}, {95, 99}, {58, 95}, {-31, 49}, {66, 98}, {-63, 2}, {30, 47}, {-40, -26}}, 7},
		{"hidden-greedy-trap", "Bẫy tham lam theo start: giữ [1,10] sẽ sai", "hidden", [][]int{{1, 10}, {2, 3}, {4, 5}, {6, 7}}, 1},
		{"hidden-chain-overlap", "Chuỗi giao nhau bậc thang", "hidden", [][]int{{0, 2}, {1, 3}, {2, 4}, {3, 5}, {4, 6}}, 2},
		{"hidden-disjoint-unsorted", "Các khoảng rời nhau chưa sắp xếp", "hidden", [][]int{{10, 12}, {1, 3}, {5, 7}, {3, 5}}, 0},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := eraseOverlapIntervals(cloneIntervals(tc.intervals))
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
		Intervals [][]int `json:"intervals"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Intervals) < 1 || len(in.Intervals) > 200000 {
		t.Fatalf("số lượng khoảng phải nằm trong [1, 200000], nhận %d", len(in.Intervals))
	}
	for i, iv := range in.Intervals {
		if len(iv) != 2 || iv[0] >= iv[1] {
			t.Fatalf("intervals[%d] phải có đúng 2 phần tử với start < end, nhận %v", i, iv)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := eraseOverlapIntervals(cloneIntervals(in.Intervals))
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
		InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(in.Intervals)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := eraseOverlapIntervals(cloneIntervals(in.Intervals))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
