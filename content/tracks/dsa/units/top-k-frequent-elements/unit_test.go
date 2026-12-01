package topkfrequentelements

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func checkTopK(got, want []int) error {
	if len(got) != len(want) {
		return fmt.Errorf("cần trả về đúng %d phần tử, nhận %d (%v)", len(want), len(got), got)
	}
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("tập kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func checkTopKCustom(nums []int, k int, got, want []int) error {
	if len(got) != k {
		return fmt.Errorf("cần trả về đúng %d phần tử, nhận %d", k, len(got))
	}
	if testkit.EqualUnordered(got, want) {
		return nil
	}
	// Cho phép tập nghiệm đồng hạng hợp lệ nếu người dùng nhập test tùy chỉnh có tần suất bằng nhau ở ranh giới k.
	freq := make(map[int]int, len(nums))
	for _, x := range nums {
		freq[x]++
	}
	seen := make(map[int]bool, len(got))
	gotFreqs := make([]int, 0, len(got))
	for _, x := range got {
		if seen[x] {
			return fmt.Errorf("kết quả chứa phần tử trùng lặp: %d", x)
		}
		cnt, ok := freq[x]
		if !ok {
			return fmt.Errorf("kết quả chứa phần tử không có trong nums: %d", x)
		}
		seen[x] = true
		gotFreqs = append(gotFreqs, cnt)
	}
	wantFreqs := make([]int, 0, len(want))
	for _, x := range want {
		wantFreqs = append(wantFreqs, freq[x])
	}
	slices.Sort(gotFreqs)
	slices.Sort(wantFreqs)
	if !slices.Equal(gotFreqs, wantFreqs) {
		return fmt.Errorf("tần suất của tập kết quả không tối ưu: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		nums []int
		k    int
		want []int
	}{
		{"sample-1", "Ví dụ 1: top 2 phần tử phổ biến nhất", []int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{"sample-2", "Ví dụ 2: mảng một phần tử", []int{1}, 1, []int{1}},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := topKFrequent(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkTopK(got, tc.want)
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
		k    int
		want []int
	}{
		{"edge-neg", "Chứa số âm và số 0", "edge", []int{-1, -1, -2, -2, -2, 0}, 2, []int{-2, -1}},
		{"edge-all-same", "Toàn bộ mảng cùng một giá trị", "edge", []int{7, 7, 7, 7}, 1, []int{7}},
		{"edge-k-equals-unique", "k bằng đúng số giá trị phân biệt", "edge", []int{4, 1, -1, 2, -1, 2, 3}, 5, []int{4, 1, -1, 2, 3}},
		{"hidden-mixed", "Phần tử xuất hiện xen kẽ không theo thứ tự", "hidden", []int{5, 3, 1, 1, 1, 3, 73, 1}, 2, []int{1, 3}},
		{"hidden-extreme-vals", "Giá trị âm dương cách xa nhau", "hidden", []int{10000, -10000, 10000, 5, 5, 5, 10000, 10000}, 2, []int{10000, 5}},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(tc.nums), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := topKFrequent(slices.Clone(tc.nums), tc.k)
			return testkit.MustJSON(got), checkTopK(got, tc.want)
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
		K    int   `json:"k"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Nums) < 1 || len(in.Nums) > 200000 {
		t.Fatalf("độ dài nums phải nằm trong [1, 200000], nhận %d", len(in.Nums))
	}
	distinct := make(map[int]struct{}, len(in.Nums))
	for _, x := range in.Nums {
		distinct[x] = struct{}{}
	}
	if in.K < 1 || in.K > len(distinct) {
		t.Fatalf("k phải nằm trong [1, %d], nhận %d", len(distinct), in.K)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := topKFrequent(slices.Clone(in.Nums), in.K)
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
		InputDisplay:    fmt.Sprintf("nums=%s, k=%d", testkit.MustJSON(in.Nums), in.K),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := topKFrequent(slices.Clone(in.Nums), in.K)
		return testkit.MustJSON(got), checkTopKCustom(in.Nums, in.K, got, want)
	})
}
