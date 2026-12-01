package jumpgame

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want bool
	}{
		{"sample-1", "Ví dụ 1: tới được cuối mảng", []int{2, 3, 1, 1, 4}, true},
		{"sample-2", "Ví dụ 2: bị kẹt tại ô 0 không vượt qua được", []int{3, 2, 1, 0, 4}, false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canJump(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		nums []int
		want bool
	}{
		{"edge-single-zero", "Một phần tử bằng 0 (đã ở đích)", "edge", []int{0}, true},
		{"edge-start-zero", "Bắt đầu bằng 0 trên mảng có 2 phần tử", "edge", []int{0, 1}, false},
		{"edge-exact-land-zero", "Đáp vừa đúng ô cuối cùng có giá trị 0", "edge", []int{2, 0, 0}, true},
		{"hidden-overjump", "Bước nhảy đầu tiên vượt quá cuối mảng", "hidden", []int{5, 0, 0, 0, 0}, true},
		{"hidden-trapped-late", "Bị chặn bởi hai số 0 liên tiếp gần cuối", "hidden", []int{2, 3, 1, 0, 0, 1}, false},
		{"hidden-bypass-zero", "Vượt qua ô 0 nhờ mở rộng biên từ chỉ số trước đó", "hidden", []int{1, 1, 2, 2, 0, 1, 1}, true},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := canJump(slices.Clone(tc.nums))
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
		Nums []int `json:"nums"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Nums) < 1 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [1, 200000], nhận %d", len(in.Nums))
	}
	for i, v := range in.Nums {
		if v < 0 {
			t.Fatalf("nums[%d] phải >= 0, nhận %d", i, v)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := canJump(slices.Clone(in.Nums))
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
		InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(in.Nums)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := canJump(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
