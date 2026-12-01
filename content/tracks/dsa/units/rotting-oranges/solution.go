package rottingoranges

func orangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	queue := make([]int, 0, rows*cols)
	fresh := 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch grid[r][c] {
			case 2:
				queue = append(queue, r*cols+c)
			case 1:
				fresh++
			}
		}
	}
	if fresh == 0 {
		return 0
	}

	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	minutes := 0
	head := 0

	for head < len(queue) && fresh > 0 {
		levelEnd := len(queue)
		for ; head < levelEnd; head++ {
			pos := queue[head]
			r, c := pos/cols, pos%cols
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] == 1 {
					grid[nr][nc] = 2
					fresh--
					queue = append(queue, nr*cols+nc)
				}
			}
		}
		minutes++
	}

	if fresh > 0 {
		return -1
	}
	return minutes
}
