package longestcommonsubsequence

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkLCS(got, want int) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %d, kỳ vọng %d", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id    string
		name  string
		text1 string
		text2 string
		want  int
	}{
		{"sample-1", "Ví dụ 1: \"abcde\" và \"ace\"", "abcde", "ace", 3},
		{"sample-2", "Ví dụ 2: hai chuỗi giống hệt nhau", "abc", "abc", 3},
		{"sample-3", "Ví dụ 3: không có ký tự chung", "abc", "def", 0},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("text1=%q, text2=%q", tc.text1, tc.text2),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := longestCommonSubsequence(tc.text1, tc.text2)
			return fmt.Sprintf("%d", got), checkLCS(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id    string
		name  string
		kind  string
		text1 string
		text2 string
		want  int
	}{
		{"edge-single-match", "Biên 1 ký tự khớp nhau", "edge", "a", "a", 1},
		{"edge-single-miss", "Biên 1 ký tự khác nhau", "edge", "a", "b", 0},
		{"hidden-repeat-char", "Ký tự lặp không được đếm hai lần", "hidden", "bl", "yby", 1},
		{"hidden-order", "Tôn trọng thứ tự xuất hiện của xâu con", "hidden", "ezupkr", "ubmrapg", 2},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("text1=%q, text2=%q", tc.text1, tc.text2),
			ExpectedDisplay: fmt.Sprintf("%d", tc.want),
		}, func() (string, error) {
			got := longestCommonSubsequence(tc.text1, tc.text2)
			return fmt.Sprintf("%d", got), checkLCS(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Text1 string `json:"text1"`
		Text2 string `json:"text2"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Text1) < 1 || len(in.Text1) > 1000 || len(in.Text2) < 1 || len(in.Text2) > 1000 {
		t.Fatalf("độ dài mỗi chuỗi phải nằm trong [1, 1000], nhận %d và %d", len(in.Text1), len(in.Text2))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := longestCommonSubsequence(in.Text1, in.Text2)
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
		InputDisplay:    fmt.Sprintf("text1=%q, text2=%q", in.Text1, in.Text2),
		ExpectedDisplay: fmt.Sprintf("%d", want),
	}, func() (string, error) {
		got := longestCommonSubsequence(in.Text1, in.Text2)
		return fmt.Sprintf("%d", got), checkLCS(got, want)
	})
}
