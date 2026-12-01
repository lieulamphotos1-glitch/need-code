package uniquepaths

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkUniquePaths(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		m    int
		n    int
		want int
	}{
		{"sample-1", "Ví dụ 1: lưới 3 x 7", 3, 7, 28},
		{"sample-2", "Ví dụ 2: lưới 3 x 2", 3, 2, 3},
		{"sample-3", "Ví dụ 3: lưới 1 x 1", 1, 1, 1},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("m=%d, n=%d", tc.m, tc.n),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := uniquePaths(tc.m, tc.n)
			return fmt.Sprintf("%d", got), checkUniquePaths(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		m    int
		n    int
		want int
	}{
		{"edge-row", "Biên 1 hàng duy nhất (1 x 10)", "edge", 1, 10, 1},
		{"edge-col", "Biên 1 cột duy nhất (10 x 1)", "edge", 10, 1, 1},
		{"hidden-square", "Lưới vuông 5 x 5", "hidden", 5, 5, 70},
		{"hidden-rect", "Lưới chữ nhật 7 x 6", "hidden", 7, 6, 462},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("m=%d, n=%d", tc.m, tc.n),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := uniquePaths(tc.m, tc.n)
			return fmt.Sprintf("%d", got), checkUniquePaths(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		M int `json:"m"`
		N int `json:"n"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.M < 1 || in.M > 30 || in.N < 1 || in.N > 30 {
		t.Fatalf("m và n phải nằm trong [1, 30], nhận m=%d, n=%d", in.M, in.N)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := uniquePaths(in.M, in.N)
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
		InputDisplay:    fmt.Sprintf("m=%d, n=%d", in.M, in.N),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := uniquePaths(in.M, in.N)
		return fmt.Sprintf("%d", got), checkUniquePaths(got, want)
	})
}
