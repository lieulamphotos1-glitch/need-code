package trappingrainwater

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runTrapCase(t *testing.T, id, name, kind string, height []int, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("height=%s", testkit.MustJSON(height)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := trap(slices.Clone(height))
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("lượng nước sai: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runTrapCase(t, "sample-1", "Ví dụ 1: nhiều hố nước xen kẽ", "sample", []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6)
	runTrapCase(t, "sample-2", "Ví dụ 2: lòng chảo lớn giữa hai vách cao", "sample", []int{4, 2, 0, 3, 2, 5}, 9)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runTrapCase(t, "edge-empty", "Mảng rỗng", "edge", []int{}, 0)
	runTrapCase(t, "edge-short", "Ít hơn 3 cột không thể giữ nước", "edge", []int{5, 2}, 0)
	runTrapCase(t, "edge-flat", "Mặt phẳng đều nhau", "edge", []int{3, 3, 3, 3}, 0)
	runTrapCase(t, "edge-monotonic", "Cột tăng dần đơn điệu", "edge", []int{1, 2, 3, 4, 5}, 0)
	runTrapCase(t, "hidden-valley", "Thung lũng sâu đối xứng", "hidden", []int{5, 0, 0, 0, 5}, 15)
	runTrapCase(t, "hidden-multi-basin", "Nhiều bậc thấp bên trong hai biên cao", "hidden", []int{5, 2, 1, 2, 1, 5}, 14)
	runTrapCase(t, "hidden-min-basin", "Lòng chảo tối thiểu 3 cột", "hidden", []int{2, 0, 2}, 2)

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
	if len(in.Height) > 200000 {
		t.Fatalf("độ dài height không được vượt quá 200000, nhận %d", len(in.Height))
	}
	for i, h := range in.Height {
		if h < 0 {
			t.Fatalf("height[%d] = %d không được âm", i, h)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(trap(slices.Clone(in.Height))); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runTrapCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Height, want)
}
