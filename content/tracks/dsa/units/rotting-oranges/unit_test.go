package rottingoranges

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func cloneGrid(g [][]int) [][]int {
	out := make([][]int, len(g))
	for i := range g {
		out[i] = slices.Clone(g[i])
	}
	return out
}

func checkMinutes(got, want int) error {
	if got != want {
		return fmt.Errorf("số phút không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		grid [][]int
		want int
	}{
		{
			id:   "sample-1",
			name: "Ví dụ 1: toàn bộ cam hỏng sau 4 phút",
			grid: [][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}},
			want: 4,
		},
		{
			id:   "sample-2",
			name: "Ví dụ 2: có cam tươi bị cô lập không thể hỏng",
			grid: [][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}},
			want: -1,
		},
		{
			id:   "sample-3",
			name: "Ví dụ 3: không có cam tươi ngay từ đầu",
			grid: [][]int{{0, 2}},
			want: 0,
		},
	}

	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("grid=%s", testkit.MustJSON(tc.grid)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := orangesRotting(cloneGrid(tc.grid))
			return fmt.Sprintf("%d", got), checkMinutes(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		grid [][]int
		want int
	}{
		{
			id:   "edge-all-empty",
			name: "Lưới toàn ô trống trả về 0",
			kind: "edge",
			grid: [][]int{{0, 0}, {0, 0}},
			want: 0,
		},
		{
			id:   "edge-only-fresh",
			name: "Chỉ có cam tươi không có nguồn hỏng",
			kind: "edge",
			grid: [][]int{{1}},
			want: -1,
		},
		{
			id:   "edge-only-rotten",
			name: "Chỉ có cam hỏng sẵn trả về 0",
			kind: "edge",
			grid: [][]int{{2, 2}},
			want: 0,
		},
		{
			id:   "hidden-multi-source-3x4",
			name: "BFS đa nguồn gặp nhau ở giữa lưới 3x4",
			kind: "hidden",
			grid: [][]int{{2, 1, 1, 1}, {0, 0, 1, 0}, {1, 1, 1, 2}},
			want: 3,
		},
		{
			id:   "hidden-two-corners",
			name: "Hai nguồn ở hai góc đối diện rút ngắn thời gian xuống 2 phút",
			kind: "hidden",
			grid: [][]int{{2, 1, 1}, {1, 1, 1}, {1, 1, 2}},
			want: 2,
		},
		{
			id:   "hidden-disconnected-fresh",
			name: "Hai vùng tách biệt nhưng một vùng không có cam hỏng",
			kind: "hidden",
			grid: [][]int{{2, 1, 0, 1}, {1, 0, 0, 1}},
			want: -1,
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("grid=%s", testkit.MustJSON(tc.grid)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := orangesRotting(cloneGrid(tc.grid))
			return fmt.Sprintf("%d", got), checkMinutes(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Grid [][]int `json:"grid"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Grid) == 0 || len(in.Grid) > 300 || len(in.Grid[0]) == 0 || len(in.Grid[0]) > 300 {
		t.Fatalf("kích thước grid phải nằm trong [1, 300] x [1, 300]")
	}
	cols := len(in.Grid[0])
	for r, row := range in.Grid {
		if len(row) != cols {
			t.Fatalf("hàng %d có độ dài %d khác số cột %d", r, len(row), cols)
		}
		for c, v := range row {
			if v < 0 || v > 2 {
				t.Fatalf("giá trị ô (%d, %d) phải thuộc {0, 1, 2}, nhận %d", r, c, v)
			}
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := orangesRotting(cloneGrid(in.Grid))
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
		InputDisplay:    fmt.Sprintf("grid=%s", testkit.MustJSON(in.Grid)),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := orangesRotting(cloneGrid(in.Grid))
		return fmt.Sprintf("%d", got), checkMinutes(got, want)
	})
}
