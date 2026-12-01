package meetingroomsii

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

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

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id        string
		name      string
		intervals [][]int
		want      int
	}{
		{"sample-1", "Ví dụ 1: cần 2 phòng cho lịch chồng lấn", [][]int{{0, 30}, {5, 10}, {15, 20}}, 2},
		{"sample-2", "Ví dụ 2: hai cuộc họp rời nhau chỉ cần 1 phòng", [][]int{{7, 10}, {2, 4}}, 1},
		{"sample-3", "Ví dụ 3: hai cuộc họp chạm biên tái sử dụng 1 phòng", [][]int{{0, 8}, {8, 10}}, 1},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := minMeetingRooms(cloneIntervals(tc.intervals))
			return testkit.MustJSON(got), checkInt(got, tc.want)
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
		want      int
	}{
		{"edge-empty", "Danh sách rỗng cần 0 phòng", "edge", [][]int{}, 0},
		{"edge-single", "Một cuộc họp duy nhất cần 1 phòng", "edge", [][]int{{5, 10}}, 1},
		{"edge-all-same", "Bốn cuộc họp trùng hệt khung giờ", "edge", [][]int{{1, 5}, {1, 5}, {1, 5}, {1, 5}}, 4},
		{"edge-nested-peak", "Các cuộc họp lồng nhau nhiều tầng", "edge", [][]int{{1, 10}, {2, 9}, {3, 8}, {4, 7}}, 4},
		{"hidden-touching-reuse", "Nhiều cuộc họp kết thúc và bắt đầu cùng mốc thời gian", "hidden", [][]int{{0, 5}, {0, 5}, {5, 10}, {5, 10}, {10, 15}}, 2},
		{"hidden-staggered-peak", "Đỉnh chồng lấn 3 phòng ở giữa danh sách chưa sắp xếp", "hidden", [][]int{{13, 15}, {1, 13}, {6, 9}, {2, 14}, {15, 20}}, 3},
		{"hidden-sequential", "Chuỗi cuộc họp nối đuôi nhau chưa sắp xếp", "hidden", [][]int{{20, 25}, {0, 5}, {10, 15}, {5, 10}, {15, 20}}, 1},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(tc.intervals)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := minMeetingRooms(cloneIntervals(tc.intervals))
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
		ans := minMeetingRooms(cloneIntervals(in.Intervals))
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
		InputDisplay:    fmt.Sprintf("intervals=%s", testkit.MustJSON(in.Intervals)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := minMeetingRooms(cloneIntervals(in.Intervals))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
