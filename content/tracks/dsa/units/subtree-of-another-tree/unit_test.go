package subtreeofanothertree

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

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id      string
		name    string
		root    string
		subRoot string
		want    bool
	}{
		{"sample-1", "Ví dụ 1: cây con khớp tại nhánh trái", "[3,4,5,1,2]", "[4,1,2]", true},
		{"sample-2", "Ví dụ 2: có thêm nút lá dư 0 nên không khớp", "[3,4,5,1,2,null,null,null,null,0]", "[4,1,2]", false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("root=%s, subRoot=%s", tc.root, tc.subRoot),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isSubtree(mustTree(t, tc.root), mustTree(t, tc.subRoot))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id      string
		name    string
		kind    string
		root    string
		subRoot string
		want    bool
	}{
		{"edge-identical", "Hai cây giống hệt nhau hoàn toàn", "edge", "[1,2,3]", "[1,2,3]", true},
		{"edge-single-match", "Hai cây một nút trùng giá trị", "edge", "[7]", "[7]", true},
		{"edge-single-diff", "Hai cây một nút khác giá trị", "edge", "[7]", "[8]", false},
		{"hidden-dup-values", "Trùng giá trị gốc nhưng khớp ở nút con bên dưới", "hidden", "[1,1]", "[1]", true},
		{"hidden-split-nodes", "Các giá trị có mặt nhưng không tạo thành cây con liên kết", "hidden", "[3,4,5,1,null,2]", "[3,1,2]", false},
		{"hidden-right-subtree", "Khớp tại nhánh phải sâu", "hidden", "[1,2,3,4,5,6,7]", "[3,6,7]", true},
		{"hidden-sub-larger", "subRoot lớn hơn root", "hidden", "[4,1,2]", "[3,4,5,1,2]", false},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("root=%s, subRoot=%s", tc.root, tc.subRoot),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isSubtree(mustTree(t, tc.root), mustTree(t, tc.subRoot))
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
		Root    []*int `json:"root"`
		SubRoot []*int `json:"sub_root"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Root) == 0 || len(in.Root) > 10000 {
		t.Fatalf("độ dài mảng root phải nằm trong [1, 10000], nhận %d", len(in.Root))
	}
	if len(in.SubRoot) == 0 || len(in.SubRoot) > 10000 {
		t.Fatalf("độ dài mảng sub_root phải nằm trong [1, 10000], nhận %d", len(in.SubRoot))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := isSubtree(ds.BuildTree(in.Root), ds.BuildTree(in.SubRoot))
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
	subTree := ds.BuildTree(in.SubRoot)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("root=%s, subRoot=%s", ds.TreeToJSON(rootTree), ds.TreeToJSON(subTree)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isSubtree(ds.BuildTree(in.Root), ds.BuildTree(in.SubRoot))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
