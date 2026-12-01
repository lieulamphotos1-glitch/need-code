package dailytemperatures

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkTemps(got, want []int) error {
	if len(got) != len(want) {
		return fmt.Errorf("độ dài kết quả không khớp: nhận %d, kỳ vọng %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("sai khác đầu tiên tại chỉ số %d: nhận %d, kỳ vọng %d", i, got[i], want[i])
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id    string
		name  string
		temps []int
		want  []int
	}{
		{"sample-1", "Ví dụ 1: dao động lên xuống nhiều đỉnh", []int{73, 74, 75, 71, 69, 72, 76, 73}, []int{1, 1, 4, 2, 1, 1, 0, 0}},
		{"sample-2", "Ví dụ 2: tăng dần đều", []int{30, 40, 50, 60}, []int{1, 1, 1, 0}},
		{"sample-3", "Ví dụ 3: ba ngày tăng mạnh", []int{30, 60, 90}, []int{1, 1, 0}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("temperatures=%s", testkit.MustJSON(tc.temps)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := dailyTemperatures(slices.Clone(tc.temps))
			return testkit.MustJSON(got), checkTemps(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id    string
		name  string
		kind  string
		temps []int
		want  []int
	}{
		{"edge-single", "Một ngày duy nhất", "edge", []int{75}, []int{0}},
		{"edge-all-equal", "Tất cả các ngày bằng nhiệt độ nhau", "edge", []int{50, 50, 50, 50}, []int{0, 0, 0, 0}},
		{"edge-strictly-decreasing", "Nhiệt độ giảm dần nghiêm ngặt", "edge", []int{90, 80, 70, 60}, []int{0, 0, 0, 0}},
		{"hidden-equal-then-warmer", "Nhiều ngày bằng nhau trước một ngày ấm hơn", "hidden", []int{70, 70, 70, 71}, []int{3, 2, 1, 0}},
		{"hidden-valley-spike", "Thung lũng giảm rồi tăng mạnh ở cuối", "hidden", []int{80, 70, 60, 65, 75, 85}, []int{5, 3, 1, 1, 1, 0}},
		{"hidden-multi-waves", "Nhiều sóng tăng giảm nối tiếp", "hidden", []int{60, 55, 58, 52, 62, 61, 61, 65}, []int{4, 1, 2, 1, 3, 2, 1, 0}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("temperatures=%s", testkit.MustJSON(tc.temps)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := dailyTemperatures(slices.Clone(tc.temps))
			return testkit.MustJSON(got), checkTemps(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Temperatures []int `json:"temperatures"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Temperatures) < 1 || len(in.Temperatures) > 200000 {
		t.Fatalf("độ dài temperatures phải nằm trong [1, 200000], nhận %d", len(in.Temperatures))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := dailyTemperatures(slices.Clone(in.Temperatures))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("temperatures=%s", testkit.MustJSON(in.Temperatures)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := dailyTemperatures(slices.Clone(in.Temperatures))
		return testkit.MustJSON(got), checkTemps(got, want)
	})
}
