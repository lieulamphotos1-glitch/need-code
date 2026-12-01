package floodfill

func floodFill(image [][]int, sr int, sc int, color int) [][]int {
	if len(image) == 0 || len(image[0]) == 0 {
		return image
	}
	orig := image[sr][sc]
	if orig == color {
		return image
	}

	rows, cols := len(image), len(image[0])
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	image[sr][sc] = color
	queue := [][2]int{{sr, sc}}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range dirs {
			nr, nc := cur[0]+d[0], cur[1]+d[1]
			if nr >= 0 && nr < rows && nc >= 0 && nc < cols && image[nr][nc] == orig {
				image[nr][nc] = color
				queue = append(queue, [2]int{nr, nc})
			}
		}
	}
	return image
}
