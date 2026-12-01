package linkedlistcycle

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/ds"
	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runCycleCase(t *testing.T, id, name, kind string, vals []int, pos int, want bool) {
	t.Helper()
	head := ds.BuildCyclicList(vals, pos)
	// ds.FormatList sử dụng duyệt có giới hạn (ListToSliceBounded) nên không bao giờ treo trên danh sách có chu trình.
	inputDisplay := fmt.Sprintf("head=%s, pos=%d", ds.FormatList(head), pos)
	expectedDisplay := fmt.Sprintf("%v", want)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
	}, func() (string, error) {
		got := hasCycle(head)
		actual := fmt.Sprintf("%v", got)
		if got != want {
			return actual, fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runCycleCase(t, "sample-1", "Ví dụ 1: chu trình nối về chỉ số 1", "sample", []int{3, 2, 0, -4}, 1, true)
	runCycleCase(t, "sample-2", "Ví dụ 2: chu trình 2 nút nối về đầu", "sample", []int{1, 2}, 0, true)
	runCycleCase(t, "sample-3", "Ví dụ 3: 1 nút không có chu trình", "sample", []int{1}, -1, false)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runCycleCase(t, "edge-empty", "Danh sách rỗng (nil)", "edge", []int{}, -1, false)
	runCycleCase(t, "edge-self-loop", "Một nút tự trỏ về chính nó", "edge", []int{7}, 0, true)
	runCycleCase(t, "hidden-tail-self-loop", "Nút cuối tự trỏ về chính nó", "hidden", []int{1, 2, 3, 4}, 3, true)
	runCycleCase(t, "hidden-dup-vals", "Nhiều nút trùng giá trị nhưng không có chu trình", "hidden", []int{1, 2, 1, 2, 1}, -1, false)

	longVals := make([]int, 100)
	for i := range longVals {
		longVals[i] = i + 1
	}
	runCycleCase(t, "hidden-long-cycle", "Danh sách 100 nút có chu trình tại chỉ số 40", "hidden", longVals, 40, true)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Head []int `json:"head"`
		Pos  *int  `json:"pos"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Head) > 100000 {
		t.Fatalf("độ dài danh sách không được vượt quá 100000, nhận %d", len(in.Head))
	}
	pos := -1
	if in.Pos != nil {
		pos = *in.Pos
	}
	if len(in.Head) == 0 && pos != -1 {
		t.Fatalf("danh sách rỗng phải có pos = -1, nhận %d", pos)
	}
	if len(in.Head) > 0 && (pos < -1 || pos >= len(in.Head)) {
		t.Fatalf("pos phải nằm trong [-1, %d], nhận %d", len(in.Head)-1, pos)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := hasCycle(ds.BuildCyclicList(in.Head, pos))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runCycleCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Head, pos, want)
}
