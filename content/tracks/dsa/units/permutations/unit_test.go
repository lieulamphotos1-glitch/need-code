package permutations

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkPermutations(got, want [][]int) error {
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("danh sách hoán vị không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func checkNoAliasing(got [][]int) error {
	snapshots := make([][]int, len(got))
	for i := range got {
		snapshots[i] = slices.Clone(got[i])
	}
	for i := range got {
		if len(got[i]) == 0 {
			continue
		}
		for j := range got[i] {
			got[i][j] += 100000
		}
		for k := range got {
			if k == i {
				continue
			}
			if !slices.Equal(got[k], snapshots[k]) {
				return fmt.Errorf("phát hiện ghi đè chéo bộ nhớ (slice aliasing): thay đổi hoán vị #%d làm biến đổi hoán vị #%d", i, k)
			}
		}
		copy(got[i], snapshots[i])
	}
	return nil
}

func TestCheckerRejectsDuplicatePermutations(t *testing.T) {
	want := [][]int{
		{1, 2, 3}, {1, 3, 2},
		{2, 1, 3}, {2, 3, 1},
		{3, 1, 2}, {3, 2, 1},
	}
	dups := [][]int{
		{1, 2, 3}, {1, 2, 3}, {1, 2, 3},
		{1, 2, 3}, {1, 2, 3}, {1, 2, 3},
	}
	if err := checkPermutations(dups, want); err == nil {
		t.Fatalf("checker phải từ chối kết quả lặp [1,2,3] sáu lần khi so với 6 hoán vị thực sự của [1,2,3]")
	}
	// Đảm bảo thứ tự bên trong từng hoán vị không bị bỏ qua (hoán đổi thứ tự nội bộ phải thất bại).
	wrongInner := [][]int{
		{1, 2, 3}, {1, 2, 3},
		{2, 1, 3}, {2, 3, 1},
		{3, 1, 2}, {3, 2, 1},
	}
	if err := checkPermutations(wrongInner, want); err == nil {
		t.Fatalf("checker phải từ chối khi một hoán vị bị lặp và thiếu [1,3,2]")
	}
	// Đảm bảo thứ tự ngoài xáo trộn nhưng đủ đúng 6 hoán vị vẫn hợp lệ.
	reordered := [][]int{
		{3, 2, 1}, {1, 3, 2}, {2, 1, 3},
		{3, 1, 2}, {1, 2, 3}, {2, 3, 1},
	}
	if err := checkPermutations(reordered, want); err != nil {
		t.Fatalf("checker phải chấp nhận đủ 6 hoán vị đúng dù khác thứ tự ngoài: %v", err)
	}
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		want [][]int
	}{
		{
			"sample-1",
			"Ví dụ 1: 3 phần tử [1, 2, 3]",
			[]int{1, 2, 3},
			[][]int{
				{1, 2, 3}, {1, 3, 2},
				{2, 1, 3}, {2, 3, 1},
				{3, 1, 2}, {3, 2, 1},
			},
		},
		{
			"sample-2",
			"Ví dụ 2: 2 phần tử [0, 1]",
			[]int{0, 1},
			[][]int{{0, 1}, {1, 0}},
		},
		{
			"sample-3",
			"Ví dụ 3: 1 phần tử [1]",
			[]int{1},
			[][]int{{1}},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := permute(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkPermutations(got, tc.want)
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
		want [][]int
	}{
		{
			"edge-negative-vals",
			"Hoán vị mảng chứa số âm và 0",
			"edge",
			[]int{-1, 0, 2},
			[][]int{
				{-1, 0, 2}, {-1, 2, 0},
				{0, -1, 2}, {0, 2, -1},
				{2, -1, 0}, {2, 0, -1},
			},
		},
		{
			"hidden-four-elements",
			"Đủ 4! = 24 hoán vị và không dùng chung backing array",
			"hidden",
			[]int{1, 2, 3, 4},
			[][]int{
				{1, 2, 3, 4}, {1, 2, 4, 3}, {1, 3, 2, 4}, {1, 3, 4, 2}, {1, 4, 2, 3}, {1, 4, 3, 2},
				{2, 1, 3, 4}, {2, 1, 4, 3}, {2, 3, 1, 4}, {2, 3, 4, 1}, {2, 4, 1, 3}, {2, 4, 3, 1},
				{3, 1, 2, 4}, {3, 1, 4, 2}, {3, 2, 1, 4}, {3, 2, 4, 1}, {3, 4, 1, 2}, {3, 4, 2, 1},
				{4, 1, 2, 3}, {4, 1, 3, 2}, {4, 2, 1, 3}, {4, 2, 3, 1}, {4, 3, 1, 2}, {4, 3, 2, 1},
			},
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s", testkit.MustJSON(tc.nums)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := permute(slices.Clone(tc.nums))
			if err := checkPermutations(got, tc.want); err != nil {
				return testkit.MustJSON(got), err
			}
			return testkit.MustJSON(got), checkNoAliasing(got)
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
	if len(in.Nums) < 1 || len(in.Nums) > 7 {
		t.Fatalf("độ dài nums phải nằm trong [1, 7], nhận %d", len(in.Nums))
	}
	seen := make(map[int]bool, len(in.Nums))
	for _, x := range in.Nums {
		if seen[x] {
			t.Fatalf("các phần tử trong nums phải đôi một phân biệt, phát hiện trùng %d", x)
		}
		seen[x] = true
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := permute(slices.Clone(in.Nums))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want [][]int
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
		got := permute(slices.Clone(in.Nums))
		if err := checkPermutations(got, want); err != nil {
			return testkit.MustJSON(got), err
		}
		return testkit.MustJSON(got), checkNoAliasing(got)
	})
}
