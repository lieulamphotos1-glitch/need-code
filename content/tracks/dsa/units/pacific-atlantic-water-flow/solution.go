package pacificatlanticwaterflow

func pacificAtlantic(heights [][]int) [][]int {
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}
	rows, cols := len(heights), len(heights[0])
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	bfs := func(starts [][2]int) [][]bool {
		vis := make([][]bool, rows)
		for r := range rows {
			vis[r] = make([]bool, cols)
		}
		queue := make([][2]int, 0, len(starts))
		for _, s := range starts {
			if !vis[s[0]][s[1]] {
				vis[s[0]][s[1]] = true
				queue = append(queue, s)
			}
		}
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			r, c := cur[0], cur[1]
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols && !vis[nr][nc] && heights[nr][nc] >= heights[r][c] {
					vis[nr][nc] = true
					queue = append(queue, [2]int{nr, nc})
				}
			}
		}
		return vis
	}

	pacStarts := make([][2]int, 0, rows+cols)
	atlStarts := make([][2]int, 0, rows+cols)
	for c := 0; c < cols; c++ {
		pacStarts = append(pacStarts, [2]int{0, c})
		atlStarts = append(atlStarts, [2]int{rows - 1, c})
	}
	for r := 0; r < rows; r++ {
		pacStarts = append(pacStarts, [2]int{r, 0})
		atlStarts = append(atlStarts, [2]int{r, cols - 1})
	}

	pac := bfs(pacStarts)
	atl := bfs(atlStarts)

	res := make([][]int, 0)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if pac[r][c] && atl[r][c] {
				res = append(res, []int{r, c})
			}
		}
	}
	return res
}
