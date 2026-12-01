package findmedianfromdatastream

type maxIntHeap []int

func (h *maxIntHeap) push(v int) {
	*h = append(*h, v)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if (*h)[p] >= (*h)[i] {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *maxIntHeap) pop() int {
	a := *h
	top := a[0]
	last := len(a) - 1
	a[0] = a[last]
	a = a[:last]
	*h = a
	i := 0
	for {
		left := 2*i + 1
		if left >= last {
			break
		}
		best := left
		if right := left + 1; right < last && a[right] > a[left] {
			best = right
		}
		if a[i] >= a[best] {
			break
		}
		a[i], a[best] = a[best], a[i]
		i = best
	}
	return top
}

type minIntHeap []int

func (h *minIntHeap) push(v int) {
	*h = append(*h, v)
	i := len(*h) - 1
	for i > 0 {
		p := (i - 1) / 2
		if (*h)[p] <= (*h)[i] {
			break
		}
		(*h)[p], (*h)[i] = (*h)[i], (*h)[p]
		i = p
	}
}

func (h *minIntHeap) pop() int {
	a := *h
	top := a[0]
	last := len(a) - 1
	a[0] = a[last]
	a = a[:last]
	*h = a
	i := 0
	for {
		left := 2*i + 1
		if left >= last {
			break
		}
		best := left
		if right := left + 1; right < last && a[right] < a[left] {
			best = right
		}
		if a[i] <= a[best] {
			break
		}
		a[i], a[best] = a[best], a[i]
		i = best
	}
	return top
}

type MedianFinder struct {
	low  maxIntHeap // nửa nhỏ hơn (gốc là giá trị lớn nhất của nửa nhỏ)
	high minIntHeap // nửa lớn hơn (gốc là giá trị nhỏ nhất của nửa lớn)
}

func Constructor() MedianFinder {
	return MedianFinder{}
}

func (m *MedianFinder) AddNum(num int) {
	if len(m.low) == 0 || num <= m.low[0] {
		m.low.push(num)
	} else {
		m.high.push(num)
	}
	if len(m.low) > len(m.high)+1 {
		m.high.push(m.low.pop())
	} else if len(m.high) > len(m.low) {
		m.low.push(m.high.pop())
	}
}

func (m *MedianFinder) FindMedian() float64 {
	if len(m.low) > len(m.high) {
		return float64(m.low[0])
	}
	return (float64(m.low[0]) + float64(m.high[0])) / 2.0
}
