package pacificatlanticwaterflow

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneHeights(h [][]int) [][]int {
	out := make([][]int, len(h))
	for i := range h {
		out[i] = slices.Clone(h[i])
	}
	return out
}

func checkCells(got, want [][]int) error {
	for i, cell := range got {
		if len(cell) != 2 {
			return fmt.Errorf("phần tử thứ %d không phải cặp tọa độ [r, c]: %v", i, cell)
		}
	}
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("tập tọa độ không khớp (thứ tự [hàng, cột] bên trong từng ô phải chính xác): nhận %s, kỳ vọng %s", testkit.MustJSON(got), testkit.MustJSON(want))
	}
	return nil
}

func TestCheckerRejectsTransposedCell(t *testing.T) {
	if testkit.EqualUnordered([][]int{{0, 4}}, [][]int{{4, 0}}) {
		t.Fatalf("testkit.EqualUnordered phải trả về false khi đảo ngược tọa độ [0, 4] và [4, 0]")
	}
	if err := checkCells([][]int{{0, 4}}, [][]int{{4, 0}}); err == nil {
		t.Fatalf("checkCells phải từ chối tọa độ hoán vị [0, 4] thay vì [4, 0]")
	}
}

func TestSample(t *testing.T) {
	cases := []struct {
		id      string
		name    string
		heights [][]int
		want    [][]int
	}{
		{
			id:   "sample-1",
			name: "Ví dụ 1: hòn đảo 5x5 có sống núi chia nước",
			heights: [][]int{
				{1, 2, 2, 3, 5},
				{3, 2, 3, 4, 4},
				{2, 4, 5, 3, 1},
				{6, 7, 1, 4, 5},
				{5, 1, 1, 2, 4},
			},
			want: [][]int{{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0}},
		},
		{
			id:      "sample-2",
			name:    "Ví dụ 2: lưới 1x1 tiếp giáp cả hai đại dương",
			heights: [][]int{{1}},
			want:    [][]int{{0, 0}},
		},
	}

	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(tc.heights)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := pacificAtlantic(cloneHeights(tc.heights))
			return testkit.MustJSON(got), checkCells(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id      string
		name    string
		kind    string
		heights [][]int
		want    [][]int
	}{
		{
			id:      "edge-single-row",
			name:    "Một hàng duy nhất: mọi ô đều chạm cả hai đại dương",
			kind:    "edge",
			heights: [][]int{{1, 2, 3, 4}},
			want:    [][]int{{0, 0}, {0, 1}, {0, 2}, {0, 3}},
		},
		{
			id:      "edge-single-col",
			name:    "Một cột duy nhất: mọi ô đều chạm cả hai đại dương",
			kind:    "edge",
			heights: [][]int{{4}, {3}, {2}, {1}},
			want:    [][]int{{0, 0}, {1, 0}, {2, 0}, {3, 0}},
		},
		{
			id:   "edge-flat-plateau",
			name: "Cao nguyên phẳng bằng độ cao (kiểm chứng dấu >=)",
			kind: "edge",
			heights: [][]int{
				{5, 5, 5},
				{5, 5, 5},
				{5, 5, 5},
			},
			want: [][]int{
				{0, 0}, {0, 1}, {0, 2},
				{1, 0}, {1, 1}, {1, 2},
				{2, 0}, {2, 1}, {2, 2},
			},
		},
		{
			id:   "hidden-bowl",
			name: "Thung lũng trũng ở tâm bị vành núi cao chặn kín",
			kind: "hidden",
			heights: [][]int{
				{10, 10, 10},
				{10, 1, 10},
				{10, 10, 10},
			},
			want: [][]int{
				{0, 0}, {0, 1}, {0, 2},
				{1, 0}, {1, 2},
				{2, 0}, {2, 1}, {2, 2},
			},
		},
		{
			id:   "hidden-rect-asymmetric",
			name: "Ma trận chữ nhật 2x4 kiểm chứng đúng thứ tự [hàng, cột]",
			kind: "hidden",
			heights: [][]int{
				{1, 2, 3, 4},
				{12, 13, 14, 5},
			},
			want: [][]int{{0, 3}, {1, 0}, {1, 1}, {1, 2}, {1, 3}},
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(tc.heights)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := pacificAtlantic(cloneHeights(tc.heights))
			return testkit.MustJSON(got), checkCells(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Heights [][]int `json:"heights"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Heights) == 0 || len(in.Heights) > 200 || len(in.Heights[0]) == 0 || len(in.Heights[0]) > 200 {
		t.Fatalf("kích thước heights phải nằm trong [1, 200] x [1, 200]")
	}
	cols := len(in.Heights[0])
	for r, row := range in.Heights {
		if len(row) != cols {
			t.Fatalf("hàng %d có độ dài %d khác số cột %d", r, len(row), cols)
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := pacificAtlantic(cloneHeights(in.Heights))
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
		InputDisplay:    fmt.Sprintf("heights=%s", testkit.MustJSON(in.Heights)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := pacificAtlantic(cloneHeights(in.Heights))
		return testkit.MustJSON(got), checkCells(got, want)
	})
}
