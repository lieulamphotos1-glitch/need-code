package besttimetobuyandsellstock

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkMaxProfit(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		prices []int
		want   int
	}{
		{"sample-1", "Ví dụ 1: mua thấp bán cao sau đó", []int{7, 1, 5, 3, 6, 4}, 5},
		{"sample-2", "Ví dụ 2: giá giảm liên tục", []int{7, 6, 4, 3, 1}, 0},
		{"sample-3", "Ví dụ 3: đáy thấp nhất ở ngày cuối", []int{2, 4, 1}, 2},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("prices=%s", testkit.MustJSON(tc.prices)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxProfit(slices.Clone(tc.prices))
			return testkit.MustJSON(got), checkMaxProfit(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		prices []int
		want   int
	}{
		{"edge-single", "Chỉ có 1 ngày giao dịch", "edge", []int{5}, 0},
		{"edge-flat", "Giá đi ngang không đổi", "edge", []int{4, 4, 4, 4}, 0},
		{"edge-zero", "Có ngày giá bằng 0", "edge", []int{3, 0, 8}, 8},
		{"hidden-two-peaks", "Hai đỉnh và hai đáy liên tiếp", "hidden", []int{3, 8, 2, 5, 1, 9, 4}, 8},
		{"hidden-strict-asc", "Giá tăng liên tục từ đầu đến cuối", "hidden", []int{1, 2, 3, 4, 5, 6}, 5},
		{"hidden-late-jump", "Lợi nhuận tốt nhất ở hai ngày cuối", "hidden", []int{10, 9, 8, 7, 2, 12}, 10},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("prices=%s", testkit.MustJSON(tc.prices)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := maxProfit(slices.Clone(tc.prices))
			return testkit.MustJSON(got), checkMaxProfit(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Prices []int `json:"prices"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Prices) < 1 || len(in.Prices) > 200000 {
		t.Fatalf("độ dài prices phải nằm trong [1, 200000], nhận %d", len(in.Prices))
	}
	for i, p := range in.Prices {
		if p < 0 {
			t.Fatalf("giá tại vị trí %d không được âm: %d", i, p)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := maxProfit(slices.Clone(in.Prices))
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
		InputDisplay:    fmt.Sprintf("prices=%s", testkit.MustJSON(in.Prices)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := maxProfit(slices.Clone(in.Prices))
		return testkit.MustJSON(got), checkMaxProfit(got, want)
	})
}
