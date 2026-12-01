package kclosestpointstoorigin

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func clonePoints(points [][]int) [][]int {
	out := make([][]int, len(points))
	for i, p := range points {
		out[i] = []int{p[0], p[1]}
	}
	return out
}

func checkKClosest(got, want [][]int) error {
	if len(got) != len(want) {
		return fmt.Errorf("cần trả về đúng %d điểm, nhận %d (%v)", len(want), len(got), got)
	}
	for i, p := range got {
		if len(p) != 2 {
			return fmt.Errorf("điểm tại vị trí %d không hợp lệ (cần đúng 2 tọa độ [x, y]): %v", i, p)
		}
	}
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("tập điểm không khớp (thứ tự ngoài bất kỳ nhưng tọa độ [x, y] phải chính xác): nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestCheckerRejectsTransposedCoordinate(t *testing.T) {
	if testkit.EqualUnordered([][]int{{0, 4}}, [][]int{{4, 0}}) {
		t.Fatalf("testkit.EqualUnordered không được chấp nhận tọa độ hoán vị [0, 4] thay cho [4, 0]")
	}
	if err := checkKClosest([][]int{{0, 4}}, [][]int{{4, 0}}); err == nil {
		t.Fatalf("checkKClosest phải từ chối tọa độ hoán vị [0, 4] khi kỳ vọng [4, 0]")
	}
	if err := checkKClosest([][]int{{-2, 4}, {3, 3}}, [][]int{{3, 3}, {-2, 4}}); err != nil {
		t.Fatalf("checkKClosest phải chấp nhận thứ tự liệt kê ngoài khác nhau khi đúng cặp tọa độ: %v", err)
	}
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		points [][]int
		k      int
		want   [][]int
	}{
		{"sample-1", "Ví dụ 1: chọn 1 điểm gần gốc nhất", [][]int{{1, 3}, {-2, 2}}, 1, [][]int{{-2, 2}}},
		{"sample-2", "Ví dụ 2: chọn 2 điểm gần gốc nhất", [][]int{{3, 3}, {5, -1}, {-2, 4}}, 2, [][]int{{3, 3}, {-2, 4}}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("points=%s, k=%d", testkit.MustJSON(tc.points), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := kClosest(clonePoints(tc.points), tc.k)
			return testkit.MustJSON(got), checkKClosest(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		points [][]int
		k      int
		want   [][]int
	}{
		{"edge-single", "Một điểm duy nhất tại gốc tọa độ", "edge", [][]int{{0, 0}}, 1, [][]int{{0, 0}}},
		{"edge-k-equals-n", "k bằng đúng tổng số điểm", "edge", [][]int{{4, 0}, {-1, -2}, {0, 3}}, 3, [][]int{{4, 0}, {-1, -2}, {0, 3}}},
		{"edge-asymmetric-axis", "Điểm bất đối xứng trên trục [4, 0] không được nhầm với [0, 4]", "edge", [][]int{{4, 0}, {5, 5}, {1, 2}}, 2, [][]int{{1, 2}, {4, 0}}},
		{"edge-duplicate-points", "Nhiều điểm trùng tọa độ gần gốc", "edge", [][]int{{1, 2}, {6, 7}, {1, 2}, {-5, -5}}, 2, [][]int{{1, 2}, {1, 2}}},
		{"hidden-negative-quadrants", "Điểm phân bố đều ở cả bốn góc phần tư", "hidden", [][]int{{-5, 4}, {-6, -5}, {4, 6}, {2, -2}, {0, 1}}, 3, [][]int{{0, 1}, {2, -2}, {-5, 4}}},
		{"hidden-large-coords", "Tọa độ lớn gần biên 10^4 kiểm tra bình phương không tràn", "hidden", [][]int{{10000, 10000}, {-9999, 9998}, {10000, -9999}, {-5000, 5000}, {0, -7000}}, 2, [][]int{{0, -7000}, {-5000, 5000}}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("points=%s, k=%d", testkit.MustJSON(tc.points), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := kClosest(clonePoints(tc.points), tc.k)
			return testkit.MustJSON(got), checkKClosest(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Points [][]int `json:"points"`
		K      int     `json:"k"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Points) < 1 || len(in.Points) > 200000 {
		t.Fatalf("số điểm phải nằm trong [1, 200000], nhận %d", len(in.Points))
	}
	for i, p := range in.Points {
		if len(p) != 2 {
			t.Fatalf("points[%d] phải gồm đúng 2 tọa độ [x, y], nhận %v", i, p)
		}
		if p[0] < -100000 || p[0] > 100000 || p[1] < -100000 || p[1] > 100000 {
			t.Fatalf("tọa độ points[%d] vượt phạm vi [-100000, 100000]: %v", i, p)
		}
	}
	if in.K < 1 || in.K > len(in.Points) {
		t.Fatalf("k phải nằm trong [1, %d], nhận %d", len(in.Points), in.K)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := kClosest(clonePoints(in.Points), in.K)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want [][]int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("points=%s, k=%d", testkit.MustJSON(in.Points), in.K),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := kClosest(clonePoints(in.Points), in.K)
		return testkit.MustJSON(got), checkKClosest(got, want)
	})
}
