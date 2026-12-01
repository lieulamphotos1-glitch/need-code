package gostackqueuedeque

type IntStack struct {
	data []int
}

func (s *IntStack) Push(v int) {
	s.data = append(s.data, v)
}

func (s *IntStack) Pop() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	last := len(s.data) - 1
	v := s.data[last]
	s.data[last] = 0
	s.data = s.data[:last]
	return v, true
}

func (s *IntStack) Peek() (int, bool) {
	if len(s.data) == 0 {
		return 0, false
	}
	return s.data[len(s.data)-1], true
}

func (s *IntStack) Len() int {
	return len(s.data)
}

type IntDeque struct {
	buf  []int
	head int
	size int
}

func (d *IntDeque) grow() {
	newCap := len(d.buf) * 2
	if newCap == 0 {
		newCap = 8
	}
	newBuf := make([]int, newCap)
	if d.size > 0 {
		tail := len(d.buf) - d.head
		if d.size <= tail {
			copy(newBuf, d.buf[d.head:d.head+d.size])
		} else {
			copy(newBuf, d.buf[d.head:])
			copy(newBuf[tail:], d.buf[:d.size-tail])
		}
	}
	d.buf = newBuf
	d.head = 0
}

func (d *IntDeque) PushFront(v int) {
	if d.size == len(d.buf) {
		d.grow()
	}
	d.head = (d.head - 1 + len(d.buf)) % len(d.buf)
	d.buf[d.head] = v
	d.size++
}

func (d *IntDeque) PushBack(v int) {
	if d.size == len(d.buf) {
		d.grow()
	}
	idx := (d.head + d.size) % len(d.buf)
	d.buf[idx] = v
	d.size++
}

func (d *IntDeque) PopFront() (int, bool) {
	if d.size == 0 {
		return 0, false
	}
	v := d.buf[d.head]
	d.buf[d.head] = 0
	d.head = (d.head + 1) % len(d.buf)
	d.size--
	return v, true
}

func (d *IntDeque) PopBack() (int, bool) {
	if d.size == 0 {
		return 0, false
	}
	tailIdx := (d.head + d.size - 1) % len(d.buf)
	v := d.buf[tailIdx]
	d.buf[tailIdx] = 0
	d.size--
	return v, true
}

func (d *IntDeque) Len() int {
	return d.size
}
