package gomapsandsets

import (
	"fmt"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-unique-sorted",
		Name:            "UniqueSorted loại trùng và sắp xếp tăng dần",
		Kind:            "sample",
		InputDisplay:    "nums=[4, 2, 4, -1, 2, 0]",
		ExpectedDisplay: "[-1, 0, 2, 4]",
	}, func() (string, error) {
		orig := []int{4, 2, 4, -1, 2, 0}
		got := UniqueSorted(orig)
		want := []int{-1, 0, 2, 4}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		if !slices.Equal(orig, []int{4, 2, 4, -1, 2, 0}) {
			return testkit.MustJSON(orig), fmt.Errorf("đã làm thay đổi slice đầu vào: %v", orig)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-intersection",
		Name:            "Intersection tìm phần tử chung duy nhất",
		Kind:            "sample",
		InputDisplay:    "a=[4, 9, 5, 9], b=[9, 4, 9, 8, 4]",
		ExpectedDisplay: "[4, 9]",
	}, func() (string, error) {
		a := []int{4, 9, 5, 9}
		b := []int{9, 4, 9, 8, 4}
		got := Intersection(a, b)
		want := []int{4, 9}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		if !slices.Equal(a, []int{4, 9, 5, 9}) || !slices.Equal(b, []int{9, 4, 9, 8, 4}) {
			return "", fmt.Errorf("đã làm thay đổi slice đầu vào a hoặc b")
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-most-frequent",
		Name:            "MostFrequentKey phá hòa theo thứ tự từ điển",
		Kind:            "sample",
		InputDisplay:    `words=["go", "rust", "go", "cpp", "rust"]`,
		ExpectedDisplay: `"go"`,
	}, func() (string, error) {
		got := MostFrequentKey([]string{"go", "rust", "go", "cpp", "rust"})
		want := "go"
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %q, kỳ vọng %q", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-tie-break-deterministic",
		Name:            "MostFrequentKey tất định qua nhiều lần chạy khi đồng hạng",
		Kind:            "hidden",
		InputDisplay:    `words gồm 5 từ (zebra, alpha, delta, beta, gamma), mỗi từ lặp 2 lần`,
		ExpectedDisplay: `"alpha"`,
	}, func() (string, error) {
		words := []string{
			"zebra", "alpha", "delta", "beta", "gamma",
			"gamma", "beta", "delta", "alpha", "zebra",
		}
		for i := 0; i < 25; i++ {
			got := MostFrequentKey(words)
			if got != "alpha" {
				return testkit.MustJSON(got), fmt.Errorf("lần chạy %d ra %q thay vì \"alpha\" (bị ảnh hưởng thứ tự lặp map)", i+1, got)
			}
		}
		return testkit.MustJSON("alpha"), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-negatives-and-zero",
		Name:            "Xử lý số âm, số 0 và không gian rời nhau",
		Kind:            "hidden",
		InputDisplay:    "a=[-10, 0, 5, -10, 0], b=[0, -10, 99]",
		ExpectedDisplay: "Intersection=[-10, 0], UniqueSorted=[-10, 0, 5]",
	}, func() (string, error) {
		a := []int{-10, 0, 5, -10, 0}
		b := []int{0, -10, 99}
		inter := Intersection(a, b)
		if !slices.Equal(inter, []int{-10, 0}) {
			return testkit.MustJSON(inter), fmt.Errorf("Intersection sai: nhận %v, kỳ vọng [-10 0]", inter)
		}
		uniq := UniqueSorted(a)
		if !slices.Equal(uniq, []int{-10, 0, 5}) {
			return testkit.MustJSON(uniq), fmt.Errorf("UniqueSorted sai: nhận %v, kỳ vọng [-10 0 5]", uniq)
		}
		disjoint := Intersection([]int{1, 2, 3}, []int{4, 5, 6})
		if len(disjoint) != 0 {
			return testkit.MustJSON(disjoint), fmt.Errorf("hai mảng rời nhau phải trả về rỗng, nhận %v", disjoint)
		}
		return testkit.MustJSON(inter), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-empty-and-single",
		Name:            "Biên nil, rỗng và một phần tử",
		Kind:            "edge",
		InputDisplay:    "UniqueSorted(nil), Intersection([], [1]), MostFrequentKey([])",
		ExpectedDisplay: "[], [], \"\"",
	}, func() (string, error) {
		if got := UniqueSorted(nil); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("UniqueSorted(nil) phải rỗng, nhận %v", got)
		}
		if got := UniqueSorted([]int{7, 7, 7}); !slices.Equal(got, []int{7}) {
			return testkit.MustJSON(got), fmt.Errorf("UniqueSorted([7,7,7]) sai: %v", got)
		}
		if got := Intersection(nil, []int{1, 2}); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("Intersection với nil phải rỗng, nhận %v", got)
		}
		if got := Intersection([]int{1, 2}, []int{}); len(got) != 0 {
			return testkit.MustJSON(got), fmt.Errorf("Intersection với rỗng phải rỗng, nhận %v", got)
		}
		if got := MostFrequentKey(nil); got != "" {
			return testkit.MustJSON(got), fmt.Errorf("MostFrequentKey(nil) phải trả về \"\", nhận %q", got)
		}
		if got := MostFrequentKey([]string{}); got != "" {
			return testkit.MustJSON(got), fmt.Errorf("MostFrequentKey([]) phải trả về \"\", nhận %q", got)
		}
		if got := MostFrequentKey([]string{"duy-nhat"}); got != "duy-nhat" {
			return testkit.MustJSON(got), fmt.Errorf("MostFrequentKey 1 phần tử sai: nhận %q", got)
		}
		return "ok", nil
	})

	runPerf(t)
}
