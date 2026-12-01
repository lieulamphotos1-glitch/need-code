package jumpgame

func canJump(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}
	farthest := 0
	last := len(nums) - 1
	for i := 0; i <= farthest; i++ {
		if reach := i + nums[i]; reach > farthest {
			farthest = reach
			if farthest >= last {
				return true
			}
		}
	}
	return false
}
