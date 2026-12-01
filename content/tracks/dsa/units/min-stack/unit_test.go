package minstack

import (
	"fmt"
	"math"
	"os"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func intPtr(v int) *int {
	return &v
}

func validateOps(ops []string, args [][]int) error {
	if len(ops) < 1 || len(ops) > 100000 {
		return fmt.Errorf("số thao tác phải nằm trong [1, 100000], nhận %d", len(ops))
	}
	if len(ops) != len(args) {
		return fmt.Errorf("số phần tử ops (%d) phải bằng số phần tử args (%d)", len(ops), len(args))
	}
	depth := 0
	for i, op := range ops {
		switch op {
		case "MinStack":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (MinStack) không nhận tham số", i)
			}
			depth = 0
		case "push":
			if len(args[i]) != 1 {
				return fmt.Errorf("lệnh thứ %d (push) cần đúng 1 tham số", i)
			}
			depth++
		case "pop":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (pop) không nhận tham số", i)
			}
			if depth == 0 {
				return fmt.Errorf("lệnh thứ %d (pop) không thể gọi trên ngăn xếp rỗng", i)
			}
			depth--
		case "top", "getMin":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (%s) không nhận tham số", i, op)
			}
			if depth == 0 {
				return fmt.Errorf("lệnh thứ %d (%s) không thể gọi trên ngăn xếp rỗng", i, op)
			}
		default:
			return fmt.Errorf("lệnh không được hỗ trợ tại vị trí %d: %q", i, op)
		}
	}
	return nil
}

func executeMinStack(ops []string, args [][]int) []*int {
	ms := Constructor()
	out := make([]*int, len(ops))
	for i, op := range ops {
		switch op {
		case "MinStack":
			ms = Constructor()
		case "push":
			ms.Push(args[i][0])
		case "pop":
			ms.Pop()
		case "top":
			v := ms.Top()
			out[i] = &v
		case "getMin":
			v := ms.GetMin()
			out[i] = &v
		}
	}
	return out
}

func checkOpResults(got, want []*int) error {
	if len(got) != len(want) {
		return fmt.Errorf("độ dài kết quả không khớp: nhận %d, kỳ vọng %d", len(got), len(want))
	}
	for i := range want {
		if got[i] == nil && want[i] == nil {
			continue
		}
		if got[i] == nil || want[i] == nil {
			return fmt.Errorf("sai khác tại thao tác %d: nhận %s, kỳ vọng %s", i, testkit.MustJSON(got[i]), testkit.MustJSON(want[i]))
		}
		if *got[i] != *want[i] {
			return fmt.Errorf("sai giá trị tại thao tác %d: nhận %d, kỳ vọng %d", i, *got[i], *want[i])
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	ops := []string{"MinStack", "push", "push", "push", "getMin", "pop", "top", "getMin"}
	args := [][]int{{}, {-2}, {0}, {-3}, {}, {}, {}, {}}
	want := []*int{nil, nil, nil, nil, intPtr(-3), nil, intPtr(0), intPtr(-2)}

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-1",
		Name:            "Ví dụ 1: chuỗi push, getMin, pop, top cơ bản",
		Kind:            "sample",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(ops), testkit.MustJSON(args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeMinStack(ops, args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		ops  []string
		args [][]int
		want []*int
	}{
		{
			id:   "edge-duplicate-min",
			name: "Nhiều giá trị nhỏ nhất trùng nhau liên tiếp",
			kind: "edge",
			ops:  []string{"MinStack", "push", "push", "push", "getMin", "pop", "getMin", "pop", "getMin"},
			args: [][]int{{}, {0}, {1}, {0}, {}, {}, {}, {}, {}},
			want: []*int{nil, nil, nil, nil, intPtr(0), nil, intPtr(0), nil, intPtr(0)},
		},
		{
			id:   "edge-int32-extremes",
			name: "Giá trị cực trị biên int32",
			kind: "edge",
			ops:  []string{"MinStack", "push", "push", "getMin", "top", "pop", "getMin", "top"},
			args: [][]int{{}, {math.MaxInt32}, {math.MinInt32}, {}, {}, {}, {}, {}},
			want: []*int{nil, nil, nil, intPtr(math.MinInt32), intPtr(math.MinInt32), nil, intPtr(math.MaxInt32), intPtr(math.MaxInt32)},
		},
		{
			id:   "edge-empty-then-reuse",
			name: "Làm rỗng hoàn toàn rồi tái sử dụng ngăn xếp",
			kind: "edge",
			ops:  []string{"MinStack", "push", "pop", "push", "getMin", "push", "getMin", "pop", "getMin"},
			args: [][]int{{}, {5}, {}, {10}, {}, {3}, {}, {}, {}},
			want: []*int{nil, nil, nil, nil, intPtr(10), nil, intPtr(3), nil, intPtr(10)},
		},
		{
			id:   "hidden-interleaved",
			name: "Xen kẽ tăng giảm và kiểm tra từng mức khôi phục",
			kind: "hidden",
			ops:  []string{"MinStack", "push", "push", "push", "push", "push", "getMin", "pop", "getMin", "pop", "top", "getMin", "pop", "getMin"},
			args: [][]int{{}, {10}, {7}, {7}, {4}, {9}, {}, {}, {}, {}, {}, {}, {}, {}},
			want: []*int{nil, nil, nil, nil, nil, nil, intPtr(4), nil, intPtr(4), nil, intPtr(7), intPtr(7), nil, intPtr(7)},
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(tc.ops), testkit.MustJSON(tc.args)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := executeMinStack(tc.ops, tc.args)
			return testkit.MustJSON(got), checkOpResults(got, tc.want)
		})
	}

	// Kịch bản dài 6000 thao tác kiểm tra tính đúng đắn liên tục của GetMin và Top.
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-long-sequence",
		Name:            "Chuỗi 6000 thao tác push/pop/getMin kiểm tra bền vững",
		Kind:            "hidden",
		InputDisplay:    "2000 lần push giảm dần, 2000 lần đối chiếu top/getMin, 2000 lần pop",
		ExpectedDisplay: "mọi truy vấn top và getMin khớp tuyệt đối",
	}, func() (string, error) {
		ms := Constructor()
		const steps = 2000
		for i := steps; i >= 1; i-- {
			ms.Push(i)
			if gotMin := ms.GetMin(); gotMin != i {
				return fmt.Sprintf("getMin=%d tại bước đẩy %d", gotMin, i), fmt.Errorf("kỳ vọng getMin=%d, nhận %d", i, gotMin)
			}
			if gotTop := ms.Top(); gotTop != i {
				return fmt.Sprintf("top=%d tại bước đẩy %d", gotTop, i), fmt.Errorf("kỳ vọng top=%d, nhận %d", i, gotTop)
			}
		}
		for i := 1; i < steps; i++ {
			ms.Pop()
			wantVal := i + 1
			if gotMin := ms.GetMin(); gotMin != wantVal {
				return fmt.Sprintf("getMin=%d sau pop thứ %d", gotMin, i), fmt.Errorf("kỳ vọng getMin=%d, nhận %d", wantVal, gotMin)
			}
		}
		return "khớp toàn bộ 6000 thao tác", nil
	})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Ops  []string `json:"ops"`
		Args [][]int  `json:"args"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if err := validateOps(in.Ops, in.Args); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := executeMinStack(in.Ops, in.Args)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []*int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(in.Ops), testkit.MustJSON(in.Args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeMinStack(in.Ops, in.Args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}
