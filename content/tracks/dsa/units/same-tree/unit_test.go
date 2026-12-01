package sametree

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
		id   string
		name string
		p    string
		q    string
		want bool
	}{
		{"sample-1", "Ví dụ 1: hai cây giống hệt nhau", "[1,2,3]", "[1,2,3]", true},
		{"sample-2", "Ví dụ 2: khác vị trí nhánh trái/phải", "[1,2]", "[1,null,2]", false},
		{"sample-3", "Ví dụ 3: hoán vị giá trị hai con", "[1,2,1]", "[1,1,2]", false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("p=%s, q=%s", tc.p, tc.q),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isSameTree(mustTree(t, tc.p), mustTree(t, tc.q))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		p    string
		q    string
		want bool
	}{
		{"edge-both-empty", "Cả hai cây đều rỗng", "edge", "[]", "[]", true},
		{"edge-one-empty", "Một cây rỗng, một cây có nút", "edge", "[1]", "[]", false},
		{"edge-single-same", "Hai cây một nút giá trị âm bằng nhau", "edge", "[-5]", "[-5]", true},
		{"hidden-deep-diff", "Chỉ khác một nút lá ở tầng sâu", "hidden", "[1,2,3,4,5,null,6,null,null,7]", "[1,2,3,4,5,null,6,null,null,8]", false},
		{"hidden-skewed-same", "Hai cây lệch phải giống nhau", "hidden", "[1,null,2,null,3,null,4]", "[1,null,2,null,3,null,4]", true},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("p=%s, q=%s", tc.p, tc.q),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isSameTree(mustTree(t, tc.p), mustTree(t, tc.q))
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
		P []*int `json:"p"`
		Q []*int `json:"q"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.P) > 50000 || len(in.Q) > 50000 {
		t.Fatalf("số phần tử level-order không được vượt quá 50000")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := isSameTree(ds.BuildTree(in.P), ds.BuildTree(in.Q))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	pTree := ds.BuildTree(in.P)
	qTree := ds.BuildTree(in.Q)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("p=%s, q=%s", ds.TreeToJSON(pTree), ds.TreeToJSON(qTree)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isSameTree(ds.BuildTree(in.P), ds.BuildTree(in.Q))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
