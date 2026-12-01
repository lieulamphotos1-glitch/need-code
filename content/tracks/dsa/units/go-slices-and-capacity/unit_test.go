package goslicesandcapacity

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-clone",
		Name:            "CloneAndAppend không làm hỏng backing array gốc",
		Kind:            "sample",
		InputDisplay:    "backing=[1,2,3,99,88], src=backing[:3], extra=[4,5]",
		ExpectedDisplay: "out=[1,2,3,4,5], backing=[1,2,3,99,88]",
	}, func() (string, error) {
		backing := []int{1, 2, 3, 99, 88}
		src := backing[:3]
		got := CloneAndAppend(src, 4, 5)
		want := []int{1, 2, 3, 4, 5}
		if !slices.Equal(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		if !slices.Equal(backing, []int{1, 2, 3, 99, 88}) {
			return testkit.MustJSON(backing), fmt.Errorf("đã làm hỏng backing array gốc: %v", backing)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-chunk",
		Name:            "ChunkSlice chia đoạn chuẩn",
		Kind:            "sample",
		InputDisplay:    "nums=[10,20,30,40,50], size=2",
		ExpectedDisplay: "[[10,20],[30,40],[50]]",
	}, func() (string, error) {
		got := ChunkSlice([]int{10, 20, 30, 40, 50}, 2)
		want := [][]int{{10, 20}, {30, 40}, {50}}
		if !reflect.DeepEqual(got, want) {
			return testkit.MustJSON(got), fmt.Errorf("nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "remove-middle",
		Name:            "RemoveAtOrderPreserved giữ nguyên slice gốc",
		Kind:            "hidden",
		InputDisplay:    "nums=[1,2,3,4], idx=1",
		ExpectedDisplay: "[1,3,4]",
	}, func() (string, error) {
		orig := []int{1, 2, 3, 4}
		got := RemoveAtOrderPreserved(orig, 1)
		if !slices.Equal(got, []int{1, 3, 4}) {
			return testkit.MustJSON(got), fmt.Errorf("nhận %v, kỳ vọng [1 3 4]", got)
		}
		if !slices.Equal(orig, []int{1, 2, 3, 4}) {
			return testkit.MustJSON(orig), fmt.Errorf("slice gốc bị sửa đổi thành %v", orig)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-bounds",
		Name:            "Biên ngoài phạm vi và slice rỗng",
		Kind:            "edge",
		InputDisplay:    "RemoveAt([5,6], 9), ChunkSlice([], 3), ChunkSlice([1,2], 0)",
		ExpectedDisplay: "[5,6], [], []",
	}, func() (string, error) {
		r := RemoveAtOrderPreserved([]int{5, 6}, 9)
		if !slices.Equal(r, []int{5, 6}) {
			return testkit.MustJSON(r), fmt.Errorf("RemoveAt ngoài biên sai: %v", r)
		}
		c1 := ChunkSlice(nil, 3)
		c2 := ChunkSlice([]int{1, 2}, 0)
		if len(c1) != 0 || len(c2) != 0 {
			return "", fmt.Errorf("ChunkSlice rỗng/size<=0 phải trả về rỗng")
		}
		// Kiểm tra append vào chunk 0 không ghi đè sang chunk 1
		ch := ChunkSlice([]int{1, 2, 3, 4}, 2)
		_ = append(ch[0], 999)
		if !slices.Equal(ch[1], []int{3, 4}) {
			return testkit.MustJSON(ch[1]), fmt.Errorf("append vào chunk 0 đã ghi đè sang chunk 1: %v", ch[1])
		}
		return "ok", nil
	})

	runPerf(t)
}
