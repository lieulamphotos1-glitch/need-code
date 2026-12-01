package numberofconnectedcomponents

func countComponents(n int, edges [][]int) int {
	if n <= 0 {
		return 0
	}
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}

	find := func(x int) int {
		root := x
		for parent[root] != root {
			root = parent[root]
		}
		for parent[x] != root {
			next := parent[x]
			parent[x] = root
			x = next
		}
		return root
	}

	components := n
	for _, e := range edges {
		ru, rv := find(e[0]), find(e[1])
		if ru == rv {
			continue
		}
		if size[ru] < size[rv] {
			ru, rv = rv, ru
		}
		parent[rv] = ru
		size[ru] += size[rv]
		components--
	}
	return components
}
