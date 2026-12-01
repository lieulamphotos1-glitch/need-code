//go:build ignore

package trappingrainwater

func trap(height []int) int {
	n := len(height)
	if n < 3 {
		return 0
	}
	water := 0
	for i := 1; i < n-1; i++ {
		leftMax := 0
		for j := 0; j <= i; j++ {
			if height[j] > leftMax {
				leftMax = height[j]
			}
		}
		rightMax := 0
		for j := i; j < n; j++ {
			if height[j] > rightMax {
				rightMax = height[j]
			}
		}
		if bound := min(leftMax, rightMax); bound > height[i] {
			water += bound - height[i]
		}
	}
	return water
}
