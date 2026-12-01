package kthsmallestelementinbst

import (
	"fmt"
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

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func validateAndCountBST(node, minNode, maxNode *ds.TreeNode) (int, bool) {
	if node == nil {
		return 0, true
	}
	if minNode != nil && node.Val <= minNode.Val {
		return 0, false
	}
	if maxNode != nil && node.Val >= maxNode.Val {
		return 0, false
	}
	lc, okL := validateAndCountBST(node.Left, minNode, node)
	if !okL {
		return 0, false
	}
	rc, okR := validateAndCountBST(node.Right, node, maxNode)
	if !okR {
		return 0, false
	}
	return 1 + lc + rc, true
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		tree string
		k    int
		want int
	}{
		{"sample-1", "Ví dụ 1: k = 1 tìm nút nhỏ nhất", "[3,1,4,null,2]", 1, 1},
		{"sample-2", "Ví dụ 2: k = 3 ở giữa cây BST", "[5,3,6,2,4,null,null,1]", 3, 3},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s, k=%d", tc.tree, tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := kthSmallest(mustTree(t, tc.tree), tc.k)
			return testkit.MustJSON(got), checkInt(got, tc.want)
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
		k    int
		want int
	}{
		{"edge-single", "Cây một nút với k = 1", "edge", "[7]", 1, 7},
		{"edge-k-equals-n", "k bằng tổng số nút (lớn nhất cây)", "edge", "[5,3,6,2,4,null,null,1]", 6, 6},
		{"edge-right-skewed", "BST lệch phải hoàn toàn", "edge", "[1,null,2,null,3,null,4,null,5]", 4, 4},
		{"edge-left-skewed", "BST lệch trái hoàn toàn", "edge", "[5,4,null,3,null,2,null,1]", 2, 2},
		{"hidden-negatives", "BST có số âm và 0", "hidden", "[0,-5,5,-10,-2,2,10]", 3, -2},
		{"hidden-balanced-15", "BST đầy đủ 15 nút, k = 11", "hidden", "[8,4,12,2,6,10,14,1,3,5,7,9,11,13,15]", 11, 11},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s, k=%d", tc.tree, tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := kthSmallest(mustTree(t, tc.tree), tc.k)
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
		Root []*int `json:"root"`
		K    int    `json:"k"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Root) == 0 || len(in.Root) > 50000 {
		t.Fatalf("độ dài mảng root phải nằm trong [1, 50000], nhận %d", len(in.Root))
	}
	root := ds.BuildTree(in.Root)
	count, ok := validateAndCountBST(root, nil, nil)
	if !ok || count == 0 {
		t.Fatalf("cây đầu vào phải là một BST hợp lệ và không rỗng")
	}
	if in.K < 1 || in.K > count {
		t.Fatalf("k phải nằm trong [1, %d], nhận %d", count, in.K)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := kthSmallest(ds.BuildTree(in.Root), in.K)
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
		InputDisplay:    fmt.Sprintf("root=%s, k=%d", ds.TreeToJSON(root), in.K),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := kthSmallest(ds.BuildTree(in.Root), in.K)
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
