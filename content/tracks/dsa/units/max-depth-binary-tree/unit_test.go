package maxdepthbinarytree

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkDepth(got, want int) error {
	if got != want {
		return fmt.Errorf("chiều sâu không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func mustTree(t *testing.T, raw string) *ds.TreeNode {
	t.Helper()
	root, err := ds.BuildTreeJSON(raw)
	if err != nil {
		t.Fatalf("dữ liệu cây test lỗi %q: %v", raw, err)
	}
	return root
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		tree string
		want int
	}{
		{"sample-1", "Ví dụ 1: cây 3 tầng", "[3,9,20,null,null,15,7]", 3},
		{"sample-2", "Ví dụ 2: cây lệch phải 2 nút", "[1,null,2]", 2},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			root := mustTree(t, tc.tree)
			got := maxDepth(root)
			return testkit.MustJSON(got), checkDepth(got, tc.want)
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
		want int
	}{
		{"edge-empty", "Cây rỗng trả về 0", "edge", "[]", 0},
		{"edge-single", "Cây chỉ có một nút gốc", "edge", "[42]", 1},
		{"edge-left-skewed", "Cây lệch trái hoàn toàn 5 nút", "edge", "[1,2,null,3,null,4,null,5]", 5},
		{"edge-right-skewed", "Cây lệch phải hoàn toàn 4 nút", "edge", "[1,null,2,null,3,null,4]", 4},
		{"hidden-complete", "Cây nhị phân đầy đủ 7 nút", "hidden", "[1,2,3,4,5,6,7]", 3},
		{"hidden-deep-branch", "Nhánh phải sâu hơn nhánh trái nhiều tầng", "hidden", "[1,2,3,4,null,null,5,null,null,6,null,7]", 5},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s", tc.tree),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			root := mustTree(t, tc.tree)
			got := maxDepth(root)
			return testkit.MustJSON(got), checkDepth(got, tc.want)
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
		ans := maxDepth(ds.BuildTree(in.Root))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	root := ds.BuildTree(in.Root)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s", ds.TreeToJSON(root)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := maxDepth(ds.BuildTree(in.Root))
		return testkit.MustJSON(got), checkDepth(got, want)
	})
}
