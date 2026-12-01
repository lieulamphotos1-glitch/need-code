package generateparentheses

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func checkParentheses(got, want []string) error {
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("danh sách chuỗi ngoặc không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

// catalanDP tính tập chuỗi ngoặc chuẩn độc lập bằng quy hoạch động Catalan: F[k] = "(" + a + ")" + b.
func catalanDP(n int) []string {
	dp := make([][]string, n+1)
	dp[0] = []string{""}
	for k := 1; k <= n; k++ {
		for i := 0; i < k; i++ {
			for _, inside := range dp[i] {
				for _, after := range dp[k-1-i] {
					dp[k] = append(dp[k], "("+inside+")"+after)
				}
			}
		}
	}
	return dp[n]
}

func TestSample(t *testing.T) {
	cases := []struct {
		id   string
		name string
		n    int
		want []string
	}{
		{
			"sample-1",
			"Ví dụ 1: n = 3 (5 chuỗi Catalan)",
			3,
			[]string{"((()))", "(()())", "(())()", "()(())", "()()()"},
		},
		{
			"sample-2",
			"Ví dụ 2: n = 1 (1 chuỗi cơ bản)",
			1,
			[]string{"()"},
		},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("n=%d", tc.n),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := generateParenthesis(tc.n)
			return testkit.MustJSON(got), checkParentheses(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		n    int
		want []string
	}{
		{
			"edge-n2",
			"n = 2 tạo đúng 2 chuỗi hợp lệ",
			"edge",
			2,
			[]string{"(())", "()()"},
		},
		{
			"hidden-n4",
			"n = 4 tạo đủ C_4 = 14 chuỗi phân biệt",
			"hidden",
			4,
			[]string{
				"(((())))", "((()()))", "((())())", "((()))()",
				"(()(()))", "(()()())", "(()())()", "(())(())",
				"(())()()", "()((()))", "()(()())", "()(())()",
				"()()(())", "()()()()",
			},
		},
		{
			"hidden-n5",
			"n = 5 tạo đủ C_5 = 42 chuỗi hợp lệ không trùng lặp",
			"hidden",
			5,
			catalanDP(5),
		},
		{
			"hidden-n6",
			"n = 6 tạo đủ C_6 = 132 chuỗi hợp lệ",
			"hidden",
			6,
			catalanDP(6),
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("n=%d", tc.n),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := generateParenthesis(tc.n)
			return testkit.MustJSON(got), checkParentheses(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		N int `json:"n"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if in.N < 1 || in.N > 8 {
		t.Fatalf("giá trị n phải nằm trong [1, 8], nhận %d", in.N)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := generateParenthesis(in.N)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []string
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("n=%d", in.N),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := generateParenthesis(in.N)
		return testkit.MustJSON(got), checkParentheses(got, want)
	})
}
