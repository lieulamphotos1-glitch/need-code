package gosortingandslicespkg

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-sort-tasks",
		Name:            "SortTasks sắp xếp đa khóa và không sửa đầu vào",
		Kind:            "sample",
		InputDisplay:    "tasks gồm 5 tác vụ với Priority, Duration và Name trùng lặp từng phần",
		ExpectedDisplay: "Priority giảm, Duration tăng, Name tăng; slice gốc giữ nguyên",
	}, func() (string, error) {
		orig := []Task{
			{Name: "backup", Priority: 2, Duration: 30},
			{Name: "alert", Priority: 5, Duration: 10},
			{Name: "sync", Priority: 2, Duration: 15},
			{Name: "audit", Priority: 2, Duration: 15},
			{Name: "deploy", Priority: 5, Duration: 25},
		}
		snapshot := slices.Clone(orig)
		got := SortTasks(orig)
		want := []Task{
			{Name: "alert", Priority: 5, Duration: 10},
			{Name: "deploy", Priority: 5, Duration: 25},
			{Name: "audit", Priority: 2, Duration: 15},
			{Name: "sync", Priority: 2, Duration: 15},
			{Name: "backup", Priority: 2, Duration: 30},
		}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %+v, kỳ vọng %+v", got, want)
		}
		if !slices.Equal(orig, snapshot) {
			return testkit.MustJSON(orig), fmt.Errorf("đã làm thay đổi slice đầu vào tasks")
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-lower-bound",
		Name:            "LowerBound tìm vị trí đầu tiên lớn hơn hoặc bằng target",
		Kind:            "sample",
		InputDisplay:    "sorted=[1, 2, 2, 2, 5, 8], target lần lượt là 2, 4, 10",
		ExpectedDisplay: "1, 4, 6",
	}, func() (string, error) {
		sorted := []int{1, 2, 2, 2, 5, 8}
		got := []int{
			LowerBound(sorted, 2),
			LowerBound(sorted, 4),
			LowerBound(sorted, 10),
		}
		want := []int{1, 4, 6}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-overflow-safe-compare",
		Name:            "SortTasks an toàn với biên math.MinInt và math.MaxInt",
		Kind:            "hidden",
		InputDisplay:    "Priority chứa math.MinInt, 0 và math.MaxInt",
		ExpectedDisplay: "MaxInt đứng trước 0, 0 đứng trước MinInt (không tràn số khi so sánh)",
	}, func() (string, error) {
		tasks := []Task{
			{Name: "low", Priority: math.MinInt, Duration: 1},
			{Name: "high", Priority: math.MaxInt, Duration: 100},
			{Name: "mid-b", Priority: 0, Duration: math.MaxInt},
			{Name: "mid-a", Priority: 0, Duration: math.MinInt},
		}
		got := SortTasks(tasks)
		want := []Task{
			{Name: "high", Priority: math.MaxInt, Duration: 100},
			{Name: "mid-a", Priority: 0, Duration: math.MinInt},
			{Name: "mid-b", Priority: 0, Duration: math.MaxInt},
			{Name: "low", Priority: math.MinInt, Duration: 1},
		}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("so sánh có dấu hiệu tràn số: nhận %+v, kỳ vọng %+v", got, want)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-lower-bound-large",
		Name:            "LowerBound trên mảng 10000 phần tử có nhiều cụm trùng",
		Kind:            "hidden",
		InputDisplay:    "mảng 10000 phần tử chia 1000 cụm mỗi cụm 10 số giống nhau",
		ExpectedDisplay: "trả về đúng chỉ số đầu cụm hoặc biên dưới gần nhất",
	}, func() (string, error) {
		sorted := make([]int, 10000)
		for i := range sorted {
			sorted[i] = (i / 10) * 2
		}
		checks := [][2]int{
			{-100, 0},
			{0, 0},
			{1, 10},
			{2, 10},
			{1000, 5000},
			{1001, 5010},
			{1998, 9990},
			{1999, 10000},
		}
		for _, tc := range checks {
			got := LowerBound(sorted, tc[0])
			if got != tc[1] {
				return testkit.MustJSON(got), fmt.Errorf("LowerBound(target=%d) nhận %d, kỳ vọng %d", tc[0], got, tc[1])
			}
		}
		return "ok", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-empty-and-single",
		Name:            "Biên slice rỗng, nil và một phần tử",
		Kind:            "edge",
		InputDisplay:    "SortTasks(nil), LowerBound([], 5), LowerBound([5], 4/5/6)",
		ExpectedDisplay: "[], 0, (0, 0, 1)",
	}, func() (string, error) {
		if got := SortTasks(nil); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("SortTasks(nil) phải rỗng, nhận %+v", got)
		}
		if got := SortTasks([]Task{}); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("SortTasks([]) phải rỗng, nhận %+v", got)
		}
		single := []Task{{Name: "one", Priority: 1, Duration: 1}}
		if got := SortTasks(single); !slices.Equal(got, single) {
			return testkit.MustJSON(got), fmt.Errorf("SortTasks 1 phần tử sai: %+v", got)
		}
		if got := LowerBound(nil, 5); got != 0 {
			return testkit.MustJSON(got), fmt.Errorf("LowerBound(nil, 5) phải là 0, nhận %d", got)
		}
		if got := LowerBound([]int{}, 0); got != 0 {
			return testkit.MustJSON(got), fmt.Errorf("LowerBound([], 0) phải là 0, nhận %d", got)
		}
		if LowerBound([]int{5}, 4) != 0 || LowerBound([]int{5}, 5) != 0 || LowerBound([]int{5}, 6) != 1 {
			return "", fmt.Errorf("LowerBound trên mảng 1 phần tử [5] trả kết quả sai")
		}
		return "ok", nil
	})

	runPerf(t)
}
