package groupanagrams

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkGroups(got, want [][]string) error {
	if !testkit.EqualUnorderedNested(got, want) {
		return fmt.Errorf("các nhóm không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func isLowerASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		strs []string
		want [][]string
	}{
		{
			"sample-1",
			"Ví dụ 1: nhiều nhóm đảo chữ",
			[]string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}},
		},
		{
			"sample-2",
			"Ví dụ 2: một chuỗi rỗng",
			[]string{""},
			[][]string{{""}},
		},
		{
			"sample-3",
			"Ví dụ 3: một ký tự đơn",
			[]string{"a"},
			[][]string{{"a"}},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("strs=%s", testkit.MustJSON(tc.strs)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := groupAnagrams(slices.Clone(tc.strs))
			return testkit.MustJSON(got), checkGroups(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		strs []string
		want [][]string
	}{
		{
			"edge-multi-empty",
			"Nhiều chuỗi rỗng vào cùng một nhóm",
			"edge",
			[]string{"", "", ""},
			[][]string{{"", "", ""}},
		},
		{
			"edge-all-distinct",
			"Mọi chuỗi thuộc các nhóm riêng biệt",
			"edge",
			[]string{"abc", "def", "ghi"},
			[][]string{{"abc"}, {"def"}, {"ghi"}},
		},
		{
			"hidden-dup-words",
			"Giữ nguyên các chuỗi lặp y hệt trong nhóm",
			"hidden",
			[]string{"ab", "ba", "ab", "cd"},
			[][]string{{"ab", "ba", "ab"}, {"cd"}},
		},
		{
			"hidden-collision-trap",
			"Tránh va chạm khi tần suất có 2 chữ số",
			"hidden",
			[]string{"bdddddddddd", "bbbbbbbbbbc"},
			[][]string{{"bdddddddddd"}, {"bbbbbbbbbbc"}},
		},
		{
			"hidden-varying-len",
			"Cùng ký tự nhưng khác độ dài",
			"hidden",
			[]string{"a", "aa", "aaa", "a", "aa"},
			[][]string{{"a", "a"}, {"aa", "aa"}, {"aaa"}},
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("strs=%s", testkit.MustJSON(tc.strs)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := groupAnagrams(slices.Clone(tc.strs))
			return testkit.MustJSON(got), checkGroups(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Strs []string `json:"strs"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Strs) > 20000 {
		t.Fatalf("số lượng chuỗi không được vượt quá 20000, nhận %d", len(in.Strs))
	}
	for i, s := range in.Strs {
		if len(s) > 200 {
			t.Fatalf("chuỗi tại vị trí %d dài quá 200 ký tự", i)
		}
		if !isLowerASCII(s) {
			t.Fatalf("chuỗi tại vị trí %d chứa ký tự ngoài phạm vi 'a' đến 'z'", i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := groupAnagrams(slices.Clone(in.Strs))
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want [][]string
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("strs=%s", testkit.MustJSON(in.Strs)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := groupAnagrams(slices.Clone(in.Strs))
		return testkit.MustJSON(got), checkGroups(got, want)
	})
}
