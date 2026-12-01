package validpalindrome

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func runPalindromeCase(t *testing.T, id, name, kind, s string, want bool) {
	t.Helper()
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    fmt.Sprintf("s=%s", testkit.MustJSON(s)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := isPalindrome(s)
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %v, kỳ vọng %v", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestSample(t *testing.T) {
	runPalindromeCase(t, "sample-1", "Ví dụ 1: câu có dấu câu và chữ hoa", "sample", "A man, a plan, a canal: Panama", true)
	runPalindromeCase(t, "sample-2", "Ví dụ 2: không đối xứng", "sample", "race a car", false)
	runPalindromeCase(t, "sample-3", "Ví dụ 3: chỉ gồm khoảng trắng", "sample", " ", true)
}

func TestAll(t *testing.T) {
	TestSample(t)

	runPalindromeCase(t, "edge-empty", "Chuỗi rỗng", "edge", "", true)
	runPalindromeCase(t, "edge-punct-only", "Toàn bộ là dấu câu và ký hiệu", "edge", ".,!?:;---", true)
	runPalindromeCase(t, "edge-digit-trap", "Bẫy lệch mã ASCII 32 giữa số 0 và chữ P", "edge", "0P", false)
	runPalindromeCase(t, "edge-digits-ok", "Kết hợp chữ cái và chữ số đối xứng", "edge", "1a2B2a1", true)
	runPalindromeCase(t, "hidden-underscore", "Bỏ qua dấu gạch dưới không phải alphanumeric", "hidden", "ab_a", true)
	runPalindromeCase(t, "hidden-mixed", "Câu dài có dấu nháy đơn", "hidden", "No 'x' in Nixon", true)
	runPalindromeCase(t, "hidden-mismatch", "Lệch ở ký tự cuối cùng", "hidden", "abccba1", false)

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
		t.Fatalf("độ dài s không được vượt quá 200000, nhận %d", len(in.S))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		if err := testkit.WriteCustomExpected(isPalindrome(in.S)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	runPalindromeCase(t, "custom-1", "Test tùy chỉnh", "custom", in.S, want)
}
