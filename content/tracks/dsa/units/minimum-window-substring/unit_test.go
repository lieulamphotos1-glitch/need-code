package minimumwindowsubstring

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkMinWindow(got, want string) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %q, kỳ vọng %q", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		s    string
		t    string
		want string
	}{
		{"sample-1", "Ví dụ 1: chuỗi con ngắn nhất BANC", "ADOBECODEBANC", "ABC", "BANC"},
		{"sample-2", "Ví dụ 2: chuỗi đơn khớp chính xác", "a", "a", "a"},
		{"sample-3", "Ví dụ 3: thiếu số lần lặp ký tự", "a", "aa", ""},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("s=%s, t=%s", testkit.MustJSON(tc.s), testkit.MustJSON(tc.t)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := minWindow(tc.s, tc.t)
			return testkit.MustJSON(got), checkMinWindow(got, tc.want)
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
		want string
	}{
		{"edge-s-shorter", "Chuỗi s ngắn hơn t", "edge", "ab", "abc", ""},
		{"edge-no-match", "Không chứa ký tự đích nào", "edge", "ABCDEFG", "XYZ", ""},
		{"edge-case-sensitive", "Phân biệt chữ hoa và chữ thường", "edge", "aAbBcC", "Ab", "Ab"},
		{"hidden-dup-target", "Chuỗi đích t có ký tự lặp và s có dư ở đầu", "hidden", "BBAAC", "ABA", "BAA"},
		{"hidden-dup-tail", "Ba ký tự lặp nằm gọn ở cuối chuỗi", "hidden", "aaflslflsldkalskaaa", "aaa", "aaa"},
		{"hidden-shrink-tight", "Co cửa sổ qua nhiều ký tự thừa ở giữa", "hidden", "cabwefgewcwaefgcf", "cae", "cwae"},
		{"hidden-exact-whole", "Cả chuỗi s là cửa sổ ngắn nhất duy nhất", "hidden", "xaybz", "xz", "xaybz"},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("s=%s, t=%s", testkit.MustJSON(tc.s), testkit.MustJSON(tc.t)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := minWindow(tc.s, tc.t)
			return testkit.MustJSON(got), checkMinWindow(got, tc.want)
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
	if len(in.S) < 1 || len(in.S) > 200000 {
		t.Fatalf("độ dài s phải nằm trong [1, 200000], nhận %d", len(in.S))
	}
	if len(in.T) < 1 || len(in.T) > 200000 {
		t.Fatalf("độ dài t phải nằm trong [1, 200000], nhận %d", len(in.T))
	}
	for i := 0; i < len(in.S); i++ {
		if in.S[i] >= 128 {
			t.Fatalf("ký tự s[%d] vượt ngoài bảng mã ASCII (0..127)", i)
		}
	}
	for i := 0; i < len(in.T); i++ {
		if in.T[i] >= 128 {
			t.Fatalf("ký tự t[%d] vượt ngoài bảng mã ASCII (0..127)", i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := minWindow(in.S, in.T)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want string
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
		got := minWindow(in.S, in.T)
		return testkit.MustJSON(got), checkMinWindow(got, want)
	})
}
