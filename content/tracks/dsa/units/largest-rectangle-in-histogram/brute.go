//go:build ignore

package largestrectangle

func largestRectangleArea(heights []int) int {
	n := len(heights)
	best := 0
	for i := 0; i < n; i++ {
		h := heights[i]
		l := i
		for l > 0 && heights[l-1] >= h {
			l--
		}
		r := i
		for r+1 < n && heights[r+1] >= h {
			r++
		}
		if area := h * (r - l + 1); area > best {
			best = area
		}
	}
	return best
}
