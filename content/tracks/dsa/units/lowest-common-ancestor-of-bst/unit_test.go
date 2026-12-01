package lowestcommonancestorofbst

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

func checkLCA(got, want *ds.TreeNode) error {
	if got == nil {
		return fmt.Errorf("nhận nil, kỳ vọng nút có giá trị %d", want.Val)
	}
	if got != want {
		if got.Val == want.Val {
			return fmt.Errorf("nhận nút có giá trị %d nhưng không phải con trỏ nút gốc trong cây", got.Val)
		}
		return fmt.Errorf("tổ tiên chung không khớp: nhận nút giá trị %d, kỳ vọng nút giá trị %d", got.Val, want.Val)
	}
	return nil
}

func isValidUniqueBST(node, minNode, maxNode *ds.TreeNode) bool {
	if node == nil {
		return true
	}
	if minNode != nil && node.Val <= minNode.Val {
		return false
	}
	if maxNode != nil && node.Val >= maxNode.Val {
		return false
	}
	return isValidUniqueBST(node.Left, minNode, node) && isValidUniqueBST(node.Right, node, maxNode)
}

func TestSample(t *testing.T) {
	cases := []struct {
		id      string
		name    string
		tree    string
		pVal    int
		qVal    int
		wantVal int
	}{
		{"sample-1", "Ví dụ 1: p và q nằm hai phía của gốc 6", "[6,2,8,0,4,7,9,null,null,3,5]", 2, 8, 6},
		{"sample-2", "Ví dụ 2: p là tổ tiên trực tiếp của q", "[6,2,8,0,4,7,9,null,null,3,5]", 2, 4, 2},
		{"sample-3", "Ví dụ 3: cây 2 nút, gốc là LCA", "[2,1]", 2, 1, 2},
	}
	for _, tc := range cases {
		root := mustTree(t, tc.tree)
		pNode := ds.FindNode(root, tc.pVal)
		qNode := ds.FindNode(root, tc.qVal)
		wantNode := ds.FindNode(root, tc.wantVal)
		if pNode == nil || qNode == nil || wantNode == nil {
			t.Fatalf("không tìm thấy nút test trong %s", tc.id)
		}
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s, p=%d, q=%d", tc.tree, tc.pVal, tc.qVal),
			ExpectedDisplay: ds.TreeToJSON(wantNode),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := lowestCommonAncestor(root, pNode, qNode)
			return ds.TreeToJSON(got), checkLCA(got, wantNode)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id      string
		name    string
		kind    string
		tree    string
		pVal    int
		qVal    int
		wantVal int
	}{
		{"edge-p-gt-q", "Thứ tự p lớn hơn q ở tầng sâu", "edge", "[6,2,8,0,4,7,9,null,null,3,5]", 5, 3, 4},
		{"edge-right-subtree", "Cả hai nút nằm sâu bên nhánh phải", "edge", "[6,2,8,0,4,7,9,null,null,3,5]", 7, 9, 8},
		{"edge-negatives", "BST chứa giá trị âm", "edge", "[0,-10,10,-20,-5,5,20]", -20, -5, -10},
		{"hidden-skewed", "BST lệch trái hoàn toàn", "hidden", "[5,4,null,3,null,2,null,1]", 1, 3, 3},
		{"hidden-left-deep-split", "Điểm rẽ nhánh tại nút trung gian 2", "hidden", "[6,2,8,0,4,7,9,null,null,3,5]", 0, 5, 2},
	}
	for _, tc := range hidden {
		root := mustTree(t, tc.tree)
		pNode := ds.FindNode(root, tc.pVal)
		qNode := ds.FindNode(root, tc.qVal)
		wantNode := ds.FindNode(root, tc.wantVal)
		if pNode == nil || qNode == nil || wantNode == nil {
			t.Fatalf("không tìm thấy nút test trong %s", tc.id)
		}
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s, p=%d, q=%d", tc.tree, tc.pVal, tc.qVal),
			ExpectedDisplay: ds.TreeToJSON(wantNode),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := lowestCommonAncestor(root, pNode, qNode)
			return ds.TreeToJSON(got), checkLCA(got, wantNode)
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
		P    int    `json:"p"`
		Q    int    `json:"q"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Root) < 2 || len(in.Root) > 50000 {
		t.Fatalf("độ dài mảng root phải nằm trong [2, 50000], nhận %d", len(in.Root))
	}
	if in.P == in.Q {
		t.Fatalf("p và q phải là hai nút khác nhau (nhận cùng giá trị %d)", in.P)
	}
	root := ds.BuildTree(in.Root)
	if root == nil || !isValidUniqueBST(root, nil, nil) {
		t.Fatalf("cây đầu vào phải là một BST hợp lệ với các giá trị phân biệt")
	}
	pNode := ds.FindNode(root, in.P)
	qNode := ds.FindNode(root, in.Q)
	if pNode == nil || qNode == nil {
		t.Fatalf("cả p=%d và q=%d đều phải tồn tại trong cây BST", in.P, in.Q)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := lowestCommonAncestor(root, pNode, qNode)
		if ans == nil {
			t.Fatalf("không tìm thấy LCA cho p=%d, q=%d", in.P, in.Q)
		}
		if err := testkit.WriteCustomExpected(ans.Val); err != nil {
			t.Fatal(err)
		}
		return
	}
	var wantVal int
	if err := testkit.ReadCustomExpected(&wantVal); err != nil {
		t.Fatal(err)
	}
	wantNode := ds.FindNode(root, wantVal)
	if wantNode == nil {
		t.Fatalf("không tìm thấy nút kỳ vọng %d trong cây", wantVal)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s, p=%d, q=%d", ds.TreeToJSON(root), in.P, in.Q),
		ExpectedDisplay: ds.TreeToJSON(wantNode),
		RenderHint:      "binary_tree",
	}, func() (string, error) {
		got := lowestCommonAncestor(root, pNode, qNode)
		return ds.TreeToJSON(got), checkLCA(got, wantNode)
	})
}
