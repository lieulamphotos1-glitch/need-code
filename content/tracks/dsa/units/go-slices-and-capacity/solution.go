package goslicesandcapacity

func CloneAndAppend(src []int, extra ...int) []int {
	out := make([]int, 0, len(src)+len(extra))
	out = append(out, src...)
	out = append(out, extra...)
	return out
}

func RemoveAtOrderPreserved(nums []int, idx int) []int {
	if idx < 0 || idx >= len(nums) {
		out := make([]int, len(nums))
		copy(out, nums)
		return out
	}
	out := make([]int, 0, len(nums)-1)
	out = append(out, nums[:idx]...)
	out = append(out, nums[idx+1:]...)
	return out
}

func ChunkSlice(nums []int, size int) [][]int {
	if len(nums) == 0 || size <= 0 {
		return [][]int{}
	}
	chunks := make([][]int, 0, (len(nums)+size-1)/size)
	for i := 0; i < len(nums); i += size {
		end := i + size
		if end > len(nums) {
			end = len(nums)
		}
		chunk := make([]int, end-i)
		copy(chunk, nums[i:end])
		chunks = append(chunks, chunk)
	}
	return chunks
}
