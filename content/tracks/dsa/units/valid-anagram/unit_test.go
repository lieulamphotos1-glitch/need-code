package validanagram

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkBool(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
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
		s    string
		t    string
		want bool
	}{
		{"sample-1", "Ví dụ 1: hai chuỗi đảo chữ hợp lệ", "anagram", "nagaram", true},
		{"sample-2", "Ví dụ 2: khác ký tự", "rat", "car", false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("s=%s, t=%s", testkit.MustJSON(tc.s), testkit.MustJSON(tc.t)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isAnagram(tc.s, tc.t)
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		s    string
		t    string
		want bool
	}{
		{"edge-diff-len", "Độ dài khác nhau", "edge", "ab", "a", false},
		{"edge-single-same", "Một ký tự giống nhau", "edge", "z", "z", true},
		{"edge-single-diff", "Một ký tự khác nhau", "edge", "a", "b", false},
		{"hidden-diff-freq", "Cùng tập ký tự nhưng sai tần suất", "hidden", "aacc", "ccac", false},
		{"hidden-full-alpha", "Đủ 26 chữ cái đảo ngược", "hidden", "abcdefghijklmnopqrstuvwxyz", "zyxwvutsrqponmlkjihgfedcba", true},
		{"hidden-repeated", "Nhiều ký tự lặp đối xứng", "hidden", "aabbccddeeff", "ffeeddccbbaa", true},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("s=%s, t=%s", testkit.MustJSON(tc.s), testkit.MustJSON(tc.t)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isAnagram(tc.s, tc.t)
			return testkit.MustJSON(got), checkBool(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		S string `json:"s"`
		T string `json:"t"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.S) > 200000 || len(in.T) > 200000 {
		t.Fatalf("độ dài s và t không được vượt quá 200000")
	}
	if !isLowerASCII(in.S) || !isLowerASCII(in.T) {
		t.Fatalf("s và t chỉ được chứa chữ cái thường ASCII từ 'a' đến 'z'")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := isAnagram(in.S, in.T)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("s=%s, t=%s", testkit.MustJSON(in.S), testkit.MustJSON(in.T)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isAnagram(in.S, in.T)
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
