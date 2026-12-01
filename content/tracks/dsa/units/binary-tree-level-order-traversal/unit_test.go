package binarytreelevelordertraversal

import (
	"fmt"
	"os"
	"slices"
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

func checkLevels(got, want [][]int) error {
	if len(got) != len(want) {
		return fmt.Errorf("số tầng không khớp: nhận %d (%s), kỳ vọng %d (%s)", len(got), testkit.MustJSON(got), len(want), testkit.MustJSON(want))
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			return fmt.Errorf("tầng %d không khớp: nhận %s, kỳ vọng %s", i, testkit.MustJSON(got[i]), testkit.MustJSON(want[i]))
		}
	}
	return nil
}

func formatLevels(v [][]int) string {
	if v == nil {
		return "[]"
	}
	return testkit.MustJSON(v)
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		tree string
		want [][]int
	}{
		{"sample-1", "Ví dụ 1: cây 3 tầng", "[3,9,20,null,null,15,7]", [][]int{{3}, {9, 20}, {15, 7}}},
		{"sample-2", "Ví dụ 2: cây một nút", "[1]", [][]int{{1}}},
		{"sample-3", "Ví dụ 3: cây rỗng", "[]", [][]int{}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: formatLevels(tc.want),
		}, func() (string, error) {
			got := levelOrder(mustTree(t, tc.tree))
			return formatLevels(got), checkLevels(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		tree string
		want [][]int
	}{
		{"edge-left-skewed", "Cây lệch trái mỗi tầng một nút", "edge", "[1,2,null,3,null,4]", [][]int{{1}, {2}, {3}, {4}}},
		{"edge-right-skewed", "Cây lệch phải mỗi tầng một nút", "edge", "[1,null,2,null,3,null,4]", [][]int{{1}, {2}, {3}, {4}}},
		{"hidden-sparse", "Cây thưa giữ đúng thứ tự trái sang phải", "hidden", "[1,2,3,4,null,null,5,null,6,7]", [][]int{{1}, {2, 3}, {4, 5}, {6, 7}}},
		{"hidden-negatives", "Cây chứa số âm và số 0", "hidden", "[-1,-2,-3,0,5,-6,7]", [][]int{{-1}, {-2, -3}, {0, 5, -6, 7}}},
		{"hidden-complete", "Cây nhị phân đầy đủ 4 tầng", "hidden", "[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15]", [][]int{{1}, {2, 3}, {4, 5, 6, 7}, {8, 9, 10, 11, 12, 13, 14, 15}}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: formatLevels(tc.want),
		}, func() (string, error) {
			got := levelOrder(mustTree(t, tc.tree))
			return formatLevels(got), checkLevels(got, tc.want)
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
	if len(in.Root) > 50000 {
		t.Fatalf("số phần tử level-order không được vượt quá 50000, nhận %d", len(in.Root))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := levelOrder(ds.BuildTree(in.Root))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want [][]int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	rootTree := ds.BuildTree(in.Root)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s", ds.TreeToJSON(rootTree)),
		ExpectedDisplay: formatLevels(want),
	}, func() (string, error) {
		got := levelOrder(ds.BuildTree(in.Root))
		return formatLevels(got), checkLevels(got, want)
	})
}
