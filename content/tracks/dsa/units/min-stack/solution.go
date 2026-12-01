package minstack

type minEntry struct {
	val int
	min int
}

type MinStack struct {
	items []minEntry
}

func Constructor() MinStack {
	return MinStack{}
}

func (m *MinStack) Push(val int) {
	curMin := val
	if len(m.items) > 0 && m.items[len(m.items)-1].min < curMin {
		curMin = m.items[len(m.items)-1].min
	}
	m.items = append(m.items, minEntry{val: val, min: curMin})
}

func (m *MinStack) Pop() {
	m.items = m.items[:len(m.items)-1]
}

func (m *MinStack) Top() int {
	return m.items[len(m.items)-1].val
}

func (m *MinStack) GetMin() int {
	return m.items[len(m.items)-1].min
}
