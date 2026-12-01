package largestrectangle

func largestRectangleArea(heights []int) int {
	n := len(heights)
	stack := make([]int, 0, n)
	best := 0
	for i := 0; i <= n; i++ {
		curH := 0
		if i < n {
			curH = heights[i]
		}
		for len(stack) > 0 && curH < heights[stack[len(stack)-1]] {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			h := heights[top]
			left := -1
			if len(stack) > 0 {
				left = stack[len(stack)-1]
			}
			if area := h * (i - left - 1); area > best {
				best = area
			}
		}
		stack = append(stack, i)
	}
	return best
}
