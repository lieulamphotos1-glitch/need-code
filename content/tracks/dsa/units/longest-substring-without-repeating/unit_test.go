package longestsubstringwithoutrepeating

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkLongestSubstr(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		s    string
		want int
	}{
		{"sample-1", "Ví dụ 1: chuỗi lặp chu kỳ abc", "abcabcbb", 3},
		{"sample-2", "Ví dụ 2: toàn bộ ký tự giống nhau", "bbbbb", 1},
		{"sample-3", "Ví dụ 3: phân biệt substring và subsequence", "pwwkew", 3},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := lengthOfLongestSubstring(tc.s)
			return testkit.MustJSON(got), checkLongestSubstr(got, tc.want)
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
		want int
	}{
		{"edge-empty", "Chuỗi rỗng", "edge", "", 0},
		{"edge-space", "Một dấu cách duy nhất", "edge", " ", 1},
		{"edge-abba", "Bẫy lùi con trỏ L trên chuỗi abba", "edge", "abba", 2},
		{"edge-ascii-symbols", "Chứa số, dấu cách và ký tự đặc biệt ASCII", "edge", "a!@# $%^a", 8},
		{"hidden-dvdf", "Cửa sổ tối ưu bắt đầu sau ký tự trùng đầu tiên", "hidden", "dvdf", 3},
		{"hidden-all-unique", "Toàn bộ chuỗi đều là ký tự phân biệt", "hidden", "abcdef012345", 12},
		{"hidden-tail-best", "Đoạn dài nhất nằm ở cuối chuỗi", "hidden", "aabcbdefgh", 7},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := lengthOfLongestSubstring(tc.s)
			return testkit.MustJSON(got), checkLongestSubstr(got, tc.want)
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
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.S) > 200000 {
		t.Fatalf("độ dài s phải <= 200000, nhận %d", len(in.S))
	}
	for i := 0; i < len(in.S); i++ {
		if in.S[i] >= 128 {
			t.Fatalf("ký tự tại vị trí %d vượt ngoài bảng mã ASCII (0..127)", i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := lengthOfLongestSubstring(in.S)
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
		InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(in.S)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := lengthOfLongestSubstring(in.S)
		return testkit.MustJSON(got), checkLongestSubstr(got, want)
	})
}
