//go:build ignore

package courseschedule

func canFinish(numCourses int, prerequisites [][]int) bool {
	adj := make([][]int, numCourses)
	for _, p := range prerequisites {
		course, pre := p[0], p[1]
		adj[pre] = append(adj[pre], course)
	}

	// Cách thô: với mỗi đỉnh s, chạy DFS cục bộ kiểm tra xem s có thể đi vòng về chính s hay không,
	// không lưu trạng thái an toàn toàn cục -> O(V * (V + E)).
	for s := 0; s < numCourses; s++ {
		visited := make([]bool, numCourses)
		stack := make([]int, 0, len(adj[s]))
		stack = append(stack, adj[s]...)
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if u == s {
				return false
			}
			if visited[u] {
				continue
			}
			visited[u] = true
			stack = append(stack, adj[u]...)
		}
	}
	return true
}
