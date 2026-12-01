package containerwithmostwater

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runAreaCase(t *testing.T, id, name, kind string, height []int, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("height=%s", testkit.MustJSON(height)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := maxArea(slices.Clone(height))
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("diện tích sai: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runAreaCase(t, "sample-1", "Ví dụ 1: nhiều cột chiều cao khác nhau", "sample", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49)
	runAreaCase(t, "sample-2", "Ví dụ 2: đúng hai cột", "sample", []int{1, 1}, 1)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runAreaCase(t, "edge-zeros", "Tất cả cột có chiều cao bằng 0", "edge", []int{0, 0, 0, 0}, 0)
	runAreaCase(t, "edge-equal", "Tất cả cột bằng nhau", "edge", []int{5, 5, 5, 5, 5}, 20)
	runAreaCase(t, "hidden-narrow-tall", "Hai cột rất cao sát nhau ở giữa thắng hai biên rộng", "hidden", []int{1, 2, 100, 100, 2, 1}, 100)
	runAreaCase(t, "hidden-strict-inc", "Dãy chiều cao tăng dần đều", "hidden", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 25)
	runAreaCase(t, "hidden-strict-dec", "Dãy chiều cao giảm dần đều", "hidden", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, 25)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Height []int `json:"height"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Height) < 2 || len(in.Height) > 200000 {
		t.Fatalf("độ dài height phải nằm trong [2, 200000], nhận %d", len(in.Height))
	}
	for i, h := range in.Height {
		if h < 0 {
			t.Fatalf("height[%d] = %d không được âm", i, h)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(maxArea(slices.Clone(in.Height))); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runAreaCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Height, want)
}
