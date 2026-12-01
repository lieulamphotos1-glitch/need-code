package validatebinarysearchtree

import (
	"fmt"
	"math"
	"os"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func mustTree(t *testing.T, raw string) *ds.TreeNode {
	t.Helper()
	root, err := ds.BuildTreeJSON(raw)
	if err != nil {
		t.Fatalf("dữ liệu cây test lỗi %q: %v", raw, err)
	}
	return root
}

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		tree string
		want bool
	}{
		{"sample-1", "Ví dụ 1: BST 3 nút hợp lệ", "[2,1,3]", true},
		{"sample-2", "Ví dụ 2: con phải nhỏ hơn gốc", "[5,1,4,null,null,3,6]", false},
		{"sample-3", "Ví dụ 3: vi phạm cận sâu ở nhánh phải", "[5,4,6,null,null,3,7]", false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isValidBST(mustTree(t, tc.tree))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	min32 := fmt.Sprintf("[%d]", math.MinInt32)
	max32 := fmt.Sprintf("[%d]", math.MaxInt32)
	minMax32 := fmt.Sprintf("[0,%d,%d]", math.MinInt32, math.MaxInt32)
	min32Dup := fmt.Sprintf("[%d,%d]", math.MinInt32, math.MinInt32)
	max32Dup := fmt.Sprintf("[%d,null,%d]", math.MaxInt32, math.MaxInt32)

	hidden := []struct {
		id   string
		name string
		kind string
		tree string
		want bool
	}{
		{"edge-single-min32", "Một nút mang giá trị math.MinInt32", "edge", min32, true},
		{"edge-single-max32", "Một nút mang giá trị math.MaxInt32", "edge", max32, true},
		{"edge-min32-max32-valid", "Cây hợp lệ chứa đồng thời MinInt32 và MaxInt32", "edge", minMax32, true},
		{"edge-min32-dup", "Trùng giá trị math.MinInt32 ở nhánh trái", "edge", min32Dup, false},
		{"edge-max32-dup", "Trùng giá trị math.MaxInt32 ở nhánh phải", "edge", max32Dup, false},
		{"edge-equal-values", "Các nút bằng nhau vi phạm tính tăng chặt", "edge", "[2,2,2]", false},
		{"hidden-deep-left-violation", "Vi phạm cận trên sâu bên trong cây con trái", "hidden", "[10,5,15,2,12,null,20]", false},
		{"hidden-valid-balanced", "BST cân bằng nhiều tầng hợp lệ", "hidden", "[8,4,12,2,6,10,14,1,3,5,7]", true},
		{"hidden-valid-skewed", "BST lệch trái giảm dần chặt hợp lệ", "hidden", "[10,8,null,5,null,1]", true},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isValidBST(mustTree(t, tc.tree))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Root []*int `json:"root"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Root) == 0 || len(in.Root) > 50000 {
		t.Fatalf("độ dài mảng root phải nằm trong [1, 50000], nhận %d", len(in.Root))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := isValidBST(ds.BuildTree(in.Root))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	rootTree := ds.BuildTree(in.Root)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s", ds.TreeToJSON(rootTree)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isValidBST(ds.BuildTree(in.Root))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
