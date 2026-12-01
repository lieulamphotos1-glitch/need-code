package gosortingandslicespkg

import (
	"cmp"
	"slices"
)

type Task struct {
	Name     string
	Priority int
	Duration int
}

func SortTasks(tasks []Task) []Task {
	if len(tasks) == 0 {
		return []Task{}
	}
	out := slices.Clone(tasks)
	slices.SortStableFunc(out, func(a, b Task) int {
		return cmp.Or(
			cmp.Compare(b.Priority, a.Priority),
			cmp.Compare(a.Duration, b.Duration),
			cmp.Compare(a.Name, b.Name),
		)
	})
	return out
}

func LowerBound(sorted []int, target int) int {
	idx, _ := slices.BinarySearchFunc(sorted, target, cmp.Compare)
	return idx
}
