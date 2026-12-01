//go:build ignore

package rottingoranges

func orangesRotting(grid [][]int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows, cols := len(grid), len(grid[0])
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	minutes := 0
	timestamp := 2

	for {
		changed := false
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if grid[r][c] != timestamp {
					continue
				}
				for _, d := range dirs {
					nr, nc := r+d[0], c+d[1]
					if nr >= 0 && nr < rows && nc >= 0 && nc < cols && grid[nr][nc] == 1 {
						grid[nr][nc] = timestamp + 1
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
		timestamp++
		minutes++
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == 1 {
				return -1
			}
		}
	}
	return minutes
}
