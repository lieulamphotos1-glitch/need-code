package reversestring

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func formatCharSlice(b []byte) string {
	chars := make([]string, len(b))
	for i, c := range b {
		chars[i] = string(c)
	}
	return testkit.MustJSON(chars)
}

func runReverseCase(t *testing.T, id, name, kind, input, want string) {
	t.Helper()
	orig := []byte(input)
	wantBytes := []byte(want)
	// Chụp hiển thị đầu vào TRƯỚC khi gọi hàm sửa đổi tại chỗ để không bao giờ bị ghi đè.
	inputDisplay := fmt.Sprintf("s=%s", formatCharSlice(orig))
	expectedDisplay := formatCharSlice(wantBytes)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              id,
		Name:            name,
		Kind:            kind,
		InputDisplay:    inputDisplay,
		ExpectedDisplay: expectedDisplay,
	}, func() (string, error) {
		buf := slices.Clone(orig)
		reverseString(buf)
		actual := formatCharSlice(buf)
		if !bytes.Equal(buf, wantBytes) {
			return actual, fmt.Errorf("kết quả sai: nhận %s, kỳ vọng %s", actual, expectedDisplay)
		}
		return actual, nil
	})
}

func TestSample(t *testing.T) {
	runReverseCase(t, "sample-1", "Ví dụ 1: độ dài lẻ", "sample", "hello", "olleh")
	runReverseCase(t, "sample-2", "Ví dụ 2: độ dài chẵn phân biệt hoa thường", "sample", "Hannah", "hannaH")
}

func TestAll(t *testing.T) {
	TestSample(t)

	runReverseCase(t, "edge-empty", "Mảng rỗng", "edge", "", "")
	runReverseCase(t, "edge-single", "Một ký tự duy nhất", "edge", "a", "a")
	runReverseCase(t, "edge-two", "Hai ký tự", "edge", "ab", "ba")
	runReverseCase(t, "hidden-palindrome", "Chuỗi vốn đã đối xứng", "hidden", "racecar", "racecar")
	runReverseCase(t, "hidden-symbols", "Chứa khoảng trắng, chữ số và dấu câu", "hidden", "Go 1.27!", "!72.1 oG")

	runPerf(t)
}

func parseCustomBytes(raw json.RawMessage) ([]byte, error) {
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return []byte(str), nil
	}
	var chars []string
	if err := json.Unmarshal(raw, &chars); err == nil {
		out := make([]byte, len(chars))
		for i, ch := range chars {
			if len(ch) != 1 {
				return nil, fmt.Errorf("phần tử s[%d] phải là đúng 1 byte ASCII, nhận %q", i, ch)
			}
			out[i] = ch[0]
		}
		return out, nil
	}
	return nil, fmt.Errorf("trường s phải là chuỗi hoặc mảng ký tự ASCII")
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		S json.RawMessage `json:"s"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	orig, err := parseCustomBytes(in.S)
	if err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(orig) > 200000 {
		t.Fatalf("độ dài s không được vượt quá 200000, nhận %d", len(orig))
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		buf := slices.Clone(orig)
		reverseString(buf)
		if err := testkit.WriteCustomExpected(string(buf)); err != nil {
			t.Fatal(err)
		}
		return
	}
	var wantStr string
	if err := testkit.ReadCustomExpected(&wantStr); err != nil {
		t.Fatal(err)
	}
	runReverseCase(t, "custom-1", "Test tùy chỉnh", "custom", string(orig), wantStr)
}
