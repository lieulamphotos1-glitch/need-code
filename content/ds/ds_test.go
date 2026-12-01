package ds

import (
	"slices"
	"testing"
)

func TestListHelpers(t *testing.T) {
	head := BuildList([]int{1, 2, 3, 4})
	got := ListToSlice(head)
	if !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("ListToSlice = %v, want [1 2 3 4]", got)
	}
	if !ListsEqual(head, BuildList([]int{1, 2, 3, 4})) {
		t.Fatalf("expected equal lists")
	}
	if ListsEqual(head, BuildList([]int{1, 2, 3})) {
		t.Fatalf("expected unequal lists")
	}

	cyc := BuildCyclicList([]int{3, 2, 0, -4}, 1)
	vals, hasCycle := ListToSliceBounded(cyc, 20)
	if !hasCycle {
		t.Fatalf("expected cycle detected in BuildCyclicList")
	}
	if len(vals) != 4 || vals[0] != 3 || vals[3] != -4 {
		t.Fatalf("unexpected cyclic values: %v", vals)
	}

	noCyc := BuildCyclicList([]int{1, 2}, -1)
	vals2, hasCycle2 := ListToSliceBounded(noCyc, 20)
	if hasCycle2 || !slices.Equal(vals2, []int{1, 2}) {
		t.Fatalf("unexpected non-cyclic list: vals=%v hasCycle=%v", vals2, hasCycle2)
	}
}

func TestTreeHelpers(t *testing.T) {
	root, err := BuildTreeJSON(`[3,9,20,null,null,15,7]`)
	if err != nil {
		t.Fatalf("BuildTreeJSON error: %v", err)
	}
	if root == nil || root.Val != 3 || root.Left.Val != 9 || root.Right.Val != 20 || root.Right.Left.Val != 15 || root.Right.Right.Val != 7 {
		t.Fatalf("unexpected tree structure: %+v", root)
	}
	gotJSON := TreeToJSON(root)
	if gotJSON != "[3,9,20,null,null,15,7]" {
		t.Fatalf("TreeToJSON = %s, want [3,9,20,null,null,15,7]", gotJSON)
	}
	root2, _ := BuildTreeJSON(gotJSON)
	if !TreesEqual(root, root2) {
		t.Fatalf("expected TreesEqual true")
	}
	if n := FindNode(root, 15); n == nil || n.Val != 15 {
		t.Fatalf("FindNode(15) failed: %v", n)
	}
	if empty, err := BuildTreeJSON(`[]`); err != nil || empty != nil || TreeToJSON(empty) != "[]" {
		t.Fatalf("empty tree failed: node=%v err=%v json=%s", empty, err, TreeToJSON(empty))
	}
}

func TestGraphsEqualDeep(t *testing.T) {
	adj := [][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}}
	orig := BuildGraph(adj)
	clone := BuildGraph(adj)
	if !GraphsEqualDeep(orig, clone) {
		t.Fatalf("expected distinct isomorphic graphs to satisfy GraphsEqualDeep")
	}
	if GraphsEqualDeep(orig, orig) {
		t.Fatalf("expected GraphsEqualDeep to reject shallow copy sharing pointers")
	}
	// Corrupt one neighbor to share original pointer
	clone.Neighbors[0] = orig.Neighbors[0]
	if GraphsEqualDeep(orig, clone) {
		t.Fatalf("expected GraphsEqualDeep to reject partial shared pointer")
	}
	if !GraphsEqualDeep(nil, nil) {
		t.Fatalf("expected nil == nil")
	}
	if GraphsEqualDeep(orig, nil) {
		t.Fatalf("expected orig != nil")
	}
	gotAdj := GraphToAdj(orig)
	if len(gotAdj) != 4 || !slices.Equal(gotAdj[0], []int{2, 4}) {
		t.Fatalf("GraphToAdj mismatch: %v", gotAdj)
	}
}
