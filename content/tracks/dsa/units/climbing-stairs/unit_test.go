package climbingstairs

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkClimbStairs(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		n    int
		want int
	}{
		{"sample-1", "Ví dụ 1: 2 bậc thang", 2, 2},
		{"sample-2", "Ví dụ 2: 3 bậc thang", 3, 3},
		{"sample-3", "Ví dụ 3: 4 bậc thang", 4, 5},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("n=%d", tc.n),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := climbStairs(tc.n)
			return fmt.Sprintf("%d", got), checkClimbStairs(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		n    int
		want int
	}{
		{"edge-1", "Biên nhỏ nhất: n = 1", "edge", 1, 1},
		{"hidden-5", "Trường hợp trung bình: n = 5", "hidden", 5, 8},
		{"hidden-10", "Trường hợp n = 10", "hidden", 10, 89},
		{"hidden-20", "Trường hợp n = 20", "hidden", 20, 10946},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("n=%d", tc.n),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := climbStairs(tc.n)
			return fmt.Sprintf("%d", got), checkClimbStairs(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		N int `json:"n"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.N < 1 || in.N > 45 {
		t.Fatalf("n phải nằm trong [1, 45], nhận %d", in.N)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := climbStairs(in.N)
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
		InputDisplay:    fmt.Sprintf("n=%d", in.N),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := climbStairs(in.N)
		return fmt.Sprintf("%d", got), checkClimbStairs(got, want)
	})
}
