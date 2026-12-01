package lrucache

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"needcode/content/testkit"
)

type cacheOp struct {
	Op    string `json:"op"`
	Key   int    `json:"key"`
	Value int    `json:"value,omitempty"`
}

func formatCacheOps(capacity int, ops []cacheOp) string {
	var parts []string
	for _, op := range ops {
		if op.Op == "put" {
			parts = append(parts, fmt.Sprintf("put(%d,%d)", op.Key, op.Value))
		} else {
			parts = append(parts, fmt.Sprintf("get(%d)", op.Key))
		}
	}
	return fmt.Sprintf("capacity=%d; %s", capacity, strings.Join(parts, ", "))
}

func execCacheOps(capacity int, ops []cacheOp) []int {
	cache := Constructor(capacity)
	out := make([]int, 0)
	for _, op := range ops {
		switch op.Op {
		case "put":
			cache.Put(op.Key, op.Value)
		case "get":
			out = append(out, cache.Get(op.Key))
		}
	}
	return out
}

func runLRUCase(t *testing.T, id, name, kind string, capacity int, ops []cacheOp, want []int) {
	t.Helper()
	inputDisplay := formatCacheOps(capacity, ops)
	expectedDisplay := testkit.MustJSON(want)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
	}, func() (string, error) {
		got := execCacheOps(capacity, ops)
		actual := testkit.MustJSON(got)
		if !slices.Equal(got, want) {
			return actual, fmt.Errorf("chuỗi kết quả Get sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runLRUCase(t, "sample-1", "Ví dụ 1: kịch bản chuẩn capacity = 2", "sample", 2, []cacheOp{
		{Op: "put", Key: 1, Value: 1},
		{Op: "put", Key: 2, Value: 2},
		{Op: "get", Key: 1},
		{Op: "put", Key: 3, Value: 3},
		{Op: "get", Key: 2},
		{Op: "put", Key: 4, Value: 4},
		{Op: "get", Key: 1},
		{Op: "get", Key: 3},
		{Op: "get", Key: 4},
	}, []int{1, -1, -1, 3, 4})

	runLRUCase(t, "sample-2", "Ví dụ 2: sức chứa tối thiểu capacity = 1", "sample", 1, []cacheOp{
		{Op: "put", Key: 1, Value: 10},
		{Op: "get", Key: 1},
		{Op: "put", Key: 2, Value: 20},
		{Op: "get", Key: 1},
		{Op: "get", Key: 2},
	}, []int{10, -1, 20})
}

func TestAll(t *testing.T) {
	TestSample(t)

	runLRUCase(t, "edge-update-refreshes", "Cập nhật khóa cũ phải làm mới vị trí MRU", "edge", 2, []cacheOp{
		{Op: "put", Key: 1, Value: 1},
		{Op: "put", Key: 2, Value: 2},
		{Op: "put", Key: 1, Value: 10},
		{Op: "put", Key: 3, Value: 3},
		{Op: "get", Key: 2},
		{Op: "get", Key: 1},
		{Op: "get", Key: 3},
	}, []int{-1, 10, 3})

	runLRUCase(t, "edge-cap1-update", "Cập nhật cùng khóa khi capacity = 1", "edge", 1, []cacheOp{
		{Op: "put", Key: 5, Value: 50},
		{Op: "put", Key: 5, Value: 55},
		{Op: "get", Key: 5},
		{Op: "put", Key: 6, Value: 60},
		{Op: "get", Key: 5},
		{Op: "get", Key: 6},
	}, []int{55, -1, 60})

	runLRUCase(t, "edge-zero-kv", "Khóa và giá trị bằng 0 không nhầm với rỗng", "edge", 2, []cacheOp{
		{Op: "get", Key: 0},
		{Op: "put", Key: 0, Value: 0},
		{Op: "get", Key: 0},
		{Op: "put", Key: 1, Value: 0},
		{Op: "get", Key: 0},
		{Op: "get", Key: 1},
	}, []int{-1, 0, 0, 0})

	runLRUCase(t, "hidden-reinsert", "Chèn lại khóa từng bị loại và kiểm tra thứ tự đuổi", "hidden", 3, []cacheOp{
		{Op: "put", Key: 1, Value: 1},
		{Op: "put", Key: 2, Value: 2},
		{Op: "put", Key: 3, Value: 3},
		{Op: "get", Key: 1},
		{Op: "put", Key: 4, Value: 4},
		{Op: "get", Key: 2},
		{Op: "put", Key: 2, Value: 200},
		{Op: "get", Key: 3},
		{Op: "get", Key: 2},
		{Op: "get", Key: 4},
		{Op: "get", Key: 1},
	}, []int{1, -1, -1, 200, 4, 1})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Capacity int       `json:"capacity"`
		Ops      []cacheOp `json:"ops"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.Capacity < 1 || in.Capacity > 30000 {
		t.Fatalf("capacity phải nằm trong [1, 30000], nhận %d", in.Capacity)
	}
	if len(in.Ops) > 100000 {
		t.Fatalf("số lượng thao tác không được vượt quá 100000, nhận %d", len(in.Ops))
	}
	for i, op := range in.Ops {
		if op.Op != "put" && op.Op != "get" {
			t.Fatalf("thao tác ops[%d].op phải là \"put\" hoặc \"get\", nhận %q", i, op.Op)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := execCacheOps(in.Capacity, in.Ops)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runLRUCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Capacity, in.Ops, want)
}
