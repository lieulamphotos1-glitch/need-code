package findmedianfromdatastream

import (
	"fmt"
	"math"
	"os"
	"testing"

	"needcode/content/testkit"
)

func floatPtr(v float64) *float64 {
	return &v
}

func validateOps(ops []string, args [][]int) error {
	if len(ops) < 1 || len(ops) > 100000 {
		return fmt.Errorf("số thao tác phải nằm trong [1, 100000], nhận %d", len(ops))
	}
	if len(ops) != len(args) {
		return fmt.Errorf("số phần tử ops (%d) phải bằng số phần tử args (%d)", len(ops), len(args))
	}
	count := 0
	for i, op := range ops {
		switch op {
		case "MedianFinder":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (MedianFinder) không nhận tham số", i)
			}
			count = 0
		case "addNum":
			if len(args[i]) != 1 {
				return fmt.Errorf("lệnh thứ %d (addNum) cần đúng 1 tham số", i)
			}
			count++
		case "findMedian":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (findMedian) không nhận tham số", i)
			}
			if count == 0 {
				return fmt.Errorf("lệnh thứ %d (findMedian) không thể gọi khi chưa có phần tử nào", i)
			}
		default:
			return fmt.Errorf("lệnh không được hỗ trợ tại vị trí %d: %q", i, op)
		}
	}
	return nil
}

func executeMedianFinder(ops []string, args [][]int) []*float64 {
	mf := Constructor()
	out := make([]*float64, len(ops))
	for i, op := range ops {
		switch op {
		case "MedianFinder":
			mf = Constructor()
		case "addNum":
			mf.AddNum(args[i][0])
		case "findMedian":
			v := mf.FindMedian()
			out[i] = &v
		}
	}
	return out
}

func checkMedianValue(got, want float64) error {
	if math.IsNaN(got) || math.IsInf(got, 0) {
		return fmt.Errorf("giá trị trung vị không hợp lệ: %v", got)
	}
	if math.Abs(got-want) > 1e-5 {
		return fmt.Errorf("trung vị không khớp: nhận %.5f, kỳ vọng %.5f", got, want)
	}
	return nil
}

func checkOpResults(got, want []*float64) error {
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
		if err := checkMedianValue(*got[i], *want[i]); err != nil {
			return fmt.Errorf("tại thao tác %d: %w", i, err)
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	ops := []string{"MedianFinder", "addNum", "addNum", "findMedian", "addNum", "findMedian"}
	args := [][]int{{}, {1}, {2}, {}, {3}, {}}
	want := []*float64{nil, nil, nil, floatPtr(1.5), nil, floatPtr(2.0)}

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-1",
		Name:            "Ví dụ 1: thêm 1, 2, truy vấn 1.5, thêm 3, truy vấn 2.0",
		Kind:            "sample",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(ops), testkit.MustJSON(args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeMedianFinder(ops, args)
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
		want []*float64
	}{
		{
			id:   "edge-single",
			name: "Chỉ có một phần tử duy nhất",
			kind: "edge",
			ops:  []string{"MedianFinder", "addNum", "findMedian"},
			args: [][]int{{}, {42}, {}},
			want: []*float64{nil, nil, floatPtr(42.0)},
		},
		{
			id:   "edge-all-negative",
			name: "Dãy toàn số âm giảm dần liên tục",
			kind: "edge",
			ops:  []string{"MedianFinder", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian"},
			args: [][]int{{}, {-1}, {}, {-2}, {}, {-3}, {}, {-4}, {}, {-5}, {}},
			want: []*float64{nil, nil, floatPtr(-1.0), nil, floatPtr(-1.5), nil, floatPtr(-2.0), nil, floatPtr(-2.5), nil, floatPtr(-3.0)},
		},
		{
			id:   "edge-duplicates",
			name: "Nhiều giá trị trùng nhau liên tiếp quanh trung vị",
			kind: "edge",
			ops:  []string{"MedianFinder", "addNum", "addNum", "findMedian", "addNum", "addNum", "findMedian", "addNum", "addNum", "findMedian"},
			args: [][]int{{}, {5}, {5}, {}, {5}, {5}, {}, {1}, {9}, {}},
			want: []*float64{nil, nil, nil, floatPtr(5.0), nil, nil, floatPtr(5.0), nil, nil, floatPtr(5.0)},
		},
		{
			id:   "edge-alternating-extremes",
			name: "Xen kẽ giá trị cực âm và cực dương",
			kind: "edge",
			ops:  []string{"MedianFinder", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian"},
			args: [][]int{{}, {-100000}, {}, {100000}, {}, {-100000}, {}, {100000}, {}, {0}, {}},
			want: []*float64{nil, nil, floatPtr(-100000.0), nil, floatPtr(0.0), nil, floatPtr(-100000.0), nil, floatPtr(0.0), nil, floatPtr(0.0)},
		},
		{
			id:   "hidden-rebalance-both-sides",
			name: "Kích hoạt cân bằng liên tục từ cả hai phía Heap",
			kind: "hidden",
			ops: []string{
				"MedianFinder",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
				"addNum", "findMedian",
			},
			args: [][]int{
				{},
				{6}, {},
				{10}, {},
				{2}, {},
				{6}, {},
				{5}, {},
				{0}, {},
				{6}, {},
				{3}, {},
				{1}, {},
				{0}, {},
				{0}, {},
			},
			want: []*float64{
				nil,
				nil, floatPtr(6.0),
				nil, floatPtr(8.0),
				nil, floatPtr(6.0),
				nil, floatPtr(6.0),
				nil, floatPtr(6.0),
				nil, floatPtr(5.5),
				nil, floatPtr(6.0),
				nil, floatPtr(5.5),
				nil, floatPtr(5.0),
				nil, floatPtr(4.0),
				nil, floatPtr(3.0),
			},
		},
		{
			id:   "hidden-reinit",
			name: "Khởi tạo lại MedianFinder sạch giữa chuỗi lệnh",
			kind: "hidden",
			ops:  []string{"MedianFinder", "addNum", "addNum", "findMedian", "MedianFinder", "addNum", "findMedian"},
			args: [][]int{{}, {100}, {200}, {}, {}, {7}, {}},
			want: []*float64{nil, nil, nil, floatPtr(150.0), nil, nil, floatPtr(7.0)},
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
			got := executeMedianFinder(tc.ops, tc.args)
			return testkit.MustJSON(got), checkOpResults(got, tc.want)
		})
	}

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
		ans := executeMedianFinder(in.Ops, in.Args)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []*float64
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
		got := executeMedianFinder(in.Ops, in.Args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}
