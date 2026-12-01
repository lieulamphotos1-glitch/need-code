//go:build ignore

package findminimuminrotatedsortedarray

func findMin(nums []int) int {
	minVal := nums[0]
	for _, v := range nums[1:] {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}
