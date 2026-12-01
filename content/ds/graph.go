package ds

import (
	"encoding/json"
	"slices"
)

// GraphNode la dinh do thi vo huong dung cho bai Clone Graph.
type GraphNode struct {
	Val       int
	Neighbors []*GraphNode
}

// BuildGraph dung do thi tu danh sach ke 1-indexed (adj[i-1] la cac dinh ke cua dinh i).
func BuildGraph(adj [][]int) *GraphNode {
	if len(adj) == 0 {
		return nil
	}
	nodes := make([]*GraphNode, len(adj)+1)
	for i := 1; i <= len(adj); i++ {
		nodes[i] = &GraphNode{Val: i}
	}
	for i, nbs := range adj {
		u := nodes[i+1]
		u.Neighbors = make([]*GraphNode, 0, len(nbs))
		for _, nb := range nbs {
			if nb >= 1 && nb <= len(adj) {
				u.Neighbors = append(u.Neighbors, nodes[nb])
			}
		}
	}
	return nodes[1]
}

// GraphToAdj thu thap danh sach ke 1-indexed tu dinh bat dau.
func GraphToAdj(start *GraphNode) [][]int {
	if start == nil {
		return [][]int{}
	}
	byVal := make(map[int]*GraphNode)
	queue := []*GraphNode{start}
	seen := map[*GraphNode]bool{start: true}
	maxVal := start.Val
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		byVal[cur.Val] = cur
		if cur.Val > maxVal {
			maxVal = cur.Val
		}
		for _, nb := range cur.Neighbors {
			if nb != nil && !seen[nb] {
				seen[nb] = true
				queue = append(queue, nb)
			}
		}
	}
	adj := make([][]int, maxVal)
	for i := 1; i <= maxVal; i++ {
		n := byVal[i]
		if n == nil {
			adj[i-1] = []int{}
			continue
		}
		nbs := make([]int, 0, len(n.Neighbors))
		for _, nb := range n.Neighbors {
			if nb != nil {
				nbs = append(nbs, nb.Val)
			}
		}
		adj[i-1] = nbs
	}
	return adj
}

// FormatGraph chuyen do thi thanh chuoi JSON danh sach ke.
func FormatGraph(start *GraphNode) string {
	raw, _ := json.Marshal(GraphToAdj(start))
	return string(raw)
}

// GraphsEqualDeep kiem tra clone la ban sao sau (deep copy) dong dang va khong chia se con tro nao voi orig.
func GraphsEqualDeep(orig, clone *GraphNode) bool {
	if orig == nil && clone == nil {
		return true
	}
	if orig == nil || clone == nil {
		return false
	}

	origPtrs := make(map[*GraphNode]bool)
	origByVal := make(map[int]*GraphNode)
	qOrig := []*GraphNode{orig}
	origPtrs[orig] = true
	for len(qOrig) > 0 {
		cur := qOrig[0]
		qOrig = qOrig[1:]
		if _, dup := origByVal[cur.Val]; dup {
			return false
		}
		origByVal[cur.Val] = cur
		for _, nb := range cur.Neighbors {
			if nb == nil {
				return false
			}
			if !origPtrs[nb] {
				origPtrs[nb] = true
				qOrig = append(qOrig, nb)
			}
		}
	}

	clonePtrs := make(map[*GraphNode]bool)
	cloneByVal := make(map[int]*GraphNode)
	qClone := []*GraphNode{clone}
	clonePtrs[clone] = true
	for len(qClone) > 0 {
		cur := qClone[0]
		qClone = qClone[1:]
		if origPtrs[cur] {
			return false
		}
		if _, dup := cloneByVal[cur.Val]; dup {
			return false
		}
		cloneByVal[cur.Val] = cur
		for _, nb := range cur.Neighbors {
			if nb == nil || origPtrs[nb] {
				return false
			}
			if !clonePtrs[nb] {
				clonePtrs[nb] = true
				qClone = append(qClone, nb)
			}
		}
	}

	if len(origByVal) != len(cloneByVal) || orig.Val != clone.Val {
		return false
	}
	for val, on := range origByVal {
		cn, ok := cloneByVal[val]
		if !ok || len(on.Neighbors) != len(cn.Neighbors) {
			return false
		}
		origNbs := make([]int, len(on.Neighbors))
		for i, nb := range on.Neighbors {
			origNbs[i] = nb.Val
		}
		cloneNbs := make([]int, len(cn.Neighbors))
		for i, nb := range cn.Neighbors {
			cloneNbs[i] = nb.Val
		}
		slices.Sort(origNbs)
		slices.Sort(cloneNbs)
		if !slices.Equal(origNbs, cloneNbs) {
			return false
		}
	}
	return true
}
