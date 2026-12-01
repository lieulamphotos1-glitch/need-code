package mergeintervals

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
		id        string
		name      string
		intervals [][]int
		want      [][]int
	}{
		{
			"sample-1",
			"Ví dụ 1: gộp cặp chồng lấn đầu tiên",
			[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
			[][]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			"sample-2",
			"Ví dụ 2: hai khoảng chạm biên gộp thành một",
			[][]int{{1, 4}, {4, 5}},
			[][]int{{1, 5}},
		},
		{
			"sample-3",
			"Ví dụ 3: đầu vào chưa sắp xếp",
			[][]int{{1, 4}, {0, 4}},
			[][]int{{0, 4}},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := merge(cloneIntervals(tc.intervals))
			return testkit.MustJSON(got), checkIntervals(got, tc.want)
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
		want      [][]int
	}{
		{"edge-single", "Một khoảng duy nhất", "edge", [][]int{{5, 10}}, [][]int{{5, 10}}},
		{"edge-nested", "Khoảng ngắn nằm lọt bên trong khoảng dài", "edge", [][]int{{1, 10}, {2, 5}, {3, 7}}, [][]int{{1, 10}}},
		{"edge-identical", "Nhiều khoảng hoàn toàn trùng nhau", "edge", [][]int{{2, 4}, {2, 4}, {2, 4}}, [][]int{{2, 4}}},
		{"edge-zero-len", "Khoảng độ dài bằng 0 trùng điểm biên", "edge", [][]int{{1, 4}, {0, 0}, {4, 4}}, [][]int{{0, 0}, {1, 4}}},
		{"hidden-bridge-unsorted", "Chuỗi bắc cầu chưa sắp xếp gộp thành một khoảng", "hidden", [][]int{{6, 8}, {1, 3}, {3, 6}, {8, 10}}, [][]int{{1, 10}}},
		{"hidden-all-disjoint", "Tất cả các khoảng rời nhau theo thứ tự đảo ngược", "hidden", [][]int{{10, 12}, {5, 7}, {1, 2}}, [][]int{{1, 2}, {5, 7}, {10, 12}}},
		{"hidden-same-start-diff-end", "Nhiều khoảng cùng start khác end", "hidden", [][]int{{2, 3}, {2, 10}, {2, 5}, {11, 12}}, [][]int{{2, 10}, {11, 12}}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := merge(cloneIntervals(tc.intervals))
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
		Intervals [][]int `json:"intervals"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Intervals) < 1 || len(in.Intervals) > 200000 {
		t.Fatalf("số lượng khoảng phải nằm trong [1, 200000], nhận %d", len(in.Intervals))
	}
	for i, iv := range in.Intervals {
		if len(iv) != 2 || iv[0] > iv[1] {
			t.Fatalf("intervals[%d] phải có đúng 2 phần tử với start <= end, nhận %v", i, iv)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := merge(cloneIntervals(in.Intervals))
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
		InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(in.Intervals)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := merge(cloneIntervals(in.Intervals))
		return testkit.MustJSON(got), checkIntervals(got, want)
	})
}
