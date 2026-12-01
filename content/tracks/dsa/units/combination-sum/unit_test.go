package combinationsum

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkCombinations(got, want [][]int) error {
	if !testkit.EqualUnorderedNested(got, want) {
		return fmt.Errorf("danh sách tổ hợp không khớp: nhận %v, kỳ vọng %v", got, want)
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
				return fmt.Errorf("phát hiện ghi đè chéo bộ nhớ (slice aliasing): thay đổi tổ hợp #%d làm biến đổi tổ hợp #%d", i, k)
			}
		}
		copy(got[i], snapshots[i])
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id         string
		name       string
		candidates []int
		target     int
		want       [][]int
	}{
		{
			"sample-1",
			"Ví dụ 1: [2, 3, 6, 7], target = 7",
			[]int{2, 3, 6, 7},
			7,
			[][]int{{2, 2, 3}, {7}},
		},
		{
			"sample-2",
			"Ví dụ 2: [2, 3, 5], target = 8",
			[]int{2, 3, 5},
			8,
			[][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}},
		},
		{
			"sample-3",
			"Ví dụ 3: không có tổ hợp nào thỏa target",
			[]int{2},
			1,
			[][]int{},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("candidates=%s, target=%d", testkit.MustJSON(tc.candidates), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := combinationSum(slices.Clone(tc.candidates), tc.target)
			return testkit.MustJSON(got), checkCombinations(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id         string
		name       string
		kind       string
		candidates []int
		target     int
		want       [][]int
	}{
		{
			"edge-single-exact",
			"Một ứng viên khớp đúng target",
			"edge",
			[]int{5},
			5,
			[][]int{{5}},
		},
		{
			"edge-single-repeat",
			"Lặp lại một ứng viên duy nhất nhiều lần",
			"edge",
			[]int{3},
			9,
			[][]int{{3, 3, 3}},
		},
		{
			"edge-unsorted-input",
			"Mảng ứng viên đầu vào không theo thứ tự tăng dần",
			"edge",
			[]int{8, 7, 4, 3},
			11,
			[][]int{{3, 4, 4}, {3, 8}, {4, 7}},
		},
		{
			"hidden-no-duplicate-orders",
			"Tránh sinh trùng tổ hợp khác thứ tự như [2,4] và [4,2]",
			"hidden",
			[]int{2, 3, 4},
			6,
			[][]int{{2, 2, 2}, {2, 4}, {3, 3}},
		},
		{
			"hidden-multi-combinations",
			"Nhiều nhánh kết hợp và kiểm tra độc lập bộ nhớ",
			"hidden",
			[]int{2, 3, 5, 7},
			10,
			[][]int{{2, 2, 2, 2, 2}, {2, 2, 3, 3}, {2, 3, 5}, {3, 7}, {5, 5}},
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("candidates=%s, target=%d", testkit.MustJSON(tc.candidates), tc.target),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := combinationSum(slices.Clone(tc.candidates), tc.target)
			if err := checkCombinations(got, tc.want); err != nil {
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
		Candidates []int `json:"candidates"`
		Target     int   `json:"target"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Candidates) < 1 || len(in.Candidates) > 30 {
		t.Fatalf("độ dài candidates phải nằm trong [1, 30], nhận %d", len(in.Candidates))
	}
	if in.Target < 1 || in.Target > 40 {
		t.Fatalf("target phải nằm trong [1, 40], nhận %d", in.Target)
	}
	seen := make(map[int]bool, len(in.Candidates))
	for i, c := range in.Candidates {
		if c < 2 || c > 40 {
			t.Fatalf("candidates[%d] = %d phải nằm trong [2, 40]", i, c)
		}
		if seen[c] {
			t.Fatalf("các phần tử trong candidates phải đôi một phân biệt, phát hiện trùng %d", c)
		}
		seen[c] = true
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := combinationSum(slices.Clone(in.Candidates), in.Target)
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
		InputDisplay:    fmt.Sprintf("candidates=%s, target=%d", testkit.MustJSON(in.Candidates), in.Target),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := combinationSum(slices.Clone(in.Candidates), in.Target)
		if err := checkCombinations(got, want); err != nil {
			return testkit.MustJSON(got), err
		}
		return testkit.MustJSON(got), checkNoAliasing(got)
	})
}
