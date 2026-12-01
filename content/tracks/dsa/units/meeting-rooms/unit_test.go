package meetingrooms

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneIntervals(in [][]int) [][]int {
	if in == nil {
		return nil
	}
	out := make([][]int, len(in))
	for i, iv := range in {
		out[i] = slices.Clone(iv)
	}
	return out
}

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id        string
		name      string
		intervals [][]int
		want      bool
	}{
		{"sample-1", "Ví dụ 1: có cuộc họp chồng lấn", [][]int{{0, 30}, {5, 10}, {15, 20}}, false},
		{"sample-2", "Ví dụ 2: hai cuộc họp rời nhau chưa sắp xếp", [][]int{{7, 10}, {2, 4}}, true},
		{"sample-3", "Ví dụ 3: hai cuộc họp chạm biên không xung đột", [][]int{{0, 8}, {8, 10}}, true},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canAttendMeetings(cloneIntervals(tc.intervals))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id        string
		name      string
		kind      string
		intervals [][]int
		want      bool
	}{
		{"edge-empty", "Danh sách rỗng", "edge", [][]int{}, true},
		{"edge-single", "Một cuộc họp duy nhất", "edge", [][]int{{5, 10}}, true},
		{"edge-same-start", "Hai cuộc họp cùng thời điểm bắt đầu", "edge", [][]int{{1, 5}, {1, 3}}, false},
		{"edge-nested", "Một cuộc họp nằm gọn bên trong cuộc họp khác", "edge", [][]int{{1, 20}, {5, 10}}, false},
		{"hidden-touching-chain", "Chuỗi nhiều cuộc họp nối tiếp chạm biên chưa sắp xếp", "hidden", [][]int{{10, 15}, {0, 5}, {15, 20}, {5, 10}}, true},
		{"hidden-conflict-tail", "Xung đột xuất hiện ở cặp cuối cùng sau khi sắp xếp", "hidden", [][]int{{12, 16}, {1, 4}, {4, 8}, {8, 13}}, false},
		{"hidden-large-coords", "Tọa độ thời gian lớn chạm biên", "hidden", [][]int{{500000, 1000000}, {0, 500000}}, true},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canAttendMeetings(cloneIntervals(tc.intervals))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Intervals [][]int `json:"intervals"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Intervals) > 200000 {
		t.Fatalf("số lượng cuộc họp không được vượt quá 200000, nhận %d", len(in.Intervals))
	}
	for i, iv := range in.Intervals {
		if len(iv) != 2 || iv[0] >= iv[1] {
			t.Fatalf("intervals[%d] phải có đúng 2 phần tử với start < end, nhận %v", i, iv)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := canAttendMeetings(cloneIntervals(in.Intervals))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(in.Intervals)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := canAttendMeetings(cloneIntervals(in.Intervals))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
