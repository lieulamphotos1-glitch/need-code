package floodfill

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneMatrix(m [][]int) [][]int {
	out := make([][]int, len(m))
	for i := range m {
		out[i] = slices.Clone(m[i])
	}
	return out
}

func checkMatrix(got, want [][]int) error {
	if len(got) != len(want) {
		return fmt.Errorf("số hàng không khớp: nhận %d, kỳ vọng %d", len(got), len(want))
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			return fmt.Errorf("hàng %d không khớp: nhận %v, kỳ vọng %v", i, got[i], want[i])
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id    string
		name  string
		image [][]int
		sr    int
		sc    int
		color int
		want  [][]int
	}{
		{
			id:    "sample-1",
			name:  "Ví dụ 1: tô loang 4 hướng bỏ qua ô góc chéo",
			image: [][]int{{1, 1, 1}, {1, 1, 0}, {1, 0, 1}},
			sr:    1,
			sc:    1,
			color: 2,
			want:  [][]int{{2, 2, 2}, {2, 2, 0}, {2, 0, 1}},
		},
		{
			id:    "sample-2",
			name:  "Ví dụ 2: màu mới trùng màu gốc không được lặp vô hạn",
			image: [][]int{{0, 0, 0}, {0, 0, 0}},
			sr:    0,
			sc:    0,
			color: 0,
			want:  [][]int{{0, 0, 0}, {0, 0, 0}},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("image=%s, sr=%d, sc=%d, color=%d", testkit.MustJSON(tc.image), tc.sr, tc.sc, tc.color),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := floodFill(cloneMatrix(tc.image), tc.sr, tc.sc, tc.color)
			return testkit.MustJSON(got), checkMatrix(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id    string
		name  string
		kind  string
		image [][]int
		sr    int
		sc    int
		color int
		want  [][]int
	}{
		{
			id:    "edge-single",
			name:  "Lưới một ô duy nhất",
			kind:  "edge",
			image: [][]int{{5}},
			sr:    0,
			sc:    0,
			color: 9,
			want:  [][]int{{9}},
		},
		{
			id:    "edge-same-color-nonzero",
			name:  "Màu gốc khác 0 trùng màu mới",
			kind:  "edge",
			image: [][]int{{3, 3}, {3, 1}},
			sr:    0,
			sc:    0,
			color: 3,
			want:  [][]int{{3, 3}, {3, 1}},
		},
		{
			id:    "hidden-diagonal-isolated",
			name:  "Các ô trùng màu nối chéo không bị đổi màu",
			kind:  "hidden",
			image: [][]int{{1, 0, 1}, {0, 1, 0}, {1, 0, 1}},
			sr:    1,
			sc:    1,
			color: 7,
			want:  [][]int{{1, 0, 1}, {0, 7, 0}, {1, 0, 1}},
		},
		{
			id:    "hidden-full-rect",
			name:  "Tô toàn bộ lưới chữ nhật cùng màu",
			kind:  "hidden",
			image: [][]int{{4, 4, 4, 4}, {4, 4, 4, 4}, {4, 4, 4, 4}},
			sr:    2,
			sc:    3,
			color: 1,
			want:  [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}},
		},
		{
			id:   "hidden-u-corridor",
			name: "Hành lang hình chữ U vòng quanh vật cản",
			kind: "hidden",
			image: [][]int{
				{2, 2, 2, 2},
				{0, 0, 0, 2},
				{2, 2, 2, 2},
				{2, 0, 0, 0},
			},
			sr:    0,
			sc:    0,
			color: 8,
			want: [][]int{
				{8, 8, 8, 8},
				{0, 0, 0, 8},
				{8, 8, 8, 8},
				{8, 0, 0, 0},
			},
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("image=%s, sr=%d, sc=%d, color=%d", testkit.MustJSON(tc.image), tc.sr, tc.sc, tc.color),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := floodFill(cloneMatrix(tc.image), tc.sr, tc.sc, tc.color)
			return testkit.MustJSON(got), checkMatrix(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Image [][]int `json:"image"`
		SR    int     `json:"sr"`
		SC    int     `json:"sc"`
		Color int     `json:"color"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Image) == 0 || len(in.Image) > 200 || len(in.Image[0]) == 0 || len(in.Image[0]) > 200 {
		t.Fatalf("kích thước image phải nằm trong [1, 200] x [1, 200]")
	}
	cols := len(in.Image[0])
	for i, row := range in.Image {
		if len(row) != cols {
			t.Fatalf("hàng %d có độ dài %d khác số cột %d", i, len(row), cols)
		}
	}
	if in.SR < 0 || in.SR >= len(in.Image) || in.SC < 0 || in.SC >= cols {
		t.Fatalf("tọa độ (sr=%d, sc=%d) nằm ngoài kích thước lưới %dx%d", in.SR, in.SC, len(in.Image), cols)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := floodFill(cloneMatrix(in.Image), in.SR, in.SC, in.Color)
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
		InputDisplay:    fmt.Sprintf("image=%s, sr=%d, sc=%d, color=%d", testkit.MustJSON(in.Image), in.SR, in.SC, in.Color),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := floodFill(cloneMatrix(in.Image), in.SR, in.SC, in.Color)
		return testkit.MustJSON(got), checkMatrix(got, want)
	})
}
