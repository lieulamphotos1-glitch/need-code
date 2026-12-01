package invertbinarytree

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

func checkTree(got, want *ds.TreeNode) error {
	if !ds.TreesEqual(got, want) {
		return fmt.Errorf("cây kết quả không khớp: nhận %s, kỳ vọng %s", ds.TreeToJSON(got), ds.TreeToJSON(want))
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		in   string
		want string
	}{
		{"sample-1", "Ví dụ 1: cây đầy đủ 7 nút", "[4,2,7,1,3,6,9]", "[4,7,2,9,6,3,1]"},
		{"sample-2", "Ví dụ 2: cây 3 nút", "[2,1,3]", "[2,3,1]"},
		{"sample-3", "Ví dụ 3: cây rỗng", "[]", "[]"},
	}
	for _, tc := range cases {
		wantTree := mustTree(t, tc.want)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s", tc.in),
			ExpectedDisplay: ds.TreeToJSON(wantTree),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := invertTree(mustTree(t, tc.in))
			return ds.TreeToJSON(got), checkTree(got, wantTree)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		in   string
		want string
	}{
		{"edge-single", "Cây một nút giữ nguyên", "edge", "[1]", "[1]"},
		{"edge-left-only", "Cây lệch trái thành lệch phải", "edge", "[1,2,null,3]", "[1,null,2,null,3]"},
		{"edge-right-only", "Cây lệch phải thành lệch trái", "edge", "[1,null,2,null,3]", "[1,2,null,3]"},
		{"hidden-asymmetric", "Cây bất đối xứng nhiều nhánh khuyết", "hidden", "[1,2,3,4,null,null,5,null,6]", "[1,3,2,5,null,null,4,null,null,6]"},
		{"hidden-negatives", "Cây chứa giá trị âm và 0", "hidden", "[-10,-20,30,null,-5,15,0]", "[-10,30,-20,0,15,-5]"},
	}
	for _, tc := range hidden {
		wantTree := mustTree(t, tc.want)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s", tc.in),
			ExpectedDisplay: ds.TreeToJSON(wantTree),
			RenderHint:      "binary_tree",
		}, func() (string, error) {
			got := invertTree(mustTree(t, tc.in))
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
		Root []*int `json:"root"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Root) > 50000 {
		t.Fatalf("số phần tử level-order không được vượt quá 50000, nhận %d", len(in.Root))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := invertTree(ds.BuildTree(in.Root))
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
	inTree := ds.BuildTree(in.Root)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s", ds.TreeToJSON(inTree)),
		ExpectedDisplay: ds.TreeToJSON(wantTree),
		RenderHint:      "binary_tree",
	}, func() (string, error) {
		got := invertTree(ds.BuildTree(in.Root))
		return ds.TreeToJSON(got), checkTree(got, wantTree)
	})
}
