package longestrepeatingcharacterreplacement

import (
	"fmt"
	"os"
	"testing"

	"needcode/content/testkit"
)

func checkCharReplacement(got, want int) error {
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
		k    int
		want int
	}{
		{"sample-1", "Ví dụ 1: thay 2 ký tự đồng nhất cả chuỗi", "ABAB", 2, 4},
		{"sample-2", "Ví dụ 2: thay tối đa 1 ký tự", "AABABBA", 1, 4},
		{"sample-3", "Ví dụ 3: k = 0 trên chuỗi đồng nhất", "AAAA", 0, 4},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("s=%s, k=%d", testkit.MustJSON(tc.s), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := characterReplacement(tc.s, tc.k)
			return testkit.MustJSON(got), checkCharReplacement(got, tc.want)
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
		k    int
		want int
	}{
		{"edge-single", "Chuỗi 1 ký tự với k = 0", "edge", "Z", 0, 1},
		{"edge-k-zero", "k = 0 tìm đoạn ký tự liên tiếp dài nhất", "edge", "ABBBCC", 0, 3},
		{"edge-k-full", "k bằng toàn bộ độ dài chuỗi", "edge", "ABCDE", 5, 5},
		{"hidden-prefix-diff", "Ký tự chủ đạo nằm sau tiền tố khác biệt", "hidden", "ABBB", 2, 4},
		{"hidden-center-window", "Đoạn tối ưu kẹp giữa hai đầu nhiễu", "hidden", "CABBABBC", 1, 5},
		{"hidden-multi-blocks", "Nhiều khối chữ cái nối tiếp nhau", "hidden", "AAABBBCCCCDD", 2, 6},
		{"hidden-all-distinct", "Tất cả ký tự phân biệt với k = 1", "hidden", "ABCDE", 1, 2},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("s=%s, k=%d", testkit.MustJSON(tc.s), tc.k),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := characterReplacement(tc.s, tc.k)
			return testkit.MustJSON(got), checkCharReplacement(got, tc.want)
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
		K int    `json:"k"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.S) < 1 || len(in.S) > 200000 {
		t.Fatalf("độ dài s phải nằm trong [1, 200000], nhận %d", len(in.S))
	}
	if in.K < 0 || in.K > len(in.S) {
		t.Fatalf("k phải nằm trong [0, %d], nhận %d", len(in.S), in.K)
	}
	for i := 0; i < len(in.S); i++ {
		if in.S[i] < 'A' || in.S[i] > 'Z' {
			t.Fatalf("ký tự tại vị trí %d phải là chữ in hoa A..Z, nhận %q", i, in.S[i])
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := characterReplacement(in.S, in.K)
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
		InputDisplay:    fmt.Sprintf("s=%s, k=%d", testkit.MustJSON(in.S), in.K),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := characterReplacement(in.S, in.K)
		return testkit.MustJSON(got), checkCharReplacement(got, want)
	})
}
