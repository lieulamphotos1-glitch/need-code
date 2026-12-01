package assigncookies

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkInt(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		g    []int
		s    []int
		want int
	}{
		{"sample-1", "Ví dụ 1: thiếu bánh lớn cho các em đòi hỏi cao", []int{1, 2, 3}, []int{1, 1}, 1},
		{"sample-2", "Ví dụ 2: đủ bánh cho tất cả các em", []int{1, 2}, []int{1, 2, 3}, 2},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("g=%s, s=%s", testkit.MustJSON(tc.g), testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findContentChildren(slices.Clone(tc.g), slices.Clone(tc.s))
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
		g    []int
		s    []int
		want int
	}{
		{"edge-empty-cookies", "Không có chiếc bánh nào", "edge", []int{1, 2, 3}, []int{}, 0},
		{"edge-all-too-small", "Mọi chiếc bánh đều nhỏ hơn độ đòi hỏi thấp nhất", "edge", []int{5, 6, 7}, []int{1, 2, 3, 4}, 0},
		{"edge-single-exact", "Một em nhỏ khớp vừa khít một chiếc bánh", "edge", []int{10}, []int{10}, 1},
		{"hidden-unsorted", "Mảng chưa sắp xếp (cần sort trước khi ghép)", "hidden", []int{10, 9, 8, 7}, []int{5, 6, 7, 8}, 2},
		{"hidden-duplicates", "Nhiều giá trị trùng lặp ở cả hai mảng", "hidden", []int{2, 2, 2, 3}, []int{1, 2, 2, 2, 3}, 4},
		{"hidden-large-values", "Giá trị lớn tới 2*10^9", "hidden", []int{1000000000, 2000000000, 1}, []int{1000000000, 2000000000}, 2},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("g=%s, s=%s", testkit.MustJSON(tc.g), testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findContentChildren(slices.Clone(tc.g), slices.Clone(tc.s))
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
		G []int `json:"g"`
		S []int `json:"s"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.G) < 1 || len(in.G) > 100000 {
		t.Fatalf("độ dài g phải nằm trong [1, 100000], nhận %d", len(in.G))
	}
	if len(in.S) > 100000 {
		t.Fatalf("độ dài s không được vượt quá 100000, nhận %d", len(in.S))
	}
	for i, v := range in.G {
		if v < 1 {
			t.Fatalf("g[%d] phải >= 1, nhận %d", i, v)
		}
	}
	for i, v := range in.S {
		if v < 1 {
			t.Fatalf("s[%d] phải >= 1, nhận %d", i, v)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := findContentChildren(slices.Clone(in.G), slices.Clone(in.S))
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
		InputDisplay:    fmt.Sprintf("g=%s, s=%s", testkit.MustJSON(in.G), testkit.MustJSON(in.S)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := findContentChildren(slices.Clone(in.G), slices.Clone(in.S))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
