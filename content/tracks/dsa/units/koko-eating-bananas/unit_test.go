package kokoeatingbananas

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runKokoCase(t *testing.T, id, name, kind string, piles []int, h, want int) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("piles=%s, h=%d", testkit.MustJSON(piles), h),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := minEatingSpeed(slices.Clone(piles), h)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("tốc độ ăn không khớp: nhận %d, kỳ vọng %d", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runKokoCase(t, "sample-1", "Ví dụ 1: nhiều nải, h = 8", "sample", []int{3, 6, 7, 11}, 8, 4)
	runKokoCase(t, "sample-2", "Ví dụ 2: h bằng đúng số nải", "sample", []int{30, 11, 23, 4, 20}, 5, 30)
	runKokoCase(t, "sample-3", "Ví dụ 3: h = n + 1", "sample", []int{30, 11, 23, 4, 20}, 6, 23)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runKokoCase(t, "edge-single-exact", "Một nải chia hết vừa khít", "edge", []int{100}, 10, 10)
	runKokoCase(t, "edge-single-ceil", "Một nải phải làm tròn lên", "edge", []int{100}, 9, 12)
	runKokoCase(t, "edge-speed-one", "Thời gian dư dả nên tốc độ tối thiểu là 1", "edge", []int{3, 6, 7, 11}, 100, 1)
	runKokoCase(t, "edge-tight-boundary", "Ranh giới chia trần rất sát (h = p - 1)", "edge", []int{312884470}, 312884469, 2)
	runKokoCase(t, "edge-sum-64bit", "Tổng giờ vượt 2^31-1 để kiểm tra chống tràn 32-bit", "edge", []int{1000000000, 1000000000, 1000000000}, 1500000000, 2)
	runKokoCase(t, "hidden-equal-piles", "Các nải có kích thước bằng nhau", "hidden", []int{5, 5, 5, 5}, 8, 3)
	runKokoCase(t, "hidden-max-exact", "Tốc độ cần đạt đúng max(piles) khi h == n", "hidden", []int{1, 2, 1000}, 3, 1000)

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Piles []int `json:"piles"`
		H     int   `json:"h"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Piles) < 1 || len(in.Piles) > 100000 {
		t.Fatalf("số lượng piles phải nằm trong [1, 100000], nhận %d", len(in.Piles))
	}
	if in.H < len(in.Piles) {
		t.Fatalf("h (%d) phải lớn hơn hoặc bằng số nải (%d)", in.H, len(in.Piles))
	}
	for i, p := range in.Piles {
		if p < 1 || p > 1000000000 {
			t.Fatalf("piles[%d] = %d phải nằm trong [1, 10^9]", i, p)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(minEatingSpeed(slices.Clone(in.Piles), in.H)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want int
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runKokoCase(t, "custom-1", "Test tùy chỉnh", "custom", in.Piles, in.H, want)
}
