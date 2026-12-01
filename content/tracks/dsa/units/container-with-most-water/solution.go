package containerwithmostwater

func maxArea(height []int) int {
	l, r := 0, len(height)-1
	best := 0
	for l < r {
		area := min(height[l], height[r]) * (r - l)
		if area > best {
			best = area
		}
		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}
	return best
}
