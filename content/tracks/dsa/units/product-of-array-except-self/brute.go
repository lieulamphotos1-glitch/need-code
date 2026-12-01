//go:build ignore

package productofarrayexceptself

func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)
	for i := 0; i < n; i++ {
		prod := 1
		for j := 0; j < n; j++ {
			if i != j {
				prod *= nums[j]
			}
		}
		res[i] = prod
	}
	return res
}
