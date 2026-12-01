package validparentheses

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

func isBracketString(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', ')', '[', ']', '{', '}':
		default:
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
		want bool
	}{
		{"sample-1", "Ví dụ 1: cặp ngoặc tròn đơn giản", "()", true},
		{"sample-2", "Ví dụ 2: ba loại ngoặc nối tiếp", "()[]{}", true},
		{"sample-3", "Ví dụ 3: sai loại ngoặc đóng", "(]", false},
		{"sample-4", "Ví dụ 4: ngoặc lồng nhau hợp lệ", "([])", true},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isValid(tc.s)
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
		want bool
	}{
		{"edge-single-open", "Một ngoặc mở đơn lẻ", "edge", "(", false},
		{"edge-single-close", "Một ngoặc đóng đơn lẻ", "edge", "]", false},
		{"edge-cross", "Hai cặp ngoặc đan chéo nhau", "edge", "([)]", false},
		{"edge-unclosed", "Toàn bộ là ngoặc mở không đóng", "edge", "((((", false},
		{"edge-extra-close", "Dư ngoặc đóng sau cặp hợp lệ", "edge", "()}", false},
		{"hidden-deep-nested", "Lồng nhau nhiều tầng đối xứng", "hidden", "({[({[]})]})", true},
		{"hidden-mixed-seq", "Kết hợp nhiều khối lồng và nối tiếp", "hidden", "(()[]{})([{}]){}", true},
		{"hidden-unclosed-tail", "Hợp lệ ở đầu nhưng dư ngoặc mở ở cuối", "hidden", "({[]}){", false},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(tc.s)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := isValid(tc.s)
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
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.S) < 1 || len(in.S) > 200000 {
		t.Fatalf("độ dài s phải nằm trong [1, 200000], nhận %d", len(in.S))
	}
	if !isBracketString(in.S) {
		t.Fatalf("s chỉ được chứa các ký tự ngoặc '()[]{}'")
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := isValid(in.S)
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
		InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(in.S)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isValid(in.S)
		return testkit.MustJSON(got), checkBool(got, want)
	})
}
