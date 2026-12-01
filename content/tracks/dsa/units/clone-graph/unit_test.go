package clonegraph

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkCloneGraph(orig, ref, got *ds.GraphNode) error {
	if ref == nil {
		if got != nil {
			return fmt.Errorf("kỳ vọng nil cho đồ thị rỗng, nhận %s", ds.FormatGraph(got))
		}
		return nil
	}
	if got == nil {
		return fmt.Errorf("nhận nil cho đồ thị khác rỗng, kỳ vọng %s", ds.FormatGraph(ref))
	}
	if got == orig {
		return fmt.Errorf("trả về trực tiếp con trỏ đồ thị gốc thay vì tạo bản sao sâu (deep copy) mới")
	}
	if !ds.GraphsEqualDeep(orig, got) {
		return fmt.Errorf("bản sao không hợp lệ (sai cấu trúc hoặc chia sẻ con trỏ với đồ thị gốc): nhận %s, kỳ vọng %s", ds.FormatGraph(got), ds.FormatGraph(ref))
	}
	if !ds.GraphsEqualDeep(ref, got) {
		return fmt.Errorf("đồ thị gốc bị sửa đổi hoặc cấu trúc bản sao không khớp: nhận %s, kỳ vọng %s", ds.FormatGraph(got), ds.FormatGraph(ref))
	}
	return nil
}

func TestDeepCopyRejectsShallowPointer(t *testing.T) {
	orig := ds.BuildGraph([][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}})
	if ds.GraphsEqualDeep(orig, orig) {
		t.Fatalf("ds.GraphsEqualDeep phải trả về false khi so sánh bản sao nông cùng con trỏ với đồ thị gốc")
	}
	partial := &ds.GraphNode{Val: orig.Val, Neighbors: orig.Neighbors}
	if ds.GraphsEqualDeep(orig, partial) {
		t.Fatalf("ds.GraphsEqualDeep phải trả về false khi bản sao chỉ cấp phát nút gốc nhưng chia sẻ con trỏ nút kề")
	}
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		adj  [][]int
	}{
		{
			id:   "sample-1",
			name: "Ví dụ 1: đồ thị chu trình 4 đỉnh",
			adj:  [][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}},
		},
		{
			id:   "sample-2",
			name: "Ví dụ 2: đồ thị một đỉnh cô lập",
			adj:  [][]int{{}},
		},
		{
			id:   "sample-3",
			name: "Ví dụ 3: đồ thị rỗng (nil)",
			adj:  [][]int{},
		},
	}

	for _, tc := range cases {
		orig := ds.BuildGraph(tc.adj)
		ref := ds.BuildGraph(tc.adj)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    ds.FormatGraph(orig),
			ExpectedDisplay: ds.FormatGraph(ref),
			RenderHint:      "graph",
		}, func() (string, error) {
			got := cloneGraph(orig)
			return ds.FormatGraph(got), checkCloneGraph(orig, ref, got)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		adj  [][]int
	}{
		{
			id:   "edge-two-nodes",
			name: "Đồ thị hai đỉnh nối nhau",
			kind: "edge",
			adj:  [][]int{{2}, {1}},
		},
		{
			id:   "hidden-triangle",
			name: "Đồ thị tam giác đầy đủ K3",
			kind: "hidden",
			adj:  [][]int{{2, 3}, {1, 3}, {1, 2}},
		},
		{
			id:   "hidden-star",
			name: "Đồ thị hình sao tâm tại đỉnh 1",
			kind: "hidden",
			adj:  [][]int{{2, 3, 4, 5, 6}, {1}, {1}, {1}, {1}, {1}},
		},
		{
			id:   "hidden-complete-k4",
			name: "Đồ thị đầy đủ K4 nhiều chu trình giao nhau",
			kind: "hidden",
			adj:  [][]int{{2, 3, 4}, {1, 3, 4}, {1, 2, 4}, {1, 2, 3}},
		},
		{
			id:   "hidden-cycle-with-chord",
			name: "Chu trình 6 đỉnh có dây cung cắt ngang",
			kind: "hidden",
			adj:  [][]int{{2, 6, 4}, {1, 3}, {2, 4}, {3, 5, 1}, {4, 6}, {5, 1}},
		},
	}

	for _, tc := range hidden {
		orig := ds.BuildGraph(tc.adj)
		ref := ds.BuildGraph(tc.adj)
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    ds.FormatGraph(orig),
			ExpectedDisplay: ds.FormatGraph(ref),
			RenderHint:      "graph",
		}, func() (string, error) {
			got := cloneGraph(orig)
			return ds.FormatGraph(got), checkCloneGraph(orig, ref, got)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		AdjList [][]int `json:"adjList"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	n := len(in.AdjList)
	if n > 100 {
		t.Fatalf("số lượng đỉnh không được vượt quá 100, nhận %d", n)
	}
	for i, nbs := range in.AdjList {
		for _, nb := range nbs {
			if nb < 1 || nb > n {
				t.Fatalf("đỉnh kề %d của đỉnh %d nằm ngoài phạm vi [1, %d]", nb, i+1, n)
			}
			if nb == i+1 {
				t.Fatalf("không cho phép cạnh khuyên tại đỉnh %d", i+1)
			}
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := cloneGraph(ds.BuildGraph(in.AdjList))
		if err := testkit.WriteCustomExpected(ds.GraphToAdj(ans)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var wantAdj [][]int
	if err := testkit.ReadCustomExpected(&wantAdj); err != nil {
		t.Fatal(err)
	}
	orig := ds.BuildGraph(in.AdjList)
	ref := ds.BuildGraph(wantAdj)
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    ds.FormatGraph(orig),
		ExpectedDisplay: ds.FormatGraph(ref),
		RenderHint:      "graph",
	}, func() (string, error) {
		got := cloneGraph(orig)
		return ds.FormatGraph(got), checkCloneGraph(orig, ref, got)
	})
}
