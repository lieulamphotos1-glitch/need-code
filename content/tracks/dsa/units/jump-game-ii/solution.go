package jumpgameii

func jump(nums []int) int {
	if len(nums) <= 1 {
		return 0
	}
	jumps := 0
	curEnd := 0
	farthest := 0
	last := len(nums) - 1
	for i := 0; i < last; i++ {
		if reach := i + nums[i]; reach > farthest {
			farthest = reach
		}
		if i == curEnd {
			jumps++
			curEnd = farthest
			if curEnd >= last {
				break
			}
		}
	}
	return jumps
}
