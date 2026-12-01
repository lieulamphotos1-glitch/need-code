package numberofislands

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func toByteGrid(rows []string) [][]byte {
	out := make([][]byte, len(rows))
	for i, s := range rows {
		out[i] = []byte(s)
	}
	return out
}

func cloneByteGrid(grid [][]byte) [][]byte {
	out := make([][]byte, len(grid))
	for i := range grid {
		out[i] = slices.Clone(grid[i])
	}
	return out
}

func formatByteGrid(grid [][]byte) string {
	strGrid := make([][]string, len(grid))
	for i, row := range grid {
		strGrid[i] = make([]string, len(row))
		for j, b := range row {
			strGrid[i][j] = string(b)
		}
	}
	return testkit.MustJSON(strGrid)
}

func checkCount(got, want int) error {
	if got != want {
		return fmt.Errorf("số hòn đảo không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		rows []string
		want int
	}{
		{
			id:   "sample-1",
			name: "Ví dụ 1: một hòn đảo lớn duy nhất",
			rows: []string{
				"11110",
				"11010",
				"11000",
				"00000",
			},
			want: 1,
		},
		{
			id:   "sample-2",
			name: "Ví dụ 2: ba hòn đảo rời rạc",
			rows: []string{
				"11000",
				"11000",
				"00100",
				"00011",
			},
			want: 3,
		},
	}
	for _, tc := range cases {
		grid := toByteGrid(tc.rows)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("grid=%s", formatByteGrid(grid)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := numIslands(cloneByteGrid(grid))
			return fmt.Sprintf("%d", got), checkCount(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		rows []string
		want int
	}{
		{
			id:   "edge-all-water",
			name: "Toàn bộ là nước",
			kind: "edge",
			rows: []string{"000", "000", "000"},
			want: 0,
		},
		{
			id:   "edge-all-land",
			name: "Toàn bộ là đất liền",
			kind: "edge",
			rows: []string{"111", "111", "111"},
			want: 1,
		},
		{
			id:   "edge-single-land",
			name: "Lưới 1x1 là đất liền",
			kind: "edge",
			rows: []string{"1"},
			want: 1,
		},
		{
			id:   "edge-single-water",
			name: "Lưới 1x1 là nước",
			kind: "edge",
			rows: []string{"0"},
			want: 0,
		},
		{
			id:   "hidden-checkerboard",
			name: "Bàn cờ chéo không nối thành một đảo",
			kind: "hidden",
			rows: []string{"101", "010", "101"},
			want: 5,
		},
		{
			id:   "hidden-u-shape",
			name: "Đảo chữ U ôm lấy một đảo nhỏ bên trong",
			kind: "hidden",
			rows: []string{
				"11111",
				"10001",
				"10101",
				"10001",
				"11011",
			},
			want: 2,
		},
	}

	for _, tc := range hidden {
		grid := toByteGrid(tc.rows)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("grid=%s", formatByteGrid(grid)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := numIslands(cloneByteGrid(grid))
			return fmt.Sprintf("%d", got), checkCount(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Grid [][]string `json:"grid"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Grid) == 0 || len(in.Grid) > 300 || len(in.Grid[0]) == 0 || len(in.Grid[0]) > 300 {
		t.Fatalf("kích thước grid phải nằm trong [1, 300] x [1, 300]")
	}
	cols := len(in.Grid[0])
	byteGrid := make([][]byte, len(in.Grid))
	for r, row := range in.Grid {
		if len(row) != cols {
			t.Fatalf("hàng %d có độ dài %d khác số cột %d", r, len(row), cols)
		}
		byteGrid[r] = make([]byte, cols)
		for c, cell := range row {
			if cell != "0" && cell != "1" {
				t.Fatalf("ô (%d, %d) chỉ được nhận \"0\" hoặc \"1\", nhận %q", r, c, cell)
			}
			byteGrid[r][c] = cell[0]
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := numIslands(cloneByteGrid(byteGrid))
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
		InputDisplay:    fmt.Sprintf("grid=%s", formatByteGrid(byteGrid)),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := numIslands(cloneByteGrid(byteGrid))
		return fmt.Sprintf("%d", got), checkCount(got, want)
	})
}
