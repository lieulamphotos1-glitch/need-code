package designaddandsearchwords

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

func validWord(s string, allowDot bool) bool {
	if len(s) == 0 || len(s) > 25 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			continue
		}
		if allowDot && s[i] == '.' {
			continue
		}
		return false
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
		case "WordDictionary":
			if len(args[i]) != 0 {
				return fmt.Errorf("lệnh thứ %d (WordDictionary) không nhận tham số", i)
			}
		case "addWord":
			if len(args[i]) != 1 {
				return fmt.Errorf("lệnh thứ %d (addWord) cần đúng 1 tham số chuỗi", i)
			}
			if !validWord(args[i][0], false) {
				return fmt.Errorf("lệnh thứ %d (addWord) có từ %q không hợp lệ (chỉ nhận 'a'..'z', độ dài 1..25)", i, args[i][0])
			}
		case "search":
			if len(args[i]) != 1 {
				return fmt.Errorf("lệnh thứ %d (search) cần đúng 1 tham số chuỗi", i)
			}
			if !validWord(args[i][0], true) {
				return fmt.Errorf("lệnh thứ %d (search) có mẫu %q không hợp lệ (chỉ nhận 'a'..'z' hoặc '.', độ dài 1..25)", i, args[i][0])
			}
		default:
			return fmt.Errorf("lệnh không được hỗ trợ tại vị trí %d: %q", i, op)
		}
	}
	return nil
}

func executeWordDict(ops []string, args [][]string) []*bool {
	wd := Constructor()
	out := make([]*bool, len(ops))
	for i, op := range ops {
		switch op {
		case "WordDictionary":
			wd = Constructor()
		case "addWord":
			wd.AddWord(args[i][0])
		case "search":
			v := wd.Search(args[i][0])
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

func referenceMatch(words []string, pattern string) bool {
	for _, w := range words {
		if len(w) != len(pattern) {
			continue
		}
		ok := true
		for i := 0; i < len(w); i++ {
			if pattern[i] != '.' && pattern[i] != w[i] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func TestSample(t *testing.T) {
	ops := []string{"WordDictionary", "addWord", "addWord", "addWord", "search", "search", "search", "search"}
	args := [][]string{{}, {"bad"}, {"dad"}, {"mad"}, {"pad"}, {"bad"}, {".ad"}, {"b.."}}
	want := []*bool{nil, nil, nil, nil, boolPtr(false), boolPtr(true), boolPtr(true), boolPtr(true)}

	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "sample-1",
		Name:            "Ví dụ 1: tìm kiếm chính xác và ký tự đại diện '.'",
		Kind:            "sample",
		InputDisplay:    fmt.Sprintf("ops=%s, args=%s", testkit.MustJSON(ops), testkit.MustJSON(args)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := executeWordDict(ops, args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}

func TestAll(t *testing.T) {
	TestSample(t)

	threeDots := strings.Repeat(".", 3)
	fourDots := strings.Repeat(".", 4)
	fiveDots := strings.Repeat(".", 5)

	hidden := []struct {
		id   string
		name string
		kind string
		ops  []string
		args [][]string
		want []*bool
	}{
		{
			id:   "edge-empty-dict",
			name: "Tìm kiếm wildcard trên từ điển rỗng",
			kind: "edge",
			ops:  []string{"WordDictionary", "search", "search", "search"},
			args: [][]string{{}, {"."}, {".."}, {"a"}},
			want: []*bool{nil, boolPtr(false), boolPtr(false), boolPtr(false)},
		},
		{
			id:   "edge-length-mismatch",
			name: "Kiểm tra chặt độ dài và cờ isEnd khi có dấu '.'",
			kind: "edge",
			ops:  []string{"WordDictionary", "addWord", "addWord", "search", "search", "search", "search", "search", "search", "search"},
			args: [][]string{{}, {"a"}, {"ab"}, {"."}, {".."}, {threeDots}, {"a."}, {".a"}, {".b"}, {"a.."}},
			want: []*bool{nil, nil, nil, boolPtr(true), boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "edge-backtrack-sibling",
			name: "Quay lui khi nhánh đầu của dấu '.' thất bại ở hậu tố",
			kind: "edge",
			ops:  []string{"WordDictionary", "addWord", "addWord", "addWord", "addWord", "search", "search", "search", "search"},
			args: [][]string{{}, {"cat"}, {"car"}, {"cut"}, {"cup"}, {"c.p"}, {"c.z"}, {"..t"}, {"..z"}},
			want: []*bool{nil, nil, nil, nil, nil, boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "edge-multiple-wildcards",
			name: "Nhiều dấu '.' ở đầu, giữa, cuối và mẫu toàn dấu '.'",
			kind: "edge",
			ops:  []string{"WordDictionary", "addWord", "addWord", "addWord", "search", "search", "search", "search", "search"},
			args: [][]string{{}, {"hello"}, {"world"}, {"a"}, {fiveDots}, {fourDots}, {"h.l.o"}, {".o.l."}, {".e.x."}},
			want: []*bool{nil, nil, nil, nil, boolPtr(true), boolPtr(false), boolPtr(true), boolPtr(true), boolPtr(false)},
		},
		{
			id:   "hidden-prefix-not-word",
			name: "Tiền tố chung không được khớp nhầm thành từ hoàn chỉnh",
			kind: "hidden",
			ops:  []string{"WordDictionary", "addWord", "search", "search", "addWord", "search", "search"},
			args: [][]string{{}, {"at"}, {"a"}, {"."}, {"and"}, {"a.."}, {"a."}},
			want: []*bool{nil, nil, boolPtr(false), boolPtr(false), nil, boolPtr(true), boolPtr(true)},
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
			got := executeWordDict(tc.ops, tc.args)
			return testkit.MustJSON(got), checkOpResults(got, tc.want)
		})
	}

	// Kịch bản đối chiếu 300 từ với hàng trăm truy vấn chứa 0, 1 và 2 dấu '.'
	testkit.RunCase(t, testkit.CaseSpec{
		ID:              "hidden-wildcard-oracle",
		Name:            "Đối chiếu 300 từ đa nhánh với bộ truy vấn 0, 1 và 2 ký tự đại diện",
		Kind:            "hidden",
		InputDisplay:    "300 từ độ dài 3 đến 5 cùng 450 truy vấn wildcard ngẫu nhiên cố định",
		ExpectedDisplay: "mọi kết quả Search khớp tuyệt đối với hàm kiểm tra tham chiếu",
	}, func() (string, error) {
		wd := Constructor()
		var words []string
		a := []byte{'a', 'b', 'c', 'm', 't', 'z'}
		for i := 0; i < len(a); i++ {
			for j := 0; j < len(a); j++ {
				for k := 0; k < len(a); k++ {
					if (i+j+k)%2 == 0 {
						w := string([]byte{a[i], a[j], a[k]})
						wd.AddWord(w)
						words = append(words, w)
					}
					if (i*3+j+k)%3 == 0 {
						w := string([]byte{a[i], a[j], a[k], a[(i+k)%len(a)]})
						wd.AddWord(w)
						words = append(words, w)
					}
				}
			}
		}

		queries := []string{
			"a.a", ".b.", "z..", "..z", ".x.", "a.z.", "m..m", ".t.a", "b..z",
			"zzzz", "aaaa", "a.a.a", "..", ".", "c.m", "t.z", "m.b.", ".z.t",
		}
		for i := 0; i < len(words); i += 3 {
			w := words[i]
			queries = append(queries, w)
			b1 := []byte(w)
			b1[0] = '.'
			queries = append(queries, string(b1))
			b2 := []byte(w)
			b2[len(b2)-1] = '.'
			if len(b2) >= 2 {
				b2[1] = '.'
			}
			queries = append(queries, string(b2))
		}

		for _, q := range queries {
			got := wd.Search(q)
			want := referenceMatch(words, q)
			if got != want {
				return fmt.Sprintf("Search(%q)=%t", q, got), fmt.Errorf("kỳ vọng Search(%q) = %t, nhận %t", q, want, got)
			}
		}
		return fmt.Sprintf("khớp toàn bộ %d truy vấn trên %d từ", len(queries), len(words)), nil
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
		ans := executeWordDict(in.Ops, in.Args)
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
		got := executeWordDict(in.Ops, in.Args)
		return testkit.MustJSON(got), checkOpResults(got, want)
	})
}
