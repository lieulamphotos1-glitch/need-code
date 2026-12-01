package gasstation

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		gas  []int
		cost []int
		want int
	}{
		{"sample-1", "Ví dụ 1: xuất phát tại trạm 3 đi trọn vòng", []int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2}, 3},
		{"sample-2", "Ví dụ 2: tổng xăng nhỏ hơn tổng chi phí", []int{2, 3, 4}, []int{3, 4, 3}, -1},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("gas=%s, cost=%s", testkit.MustJSON(tc.gas), testkit.MustJSON(tc.cost)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canCompleteCircuit(slices.Clone(tc.gas), slices.Clone(tc.cost))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		gas  []int
		cost []int
		want int
	}{
		{"edge-single-ok", "Một trạm duy nhất đủ xăng", "edge", []int{5}, []int{4}, 0},
		{"edge-single-fail", "Một trạm duy nhất thiếu xăng", "edge", []int{2}, []int{3}, -1},
		{"edge-single-zero", "Một trạm có gas và cost đều bằng 0", "edge", []int{0}, []int{0}, 0},
		{"hidden-start-zero", "Điểm xuất phát duy nhất tại trạm 0", "hidden", []int{5, 1, 2, 1}, []int{1, 2, 3, 3}, 0},
		{"hidden-start-last", "Điểm xuất phát duy nhất tại trạm cuối cùng", "hidden", []int{1, 1, 1, 0, 3}, []int{1, 1, 1, 2, 1}, 4},
		{"hidden-multi-reset", "Nhiều đoạn hụt xăng liên tiếp trước khi gặp trạm hợp lệ", "hidden", []int{2, 0, 2, 0, 4, 1}, []int{1, 3, 1, 3, 1, 0}, 4},
		{"hidden-deficit-by-one", "Tổng xăng thiếu đúng 1 đơn vị", "hidden", []int{5, 1, 2, 3, 4}, []int{4, 4, 1, 5, 2}, -1},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("gas=%s, cost=%s", testkit.MustJSON(tc.gas), testkit.MustJSON(tc.cost)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canCompleteCircuit(slices.Clone(tc.gas), slices.Clone(tc.cost))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Gas  []int `json:"gas"`
		Cost []int `json:"cost"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Gas) < 1 || len(in.Gas) > 200000 {
		t.Fatalf("độ dài gas phải nằm trong [1, 200000], nhận %d", len(in.Gas))
	}
	if len(in.Gas) != len(in.Cost) {
		t.Fatalf("độ dài gas (%d) phải bằng độ dài cost (%d)", len(in.Gas), len(in.Cost))
	}
	for i := range in.Gas {
		if in.Gas[i] < 0 || in.Cost[i] < 0 {
			t.Fatalf("gas[%d] và cost[%d] phải >= 0", i, i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := canCompleteCircuit(slices.Clone(in.Gas), slices.Clone(in.Cost))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("gas=%s, cost=%s", testkit.MustJSON(in.Gas), testkit.MustJSON(in.Cost)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := canCompleteCircuit(slices.Clone(in.Gas), slices.Clone(in.Cost))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
