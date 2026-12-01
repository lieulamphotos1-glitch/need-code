package constructbinarytreefrompreorderinorder

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func mustTree(t *testing.T, raw string) *ds.TreeNode {
	t.Helper()
	root, err := ds.BuildTreeJSON(raw)
	if err != nil {
		t.Fatalf("dữ liệu cây test lỗi %q: %v", raw, err)
	}
	return root
}

func checkTree(got, want *ds.TreeNode) error {
	if !ds.TreesEqual(got, want) {
		return fmt.Errorf("cây kết quả không khớp: nhận %s, kỳ vọng %s", ds.TreeToJSON(got), ds.TreeToJSON(want))
	}
	return nil
}

func traversalsIterative(root *ds.TreeNode) ([]int, []int) {
	if root == nil {
		return nil, nil
	}
	var pre, in []int
	// Preorder lap
	pStack := []*ds.TreeNode{root}
	for len(pStack) > 0 {
		cur := pStack[len(pStack)-1]
		pStack = pStack[:len(pStack)-1]
		pre = append(pre, cur.Val)
		if cur.Right != nil {
			pStack = append(pStack, cur.Right)
		}
		if cur.Left != nil {
			pStack = append(pStack, cur.Left)
		}
	}
	// Inorder lap
	var iStack []*ds.TreeNode
	cur := root
	for cur != nil || len(iStack) > 0 {
		for cur != nil {
			iStack = append(iStack, cur)
			cur = cur.Left
		}
		cur = iStack[len(iStack)-1]
		iStack = iStack[:len(iStack)-1]
		in = append(in, cur.Val)
		cur = cur.Right
	}
	return pre, in
}

func TestSample(t *testing.T) {
	cases := []struct {
		id       string
		name     string
		preorder []int
		inorder  []int
		want     string
	}{
		{"sample-1", "Ví dụ 1: cây 5 nút", []int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7}, "[3,9,20,null,null,15,7]"},
		{"sample-2", "Ví dụ 2: cây một nút", []int{-1}, []int{-1}, "[-1]"},
	}
	for _, tc := range cases {
		wantTree := mustTree(t, tc.want)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("preorder=%s, inorder=%s", testkit.MustJSON(tc.preorder), testkit.MustJSON(tc.inorder)),
			ExpectedDisplay: ds.TreeToJSON(wantTree),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := buildTree(slices.Clone(tc.preorder), slices.Clone(tc.inorder))
			return ds.TreeToJSON(got), checkTree(got, wantTree)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id       string
		name     string
		kind     string
		preorder []int
		inorder  []int
		want     string
	}{
		{"edge-left-skewed", "Cây lệch trái hoàn toàn 4 nút", "edge", []int{4, 3, 2, 1}, []int{1, 2, 3, 4}, "[4,3,null,2,null,1]"},
		{"edge-right-skewed", "Cây lệch phải hoàn toàn 4 nút", "edge", []int{1, 2, 3, 4}, []int{1, 2, 3, 4}, "[1,null,2,null,3,null,4]"},
		{"edge-two-left", "Hai nút lệch trái", "edge", []int{2, 1}, []int{1, 2}, "[2,1]"},
		{"edge-two-right", "Hai nút lệch phải", "edge", []int{1, 2}, []int{1, 2}, "[1,null,2]"},
		{"hidden-full-balanced", "Cây nhị phân đầy đủ 7 nút", "hidden", []int{1, 2, 4, 5, 3, 6, 7}, []int{4, 2, 5, 1, 6, 3, 7}, "[1,2,3,4,5,6,7]"},
		{"hidden-asymmetric", "Cây bất đối xứng nhiều tầng", "hidden", []int{10, 5, 2, 7, 6, 15, 20}, []int{2, 5, 6, 7, 10, 15, 20}, "[10,5,15,2,7,null,20,null,null,6]"},
	}
	for _, tc := range hidden {
		wantTree := mustTree(t, tc.want)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("preorder=%s, inorder=%s", testkit.MustJSON(tc.preorder), testkit.MustJSON(tc.inorder)),
			ExpectedDisplay: ds.TreeToJSON(wantTree),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := buildTree(slices.Clone(tc.preorder), slices.Clone(tc.inorder))
			return ds.TreeToJSON(got), checkTree(got, wantTree)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Preorder []int `json:"preorder"`
		Inorder  []int `json:"inorder"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Preorder) == 0 || len(in.Preorder) > 50000 {
		t.Fatalf("độ dài preorder phải nằm trong [1, 50000], nhận %d", len(in.Preorder))
	}
	if len(in.Preorder) != len(in.Inorder) {
		t.Fatalf("độ dài preorder (%d) và inorder (%d) phải bằng nhau", len(in.Preorder), len(in.Inorder))
	}
	seen := make(map[int]bool, len(in.Preorder))
	for _, v := range in.Preorder {
		if seen[v] {
			t.Fatalf("giá trị trong preorder phải phân biệt, bị trùng %d", v)
		}
		seen[v] = true
	}
	inSeen := make(map[int]bool, len(in.Inorder))
	for _, v := range in.Inorder {
		if !seen[v] || inSeen[v] {
			t.Fatalf("inorder phải là một hoán vị hợp lệ của preorder (lỗi tại giá trị %d)", v)
		}
		inSeen[v] = true
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := buildTree(slices.Clone(in.Preorder), slices.Clone(in.Inorder))
		pre, ino := traversalsIterative(ans)
		if !slices.Equal(pre, in.Preorder) || !slices.Equal(ino, in.Inorder) {
			t.Fatalf("cặp preorder và inorder không tương ứng với một cây nhị phân hợp lệ")
		}
		if err := testkit.WriteCustomExpected(ds.TreeToSlice(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var wantSlice []*int
	if err := testkit.ReadCustomExpected(&wantSlice); err != nil {
		t.Fatal(err)
	}
	wantTree := ds.BuildTree(wantSlice)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("preorder=%s, inorder=%s", testkit.MustJSON(in.Preorder), testkit.MustJSON(in.Inorder)),
		ExpectedDisplay: ds.TreeToJSON(wantTree),
		RenderHint:      "binary_tree",
	}, func() (string, error) {
		got := buildTree(slices.Clone(in.Preorder), slices.Clone(in.Inorder))
		return ds.TreeToJSON(got), checkTree(got, wantTree)
	})
}
