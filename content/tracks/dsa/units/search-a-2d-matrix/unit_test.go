package searcha2dmatrix

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneMatrix(m [][]int) [][]int {
	cp := make([][]int, len(m))
	for i := range m {
		cp[i] = slices.Clone(m[i])
	}
	return cp
}

func runMatrixCase(t *testing.T, id, name, kind string, matrix [][]int, target int, want bool) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("matrix=%s, target=%d", testkit.MustJSON(matrix), target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := searchMatrix(cloneMatrix(matrix), target)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	base := [][]int{
		{1, 3, 5, 7},
		{10, 11, 16, 20},
		{23, 30, 34, 60},
	}
	runMatrixCase(t, "sample-1", "Ví dụ 1: tìm thấy target trong ma trận", "sample", base, 3, true)
	runMatrixCase(t, "sample-2", "Ví dụ 2: target không tồn tại", "sample", base, 13, false)
}

func TestAll(t *testing.T) {
	TestSample(t)

	base := [][]int{
		{1, 3, 5, 7},
		{10, 11, 16, 20},
		{23, 30, 34, 60},
	}
	runMatrixCase(t, "edge-empty", "Ma trận rỗng", "edge", [][]int{}, 1, false)
	runMatrixCase(t, "edge-1x1-hit", "Ma trận 1x1 khớp target", "edge", [][]int{{5}}, 5, true)
	runMatrixCase(t, "edge-1x1-miss", "Ma trận 1x1 không khớp", "edge", [][]int{{5}}, 4, false)
	runMatrixCase(t, "edge-single-row", "Ma trận một hàng nhiều cột", "edge", [][]int{{1, 4, 7, 11, 15}}, 11, true)
	runMatrixCase(t, "edge-single-col", "Ma trận nhiều hàng một cột", "edge", [][]int{{1}, {4}, {7}, {11}}, 7, true)
	runMatrixCase(t, "edge-first-cell", "Target ở góc trên trái (0, 0)", "edge", base, 1, true)
	runMatrixCase(t, "edge-last-cell", "Target ở góc dưới phải (m-1, n-1)", "edge", base, 60, true)
	runMatrixCase(t, "hidden-row-gap", "Target nằm giữa cuối hàng trên và đầu hàng dưới", "hidden", base, 8, false)
	runMatrixCase(t, "hidden-out-of-range", "Target lớn hơn mọi phần tử", "hidden", base, 100, false)
	runMatrixCase(t, "hidden-neg", "Ma trận chứa số âm và dương", "hidden", [][]int{{-10, -8, -3}, {-1, 0, 2}, {5, 9, 12}}, -3, true)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Matrix [][]int `json:"matrix"`
		Target int     `json:"target"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Matrix) > 1000 {
		t.Fatalf("số hàng không được vượt quá 1000, nhận %d", len(in.Matrix))
	}
	if len(in.Matrix) > 0 {
		cols := len(in.Matrix[0])
		if cols > 1000 {
			t.Fatalf("số cột không được vượt quá 1000, nhận %d", cols)
		}
		hasPrev := false
		prev := 0
		for r, row := range in.Matrix {
			if len(row) != cols {
				t.Fatalf("mọi hàng trong ma trận phải có cùng số cột %d (hàng %d có %d cột)", cols, r, len(row))
			}
			for c, v := range row {
				if hasPrev && v < prev {
					t.Fatalf("ma trận phải tăng không giảm theo thứ tự từng hàng (lỗi tại [%d][%d])", r, c)
				}
				prev = v
				hasPrev = true
			}
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(searchMatrix(cloneMatrix(in.Matrix), in.Target)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runMatrixCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Matrix, in.Target, want)
}
