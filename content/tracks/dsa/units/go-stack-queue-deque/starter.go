//go:build ignore

package gostackqueuedeque

type IntStack struct {
	data []int
}

func (s *IntStack) Push(v int) {}

func (s *IntStack) Pop() (int, bool) {
	return 0, false
}

func (s *IntStack) Peek() (int, bool) {
	return 0, false
}

func (s *IntStack) Len() int {
	return 0
}

type IntDeque struct {
	buf  []int
	head int
	size int
}

func (d *IntDeque) PushFront(v int) {}

func (d *IntDeque) PushBack(v int) {}

func (d *IntDeque) PopFront() (int, bool) {
	return 0, false
}

func (d *IntDeque) PopBack() (int, bool) {
	return 0, false
}

func (d *IntDeque) Len() int {
	return 0
}
