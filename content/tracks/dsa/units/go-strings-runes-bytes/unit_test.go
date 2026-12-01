package gostringsrunesbytes

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func TestSample(t *testing.T) {
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-reverse-vietnamese",
		Name:            "ReverseRunes đảo chuỗi tiếng Việt có dấu",
		Kind:            "sample",
		InputDisplay:    `s="Xin chào Việt Nam"`,
		ExpectedDisplay: `"maN tệiV oàhc niX"`,
	}, func() (string, error) {
		got := ReverseRunes("Xin chào Việt Nam")
		want := "maN tệiV oàhc niX"
		if !utf8.ValidString(got) {
			return testkit.MustJSON(got), fmt.Errorf("chuỗi trả về bị hỏng mã hóa UTF-8 (có thể đã đảo theo byte)")
		}
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %q, kỳ vọng %q", got, want)
		}
		return testkit.MustJSON(got), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-palindrome",
		Name:            "IsASCIIPalindrome bỏ qua dấu câu và hoa thường",
		Kind:            "sample",
		InputDisplay:    `"A man, a plan, a canal: Panama" và "race a car"`,
		ExpectedDisplay: "true và false",
	}, func() (string, error) {
		got1 := IsASCIIPalindrome("A man, a plan, a canal: Panama")
		got2 := IsASCIIPalindrome("race a car")
		if !got1 {
			return testkit.MustJSON(got1), fmt.Errorf("chuỗi đối xứng chuẩn bị trả về false")
		}
		if got2 {
			return testkit.MustJSON(got2), fmt.Errorf("chuỗi \"race a car\" không đối xứng nhưng trả về true")
		}
		return testkit.MustJSON([]bool{got1, got2}), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-join-builder",
		Name:            "JoinWithBuilder nối chuỗi có dấu phân cách",
		Kind:            "sample",
		InputDisplay:    `parts=["go", "1.27", "dsa"], sep="-"`,
		ExpectedDisplay: `"go-1.27-dsa"`,
	}, func() (string, error) {
		got := JoinWithBuilder([]string{"go", "1.27", "dsa"}, "-")
		want := "go-1.27-dsa"
		if got != want {
			return testkit.MustJSON(got), fmt.Errorf("kết quả sai: nhận %q, kỳ vọng %q", got, want)
		}
		return testkit.MustJSON(got), nil
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-unicode-runes",
		Name:            "ReverseRunes với nhiều ký tự đa byte tiếng Việt",
		Kind:            "hidden",
		InputDisplay:    `"đồng hồ", "Phở bò Hà Nội", "abcdef"`,
		ExpectedDisplay: `"ồh gnồđ", "iộN àH òb ởhP", "fedcba"`,
	}, func() (string, error) {
		cases := [][2]string{
			{"đồng hồ", "ồh gnồđ"},
			{"Phở bò Hà Nội", "iộN àH òb ởhP"},
			{"abcdef", "fedcba"},
		}
		for _, tc := range cases {
			got := ReverseRunes(tc[0])
			if !utf8.ValidString(got) || got != tc[1] {
				return testkit.MustJSON(got), fmt.Errorf("ReverseRunes(%q) nhận %q, kỳ vọng %q", tc[0], got, tc[1])
			}
		}
		return "ok", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-palindrome-digits",
		Name:            "IsASCIIPalindrome với chữ số và bẫy mã ASCII",
		Kind:            "hidden",
		InputDisplay:    `"0P", "1a2b2A1", "No 'x' in Nixon"`,
		ExpectedDisplay: "false, true, true",
	}, func() (string, error) {
		if IsASCIIPalindrome("0P") {
			return "true", fmt.Errorf(`"0P" không phải đối xứng (cẩn thận bẫy '0'+32=='P')`)
		}
		if !IsASCIIPalindrome("1a2b2A1") {
			return "false", fmt.Errorf(`"1a2b2A1" phải trả về true`)
		}
		if !IsASCIIPalindrome("No 'x' in Nixon") {
			return "false", fmt.Errorf(`"No 'x' in Nixon" phải trả về true`)
		}
		if !IsASCIIPalindrome("a! ệđồ !A") {
			return "false", fmt.Errorf(`chuỗi có ký tự ngoài ASCII xen giữa "a" và "A" phải trả về true`)
		}
		return "ok", nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-join-large",
		Name:            "JoinWithBuilder nối 2000 chuỗi nhỏ",
		Kind:            "hidden",
		InputDisplay:    "2000 phần tử lặp nối bằng dấu phẩy",
		ExpectedDisplay: "khớp hoàn toàn với strings.Join",
	}, func() (string, error) {
		parts := make([]string, 2000)
		for i := range parts {
			parts[i] = fmt.Sprintf("p%d", i)
		}
		got := JoinWithBuilder(parts, ",")
		want := strings.Join(parts, ",")
		if got != want {
			return fmt.Sprintf("len=%d", len(got)), fmt.Errorf("độ dài hoặc nội dung nối sai: nhận len=%d, kỳ vọng len=%d", len(got), len(want))
		}
		return fmt.Sprintf("len=%d", len(got)), nil
	})

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "edge-empty-and-single",
		Name:            "Biên chuỗi rỗng, dấu câu thuần và slice rỗng",
		Kind:            "edge",
		InputDisplay:    `ReverseRunes(""), IsASCIIPalindrome("   .,!?  "), JoinWithBuilder(["", "a", ""], ",")`,
		ExpectedDisplay: `"", true, ",a,"`,
	}, func() (string, error) {
		if got := ReverseRunes(""); got != "" {
			return testkit.MustJSON(got), fmt.Errorf("ReverseRunes rỗng sai: %q", got)
		}
		if got := ReverseRunes("đ"); got != "đ" {
			return testkit.MustJSON(got), fmt.Errorf("ReverseRunes 1 ký tự sai: %q", got)
		}
		if !IsASCIIPalindrome("") || !IsASCIIPalindrome("   .,!?  ") {
			return "false", fmt.Errorf("chuỗi rỗng hoặc chỉ có dấu câu phải là đối xứng (true)")
		}
		if got := JoinWithBuilder(nil, ","); got != "" {
			return testkit.MustJSON(got), fmt.Errorf("JoinWithBuilder(nil) sai: %q", got)
		}
		if got := JoinWithBuilder([]string{"một"}, ","); got != "một" {
			return testkit.MustJSON(got), fmt.Errorf("JoinWithBuilder 1 phần tử sai: %q", got)
		}
		if got := JoinWithBuilder([]string{"", "a", ""}, ","); got != ",a," {
			return testkit.MustJSON(got), fmt.Errorf("JoinWithBuilder với phần tử rỗng sai: nhận %q, kỳ vọng \",a,\"", got)
		}
		if got := JoinWithBuilder([]string{"a", "b"}, ""); got != "ab" {
			return testkit.MustJSON(got), fmt.Errorf("JoinWithBuilder với sep rỗng sai: nhận %q, kỳ vọng \"ab\"", got)
		}
		return "ok", nil
	})

	runPerf(t)
}
