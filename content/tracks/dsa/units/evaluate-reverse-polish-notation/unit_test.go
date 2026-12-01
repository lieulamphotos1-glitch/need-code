package evalrpn

import (
	"fmt"
	"os"
	"slices"
	"strconv"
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

func validateRPN(tokens []string) error {
	if len(tokens) < 1 || len(tokens) > 100000 {
		return fmt.Errorf("độ dài tokens phải nằm trong [1, 100000], nhận %d", len(tokens))
	}
	stack := make([]int, 0, len(tokens))
	for i, tok := range tokens {
		switch tok {
		case "+", "-", "*", "/":
			if len(stack) < 2 {
				return fmt.Errorf("biểu thức RPN không hợp lệ tại vị trí %d (%q): thiếu toán hạng", i, tok)
			}
			a, b := stack[len(stack)-2], stack[len(stack)-1]
			stack = stack[:len(stack)-2]
			switch tok {
			case "+":
				stack = append(stack, a+b)
			case "-":
				stack = append(stack, a-b)
			case "*":
				stack = append(stack, a*b)
			case "/":
				if b == 0 {
					return fmt.Errorf("biểu thức RPN chia cho 0 tại vị trí %d", i)
				}
				stack = append(stack, a/b)
			}
		default:
			v, err := strconv.Atoi(tok)
			if err != nil {
				return fmt.Errorf("token không hợp lệ tại vị trí %d (%q): không phải toán tử hoặc số nguyên", i, tok)
			}
			stack = append(stack, v)
		}
	}
	if len(stack) != 1 {
		return fmt.Errorf("biểu thức RPN dư toán hạng sau khi tính (còn %d giá trị)", len(stack))
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id     string
		name   string
		tokens []string
		want   int
	}{
		{"sample-1", "Ví dụ 1: (2 + 1) * 3", []string{"2", "1", "+", "3", "*"}, 9},
		{"sample-2", "Ví dụ 2: 4 + (13 / 5)", []string{"4", "13", "5", "/", "+"}, 6},
		{"sample-3", "Ví dụ 3: biểu thức lồng nhiều tầng với số âm và chia cắt về 0", []string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}, 22},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("tokens=%s", testkit.MustJSON(tc.tokens)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := evalRPN(slices.Clone(tc.tokens))
			return testkit.MustJSON(got), checkInt(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id     string
		name   string
		kind   string
		tokens []string
		want   int
	}{
		{"edge-single-pos", "Một toán hạng duy nhất dương", "edge", []string{"42"}, 42},
		{"edge-single-neg", "Một toán hạng duy nhất âm", "edge", []string{"-7"}, -7},
		{"edge-sub-order", "Thứ tự toán hạng phép trừ (5 - 3)", "edge", []string{"5", "3", "-"}, 2},
		{"edge-div-trunc-neg", "Chia số âm cắt về 0 (-7 / 2 == -3)", "edge", []string{"-7", "2", "/"}, -3},
		{"edge-div-trunc-both-neg", "Chia hai số âm (-7 / -2 == 3)", "edge", []string{"-7", "-2", "/"}, 3},
		{"hidden-neg-chain", "Chuỗi phép tính kết hợp số âm và phép trừ", "hidden", []string{"-10", "-3", "/", "-2", "*", "-5", "-"}, -1},
		{"hidden-deep-stack", "Nhiều toán hạng tích lũy sâu trước khi cộng dồn", "hidden", []string{"1", "2", "3", "4", "5", "+", "+", "+", "+"}, 15},
		{"hidden-zero-result", "Nhân chia ra 0 ở giữa biểu thức", "hidden", []string{"3", "10", "/", "99", "*", "8", "-"}, -8},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("tokens=%s", testkit.MustJSON(tc.tokens)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := evalRPN(slices.Clone(tc.tokens))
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
		Tokens []string `json:"tokens"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if err := validateRPN(in.Tokens); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := evalRPN(slices.Clone(in.Tokens))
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
		InputDisplay:    fmt.Sprintf("tokens=%s", testkit.MustJSON(in.Tokens)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := evalRPN(slices.Clone(in.Tokens))
		return testkit.MustJSON(got), checkInt(got, want)
	})
}
