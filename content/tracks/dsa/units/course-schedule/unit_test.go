package courseschedule

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func clonePairs(pairs [][]int) [][]int {
	out := make([][]int, len(pairs))
	for i := range pairs {
		out[i] = slices.Clone(pairs[i])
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
		id         string
		name       string
		numCourses int
		prereqs    [][]int
		want       bool
	}{
		{
			id:         "sample-1",
			name:       "Ví dụ 1: 2 môn không có chu trình",
			numCourses: 2,
			prereqs:    [][]int{{1, 0}},
			want:       true,
		},
		{
			id:         "sample-2",
			name:       "Ví dụ 2: 2 môn phụ thuộc vòng lẫn nhau",
			numCourses: 2,
			prereqs:    [][]int{{1, 0}, {0, 1}},
			want:       false,
		},
	}

	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("numCourses=%d, prerequisites=%s", tc.numCourses, testkit.MustJSON(tc.prereqs)),
			ExpectedDisplay: fmt.Sprintf("%v", tc.want),
		}, func() (string, error) {
			got := canFinish(tc.numCourses, clonePairs(tc.prereqs))
			return fmt.Sprintf("%v", got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id         string
		name       string
		kind       string
		numCourses int
		prereqs    [][]int
		want       bool
	}{
		{
			id:         "edge-no-prereqs",
			name:       "Không có ràng buộc tiên quyết nào",
			kind:       "edge",
			numCourses: 5,
			prereqs:    [][]int{},
			want:       true,
		},
		{
			id:         "edge-self-loop",
			name:       "Môn học tự phụ thuộc chính nó (self-loop)",
			kind:       "edge",
			numCourses: 3,
			prereqs:    [][]int{{1, 1}},
			want:       false,
		},
		{
			id:         "hidden-diamond-dag",
			name:       "Đồ thị hình thoi DAG không phải là chu trình có hướng",
			kind:       "hidden",
			numCourses: 4,
			prereqs:    [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}},
			want:       true,
		},
		{
			id:         "hidden-disconnected-cycle",
			name:       "Đồ thị rời rạc có một thành phần chứa chu trình",
			kind:       "hidden",
			numCourses: 5,
			prereqs:    [][]int{{1, 0}, {3, 2}, {4, 3}, {2, 4}},
			want:       false,
		},
		{
			id:         "hidden-duplicate-edge",
			name:       "Cạnh tiên quyết lặp lại trên DAG hợp lệ",
			kind:       "hidden",
			numCourses: 3,
			prereqs:    [][]int{{1, 0}, {1, 0}, {2, 1}},
			want:       true,
		},
		{
			id:         "hidden-4-cycle",
			name:       "Chu trình độ dài 4 khép kín",
			kind:       "hidden",
			numCourses: 4,
			prereqs:    [][]int{{1, 0}, {2, 1}, {3, 2}, {0, 3}},
			want:       false,
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("numCourses=%d, prerequisites=%s", tc.numCourses, testkit.MustJSON(tc.prereqs)),
			ExpectedDisplay: fmt.Sprintf("%v", tc.want),
		}, func() (string, error) {
			got := canFinish(tc.numCourses, clonePairs(tc.prereqs))
			return fmt.Sprintf("%v", got), checkBool(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		NumCourses    int     `json:"numCourses"`
		Prerequisites [][]int `json:"prerequisites"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.NumCourses < 1 || in.NumCourses > 100000 {
		t.Fatalf("numCourses phải nằm trong [1, 100000], nhận %d", in.NumCourses)
	}
	if len(in.Prerequisites) > 200000 {
		t.Fatalf("số lượng prerequisites không được vượt quá 200000, nhận %d", len(in.Prerequisites))
	}
	for i, p := range in.Prerequisites {
		if len(p) != 2 {
			t.Fatalf("phần tử prerequisites[%d] phải có đúng 2 phần tử, nhận %v", i, p)
		}
		if p[0] < 0 || p[0] >= in.NumCourses || p[1] < 0 || p[1] >= in.NumCourses {
			t.Fatalf("cạnh prerequisites[%d]=%v nằm ngoài phạm vi [0, %d)", i, p, in.NumCourses)
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := canFinish(in.NumCourses, clonePairs(in.Prerequisites))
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
		InputDisplay:    fmt.Sprintf("numCourses=%d, prerequisites=%s", in.NumCourses, testkit.MustJSON(in.Prerequisites)),
		ExpectedDisplay: fmt.Sprintf("%v", want),
	}, func() (string, error) {
		got := canFinish(in.NumCourses, clonePairs(in.Prerequisites))
		return fmt.Sprintf("%v", got), checkBool(got, want)
	})
}
