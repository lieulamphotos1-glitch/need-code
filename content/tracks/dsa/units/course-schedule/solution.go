package courseschedule

func canFinish(numCourses int, prerequisites [][]int) bool {
	indegree := make([]int, numCourses)
	outdeg := make([]int, numCourses)
	for _, p := range prerequisites {
		indegree[p[0]]++
		outdeg[p[1]]++
	}

	buf := make([]int, len(prerequisites))
	adj := make([][]int, numCourses)
	offset := 0
	for i := 0; i < numCourses; i++ {
		d := outdeg[i]
		adj[i] = buf[offset : offset : offset+d]
		offset += d
	}
	for _, p := range prerequisites {
		adj[p[1]] = append(adj[p[1]], p[0])
	}

	queue := make([]int, 0, numCourses)
	for i := 0; i < numCourses; i++ {
		if indegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	taken := 0
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		taken++
		for _, v := range adj[u] {
			indegree[v]--
			if indegree[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	return taken == numCourses
}
