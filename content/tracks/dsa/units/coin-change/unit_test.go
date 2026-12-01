package coinchange

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkCoinChange(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		coins  []int
		amount int
		want   int
	}{
		{"sample-1", "Ví dụ 1: coins=[1,2,5], amount=11", []int{1, 2, 5}, 11, 3},
		{"sample-2", "Ví dụ 2: không thể đổi được", []int{2}, 3, -1},
		{"sample-3", "Ví dụ 3: tổng bằng 0", []int{1}, 0, 0},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("coins=%s, amount=%d", testkit.MustJSON(tc.coins), tc.amount),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := coinChange(slices.Clone(tc.coins), tc.amount)
			return fmt.Sprintf("%d", got), checkCoinChange(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		coins  []int
		amount int
		want   int
	}{
		{"edge-greedy-trap", "Bẫy tham lam: [1, 3, 4] với tổng 6", "edge", []int{1, 3, 4}, 6, 2},
		{"edge-large-coin", "Mệnh giá lớn hơn tổng cần đổi", "edge", []int{10}, 5, -1},
		{"hidden-mixed", "Nhiều mệnh giá hỗn hợp cho tổng 14", "hidden", []int{2, 5, 10, 1}, 14, 3},
		{"hidden-impossible", "Hai mệnh giá nguyên tố cùng nhau không ghép được 11", "hidden", []int{3, 7}, 11, -1},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("coins=%s, amount=%d", testkit.MustJSON(tc.coins), tc.amount),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := coinChange(slices.Clone(tc.coins), tc.amount)
			return fmt.Sprintf("%d", got), checkCoinChange(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Coins  []int `json:"coins"`
		Amount int   `json:"amount"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Coins) < 1 || len(in.Coins) > 100 {
		t.Fatalf("độ dài coins phải nằm trong [1, 100], nhận %d", len(in.Coins))
	}
	for i, c := range in.Coins {
		if c < 1 {
			t.Fatalf("coins[%d] phải dương, nhận %d", i, c)
		}
	}
	if in.Amount < 0 || in.Amount > 100000 {
		t.Fatalf("amount phải nằm trong [0, 100000], nhận %d", in.Amount)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := coinChange(slices.Clone(in.Coins), in.Amount)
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
		InputDisplay:    fmt.Sprintf("coins=%s, amount=%d", testkit.MustJSON(in.Coins), in.Amount),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := coinChange(slices.Clone(in.Coins), in.Amount)
		return fmt.Sprintf("%d", got), checkCoinChange(got, want)
	})
}
