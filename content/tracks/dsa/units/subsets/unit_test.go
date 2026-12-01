package subsets

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkSubsets(got, want [][]int) error {
	if !testkit.EqualUnorderedNested(got, want) {
		return fmt.Errorf("danh sách tập con không khớp: nhận %v, kỳ vọng %v", got, want)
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
				return fmt.Errorf("phát hiện ghi đè chéo bộ nhớ (slice aliasing): thay đổi tập con #%d làm biến đổi tập con #%d", i, k)
			}
		}
		copy(got[i], snapshots[i])
	}
	return nil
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
			"Ví dụ 1: mảng 3 phần tử [1, 2, 3]",
			[]int{1, 2, 3},
			[][]int{{}, {1}, {2}, {1, 2}, {3}, {1, 3}, {2, 3}, {1, 2, 3}},
		},
		{
			"sample-2",
			"Ví dụ 2: mảng 1 phần tử [0]",
			[]int{0},
			[][]int{{}, {0}},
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
			got := subsets(slices.Clone(tc.nums))
			return testkit.MustJSON(got), checkSubsets(got, tc.want)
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
			"edge-two-neg",
			"Mảng 2 phần tử có số âm",
			"edge",
			[]int{-5, 7},
			[][]int{{}, {-5}, {7}, {-5, 7}},
		},
		{
			"hidden-unsorted-neg",
			"Mảng chưa sắp xếp gồm số âm, 0 và số dương",
			"hidden",
			[]int{10, -10, 0},
			[][]int{{}, {10}, {-10}, {0}, {10, -10}, {10, 0}, {-10, 0}, {10, -10, 0}},
		},
		{
			"hidden-four-elements",
			"Mảng 4 phần tử tạo đủ 16 tập con",
			"hidden",
			[]int{1, 2, 3, 4},
			[][]int{
				{}, {1}, {2}, {3}, {4},
				{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4},
				{1, 2, 3}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4},
				{1, 2, 3, 4},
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
			got := subsets(slices.Clone(tc.nums))
			if err := checkSubsets(got, tc.want); err != nil {
				return testkit.MustJSON(got), err
			}
			return testkit.MustJSON(got), checkNoAliasing(got)
		})
	}

	wantFour := [][]int{
		{}, {1}, {2}, {3}, {4},
		{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4},
		{1, 2, 3}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4},
		{1, 2, 3, 4},
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-no-slice-aliasing",
		Name:            "Các tập con trả về độc lập bộ nhớ, không bị ghi đè chéo",
		Kind:            "edge",
		InputDisplay:    "nums=[1,2,3,4]",
		ExpectedDisplay: "16 tập con hợp lệ và không dùng chung backing array",
	}, func() (string, error) {
		got := subsets([]int{1, 2, 3, 4})
		if err := checkSubsets(got, wantFour); err != nil {
			return testkit.MustJSON(got), err
		}
		if err := checkNoAliasing(got); err != nil {
			return testkit.MustJSON(got), err
		}
		return testkit.MustJSON(got), nil
	})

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
	if len(in.Nums) < 1 || len(in.Nums) > 12 {
		t.Fatalf("độ dài nums phải nằm trong [1, 12], nhận %d", len(in.Nums))
	}
	seen := make(map[int]bool, len(in.Nums))
	for _, x := range in.Nums {
		if seen[x] {
			t.Fatalf("các phần tử trong nums phải đôi một phân biệt, phát hiện trùng %d", x)
		}
		seen[x] = true
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := subsets(slices.Clone(in.Nums))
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
		got := subsets(slices.Clone(in.Nums))
		if err := checkSubsets(got, want); err != nil {
			return testkit.MustJSON(got), err
		}
		return testkit.MustJSON(got), checkNoAliasing(got)
	})
}
