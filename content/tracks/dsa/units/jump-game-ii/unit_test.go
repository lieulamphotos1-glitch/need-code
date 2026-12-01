package jumpgameii

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func isReachable(nums []int) bool {
	farthest := 0
	last := len(nums) - 1
	for i := 0; i <= farthest && i < len(nums); i++ {
		if reach := i + nums[i]; reach > farthest {
			farthest = reach
		}
		if farthest >= last {
			return true
		}
	}
	return false
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want int
	}{
		{"sample-1", "Ví dụ 1: 2 bước nhảy tối ưu", []int{2, 3, 1, 1, 4}, 2},
		{"sample-2", "Ví dụ 2: nhảy vượt qua ô 0 bằng 2 bước", []int{2, 3, 0, 1, 4}, 2},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := jump(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkInt(got, tc.want)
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
		want int
	}{
		{"edge-single", "Một phần tử duy nhất (0 bước nhảy)", "edge", []int{0}, 0},
		{"edge-two", "Hai phần tử vừa đủ 1 bước nhảy", "edge", []int{1, 0}, 1},
		{"edge-exact-end", "Bước nhảy đáp vừa khít chỉ số cuối (tránh cộng thừa)", "edge", []int{2, 1, 1}, 1},
		{"hidden-all-ones", "Toàn số 1 cần nhảy từng ô một", "hidden", []int{1, 1, 1, 1, 1}, 4},
		{"hidden-zero-traps", "Nhiều ô 0 xen kẽ cần chọn đúng ô phóng xa nhất", "hidden", []int{4, 1, 0, 0, 2, 0, 1}, 2},
		{"hidden-large-first", "Bước đầu tiên gần chạm đích cần đúng 2 bước", "hidden", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 1, 0}, 2},
		{"hidden-best-in-window", "Chọn ô tối ưu nằm giữa tầng hiện tại", "hidden", []int{2, 1, 3, 1, 1, 4}, 2},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := jump(slices.Clone(tc.nums))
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
	if !isReachable(in.Nums) {
		t.Fatalf("đầu vào tùy chỉnh không thể đi tới vị trí cuối mảng")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := jump(slices.Clone(in.Nums))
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
		InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(in.Nums)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := jump(slices.Clone(in.Nums))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
