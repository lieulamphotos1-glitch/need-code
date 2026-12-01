package numberofconnectedcomponents

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneEdges(edges [][]int) [][]int {
	out := make([][]int, len(edges))
	for i := range edges {
		out[i] = slices.Clone(edges[i])
	}
	return out
}

func checkCount(got, want int) error {
	if got != want {
		return fmt.Errorf("số thành phần liên thông không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id    string
		name  string
		n     int
		edges [][]int
		want  int
	}{
		{
			id:    "sample-1",
			name:  "Ví dụ 1: 5 đỉnh tạo thành 2 thành phần liên thông",
			n:     5,
			edges: [][]int{{0, 1}, {1, 2}, {3, 4}},
			want:  2,
		},
		{
			id:    "sample-2",
			name:  "Ví dụ 2: 5 đỉnh nối liền thành 1 thành phần duy nhất",
			n:     5,
			edges: [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}},
			want:  1,
		},
	}

	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("n=%d, edges=%s", tc.n, testkit.MustJSON(tc.edges)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := countComponents(tc.n, cloneEdges(tc.edges))
			return fmt.Sprintf("%d", got), checkCount(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id    string
		name  string
		kind  string
		n     int
		edges [][]int
		want  int
	}{
		{
			id:    "edge-no-edges",
			name:  "Không có cạnh nào: mọi đỉnh đều cô lập",
			kind:  "edge",
			n:     4,
			edges: [][]int{},
			want:  4,
		},
		{
			id:    "edge-single-node",
			name:  "Đồ thị chỉ có 1 đỉnh cô lập",
			kind:  "edge",
			n:     1,
			edges: [][]int{},
			want:  1,
		},
		{
			id:    "edge-zero-nodes",
			name:  "Đồ thị rỗng 0 đỉnh",
			kind:  "edge",
			n:     0,
			edges: [][]int{},
			want:  0,
		},
		{
			id:    "hidden-with-cycles",
			name:  "Cạnh dư tạo chu trình và một đỉnh cô lập không làm trừ sai",
			kind:  "hidden",
			n:     6,
			edges: [][]int{{0, 1}, {1, 2}, {2, 0}, {3, 4}, {4, 3}},
			want:  3,
		},
		{
			id:    "hidden-duplicate-edges",
			name:  "Cạnh lặp nhiều lần giữa cùng cặp đỉnh",
			kind:  "hidden",
			n:     4,
			edges: [][]int{{0, 1}, {1, 0}, {0, 1}, {2, 3}},
			want:  2,
		},
		{
			id:    "hidden-merge-chains",
			name:  "Gộp dần 3 cụm tách biệt thành 1 thành phần duy nhất",
			kind:  "hidden",
			n:     6,
			edges: [][]int{{0, 1}, {2, 3}, {4, 5}, {1, 2}, {3, 4}},
			want:  1,
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("n=%d, edges=%s", tc.n, testkit.MustJSON(tc.edges)),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := countComponents(tc.n, cloneEdges(tc.edges))
			return fmt.Sprintf("%d", got), checkCount(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		N     int     `json:"n"`
		Edges [][]int `json:"edges"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.N < 0 || in.N > 100000 {
		t.Fatalf("n phải nằm trong [0, 100000], nhận %d", in.N)
	}
	if len(in.Edges) > 200000 {
		t.Fatalf("số lượng cạnh không được vượt quá 200000, nhận %d", len(in.Edges))
	}
	for i, e := range in.Edges {
		if len(e) != 2 {
			t.Fatalf("cạnh edges[%d] phải có đúng 2 đỉnh, nhận %v", i, e)
		}
		if e[0] < 0 || e[0] >= in.N || e[1] < 0 || e[1] >= in.N {
			t.Fatalf("cạnh edges[%d]=%v nằm ngoài phạm vi [0, %d)", i, e, in.N)
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := countComponents(in.N, cloneEdges(in.Edges))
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
		InputDisplay:    fmt.Sprintf("n=%d, edges=%s", in.N, testkit.MustJSON(in.Edges)),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := countComponents(in.N, cloneEdges(in.Edges))
		return fmt.Sprintf("%d", got), checkCount(got, want)
	})
}
