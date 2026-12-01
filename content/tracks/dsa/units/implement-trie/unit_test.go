package implementtrie

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func boolPtr(v bool) *bool {
	return &v
}

func isLowerASCII(s string) bool {
	if len(s) == 0 || len(s) > 2000 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

func validateOps(ops []string, args [][]string) error {
	if len(ops) < 1 || len(ops) > 50000 {
		return fmt.Errorf("số thao tác phải nằm trong [1, 50000], nhận %d", len(ops))
	}
	if len(ops) != len(args) {
		return fmt.Errorf("số phần tử ops (%d) phải bằng số phần tử args (%d)", len(ops), len(args))
	}
	for i, op := range ops {
		switch op {
		case "Trie":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (Trie) không nhận tham số", i)
			}
		case "insert", "search", "startsWith":
			if len(args[i]) != 1 {
				return fmt.Errorf("lệnh thứ %d (%s) cần đúng 1 tham số chuỗi", i, op)
			}
			if !isLowerASCII(args[i][0]) {
				return fmt.Errorf("lệnh thứ %d (%s) có chuỗi %q không hợp lệ (chỉ nhận 'a'..'z', độ dài 1..2000)", i, op, args[i][0])
			}
		default:
			return fmt.Errorf("lệnh không được hỗ trợ tại vị trí %d: %q", i, op)
		}
	}
	return nil
}

func executeTrie(ops []string, args [][]string) []*bool {
	tr := Constructor()
	out := make([]*bool, len(ops))
	for i, op := range ops {
		switch op {
		case "Trie":
			tr = Constructor()
		case "insert":
			tr.Insert(args[i][0])
		case "search":
			v := tr.Search(args[i][0])
			out[i] = &v
		case "startsWith":
			v := tr.StartsWith(args[i][0])
			out[i] = &v
		}
	}
	return out
}

func checkOpResults(got, want []*bool) error {
	if len(got) != len(want) {
		return fmt.Errorf("độ dài kết quả không khớp: nhận %d, kỳ vọng %d", len(got), len(want))
	}
	for i := range want {
		if got[i] == nil && want[i] == nil {
			continue
		}
		if got[i] == nil || want[i] == nil {
			return fmt.Errorf("sai khác tại thao tác %d: nhận %s, kỳ vọng %s", i, testkit.MustJSON(got[i]), testkit.MustJSON(want[i]))
		}
		if *got[i] != *want[i] {
			return fmt.Errorf("sai giá trị tại thao tác %d: nhận %t, kỳ vọng %t", i, *got[i], *want[i])
		}
	}
	return nil
}

func TestSample(t *testing.T) {
	ops := []string{"Trie", "insert", "search", "search", "startsWith", "insert", "search"}
	args := [][]string{{}, {"apple"}, {"apple"}, {"app"}, {"app"}, {"app"}, {"app"}}
	want := []*bool{nil, nil, boolPtr(true), boolPtr(false), boolPtr(true), nil, boolPtr(true)}

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-1",
		Name:            "Ví dụ 1: chèn apple, phân biệt search với startsWith cho app",
		Kind:            "sample",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(ops), testkit.MustJSON(args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeTrie(ops, args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id   string
		name string
		kind string
		ops  []string
		args [][]string
		want []*bool
	}{
		{
			id:   "edge-empty-trie",
			name: "Truy vấn search và startsWith trên Trie rỗng",
			kind: "edge",
			ops:  []string{"Trie", "search", "startsWith", "search"},
			args: [][]string{{}, {"a"}, {"a"}, {"abc"}},
			want: []*bool{nil, boolPtr(false), boolPtr(false), boolPtr(false)},
		},
		{
			id:   "edge-single-char-bounds",
			name: "Từ 1 ký tự tại hai biên chữ cái 'a' và 'z', chèn trùng lặp",
			kind: "edge",
			ops:  []string{"Trie", "insert", "insert", "insert", "search", "search", "search", "startsWith", "startsWith"},
			args: [][]string{{}, {"a"}, {"z"}, {"a"}, {"a"}, {"z"}, {"m"}, {"a"}, {"az"}},
			want: []*bool{nil, nil, nil, nil, boolPtr(true), boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "edge-nested-prefixes",
			name: "Chuỗi tiền tố lồng nhau: chèn từ dài trước rồi chèn dần từ ngắn",
			kind: "edge",
			ops:  []string{"Trie", "insert", "search", "search", "startsWith", "startsWith", "insert", "search", "search", "startsWith"},
			args: [][]string{{}, {"abcd"}, {"a"}, {"abc"}, {"a"}, {"abc"}, {"ab"}, {"ab"}, {"abcd"}, {"abcde"}},
			want: []*bool{nil, nil, boolPtr(false), boolPtr(false), boolPtr(true), boolPtr(true), nil, boolPtr(true), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "edge-sibling-branches",
			name: "Nhiều nhánh rẽ song song từ cùng tiền tố chung",
			kind: "edge",
			ops:  []string{"Trie", "insert", "insert", "insert", "insert", "search", "search", "search", "startsWith", "startsWith", "search"},
			args: [][]string{{}, {"app"}, {"apt"}, {"ape"}, {"bat"}, {"apt"}, {"ap"}, {"apx"}, {"ap"}, {"ba"}, {"bats"}},
			want: []*bool{nil, nil, nil, nil, nil, boolPtr(true), boolPtr(false), boolPtr(false), boolPtr(true), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "hidden-long-word",
			name: "Từ dài 500 ký tự và kiểm tra tiền tố sát cuối",
			kind: "hidden",
			ops:  []string{"Trie", "insert", "search", "search", "startsWith", "startsWith"},
			args: [][]string{
				{},
				{strings.Repeat("ab", 250)},
				{strings.Repeat("ab", 250)},
				{strings.Repeat("ab", 249) + "a"},
				{strings.Repeat("ab", 249) + "a"},
				{strings.Repeat("ab", 250) + "a"},
			},
			want: []*bool{nil, nil, boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(false)},
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(tc.ops), testkit.MustJSON(tc.args)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := executeTrie(tc.ops, tc.args)
			return testkit.MustJSON(got), checkOpResults(got, tc.want)
		})
	}

	// Kịch bản tổng hợp 600 từ đa nhánh, đối chiếu cả Search lẫn StartsWith với tập chuẩn.
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-multi-branch-oracle",
		Name:            "Đối chiếu 600 từ đa nhánh với 1800 truy vấn Search và StartsWith",
		Kind:            "hidden",
		InputDisplay:    "600 từ sinh từ tổ hợp 4 chữ cái, kiểm tra toàn bộ tiền tố và từ gần giống",
		ExpectedDisplay: "khớp hoàn toàn mọi truy vấn Search và StartsWith",
	}, func() (string, error) {
		tr := Constructor()
		wordSet := make(map[string]bool)
		prefixSet := make(map[string]bool)

		prefixes := []string{"go", "got", "golang", "trie", "tree", "track"}
		suffixes := []string{"a", "ab", "ac", "ba", "bc", "ca", "cb", "d", "de", "z"}
		for _, p := range prefixes {
			for i, s := range suffixes {
				for j := 0; j < 10; j++ {
					w := fmt.Sprintf("%s%s%c%c", p, s, byte('a'+(i+j)%26), byte('a'+(j*3)%26))
					tr.Insert(w)
					wordSet[w] = true
					for k := 1; k <= len(w); k++ {
						prefixSet[w[:k]] = true
					}
				}
			}
		}

		for w := range wordSet {
			if !tr.Search(w) {
				return fmt.Sprintf("Search(%q)=false", w), fmt.Errorf("kỳ vọng Search(%q) = true", w)
			}
			if !tr.StartsWith(w[:len(w)-1]) {
				return fmt.Sprintf("StartsWith(%q)=false", w[:len(w)-1]), fmt.Errorf("kỳ vọng StartsWith(%q) = true", w[:len(w)-1])
			}
			miss := w + "q"
			if !wordSet[miss] && tr.Search(miss) {
				return fmt.Sprintf("Search(%q)=true", miss), fmt.Errorf("kỳ vọng Search(%q) = false", miss)
			}
		}
		for p := range prefixSet {
			if !tr.StartsWith(p) {
				return fmt.Sprintf("StartsWith(%q)=false", p), fmt.Errorf("kỳ vọng StartsWith(%q) = true", p)
			}
			wantExact := wordSet[p]
			if gotExact := tr.Search(p); gotExact != wantExact {
				return fmt.Sprintf("Search(%q)=%t", p, gotExact), fmt.Errorf("kỳ vọng Search(%q) = %t", p, wantExact)
			}
		}
		for _, bad := range []string{"xyz", "gox", "triex", "zz"} {
			if tr.StartsWith(bad) {
				return fmt.Sprintf("StartsWith(%q)=true", bad), fmt.Errorf("kỳ vọng StartsWith(%q) = false", bad)
			}
		}
		return "khớp toàn bộ truy vấn trên 600 từ", nil
	})

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Ops  []string   `json:"ops"`
		Args [][]string `json:"args"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if err := validateOps(in.Ops, in.Args); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := executeTrie(in.Ops, in.Args)
		if err := testkit.WriteCustomExpected(ans); err != nil {
			t.Fatal(err)
		}
		return
	}
	var want []*bool
	if err := testkit.ReadCustomExpected(&want); err != nil {
		t.Fatal(err)
	}
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "custom-1",
		Name:            "Test tùy chỉnh",
		Kind:            "custom",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(in.Ops), testkit.MustJSON(in.Args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeTrie(in.Ops, in.Args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}
