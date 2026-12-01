package clonegraph

import "needcode/content/ds"

func cloneGraph(node *ds.GraphNode) *ds.GraphNode {
	if node == nil {
		return nil
	}

	cloned := make(map[*ds.GraphNode]*ds.GraphNode)
	cloned[node] = &ds.GraphNode{
		Val:       node.Val,
		Neighbors: make([]*ds.GraphNode, 0, len(node.Neighbors)),
	}
	queue := []*ds.GraphNode{node}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		curCopy := cloned[cur]
		for _, nb := range cur.Neighbors {
			nbCopy, ok := cloned[nb]
			if !ok {
				nbCopy = &ds.GraphNode{
					Val:       nb.Val,
					Neighbors: make([]*ds.GraphNode, 0, len(nb.Neighbors)),
				}
				cloned[nb] = nbCopy
				queue = append(queue, nb)
			}
			curCopy.Neighbors = append(curCopy.Neighbors, nbCopy)
		}
	}

	return cloned[node]
}
