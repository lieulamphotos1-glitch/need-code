package wordsearchii

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func cloneBoard(board [][]byte) [][]byte {
	cp := make([][]byte, len(board))
	for i := range board {
		cp[i] = slices.Clone(board[i])
	}
	return cp
}

func boardToStrings(board [][]byte) [][]string {
	out := make([][]string, len(board))
	for i := range board {
		out[i] = make([]string, len(board[i]))
		for j, b := range board[i] {
			out[i][j] = string(b)
		}
	}
	return out
}

func stringsToBoard(raw [][]string) ([][]byte, error) {
	if len(raw) < 1 || len(raw) > 12 {
		return nil, fmt.Errorf("số hàng của board phải nằm trong [1, 12], nhận %d", len(raw))
	}
	cols := len(raw[0])
	if cols < 1 || cols > 12 {
		return nil, fmt.Errorf("số cột của board phải nằm trong [1, 12], nhận %d", cols)
	}
	board := make([][]byte, len(raw))
	for r := range raw {
		if len(raw[r]) != cols {
			return nil, fmt.Errorf("hàng %d có %d cột, không khớp %d cột của hàng 0", r, len(raw[r]), cols)
		}
		board[r] = make([]byte, cols)
		for c, cell := range raw[r] {
			if len(cell) != 1 || cell[0] < 'a' || cell[0] > 'z' {
				return nil, fmt.Errorf("ô (%d,%d) có giá trị %q không hợp lệ (phải là đúng 1 chữ cái 'a'..'z')", r, c, cell)
			}
			board[r][c] = cell[0]
		}
	}
	return board, nil
}

func checkWordSearchII(got, want []string) error {
	seen := make(map[string]bool, len(got))
	for _, w := range got {
		if seen[w] {
			return fmt.Errorf("kết quả chứa từ bị trùng lặp %q trong %v", w, got)
		}
		seen[w] = true
	}
	if !testkit.EqualUnordered(got, want) {
		return fmt.Errorf("danh sách từ tìm được không khớp (không phân biệt thứ tự): nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	cases := []struct {
		id    string
		name  string
		board [][]byte
		words []string
		want  []string
	}{
		{
			id:   "sample-1",
			name: "Ví dụ 1: bảng 4x4 tìm được eat và oath",
			board: [][]byte{
				{'o', 'a', 'a', 'n'},
				{'e', 't', 'a', 'e'},
				{'i', 'h', 'k', 'r'},
				{'i', 'f', 'l', 'v'},
			},
			words: []string{"oath", "pea", "eat", "rain"},
			want:  []string{"eat", "oath"},
		},
		{
			id:   "sample-2",
			name: "Ví dụ 2: không được dùng lại ô đã đi qua",
			board: [][]byte{
				{'a', 'b'},
				{'c', 'd'},
			},
			words: []string{"abcb"},
			want:  []string{},
		},
	}

	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("board=%s, words=%s", testkit.MustJSON(boardToStrings(tc.board)), testkit.MustJSON(tc.words)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findWords(cloneBoard(tc.board), slices.Clone(tc.words))
			return testkit.MustJSON(got), checkWordSearchII(got, tc.want)
		})
	}
}

func TestAll(t *testing.T) {
	TestSample(t)

	hidden := []struct {
		id    string
		name  string
		kind  string
		board [][]byte
		words []string
		want  []string
	}{
		{
			id:   "edge-duplicate-paths",
			name: "Từ đi được qua nhiều đường khác nhau chỉ xuất hiện đúng 1 lần",
			kind: "edge",
			board: [][]byte{
				{'a', 'a'},
				{'a', 'a'},
			},
			words: []string{"a", "aa", "aaa", "aaaa", "aaaaa"},
			want:  []string{"a", "aa", "aaa", "aaaa"},
		},
		{
			id:   "edge-prefix-and-extension",
			name: "Từ ngắn là tiền tố của từ dài hơn trên cùng nhánh không bị bỏ sót",
			kind: "edge",
			board: [][]byte{
				{'a', 'p', 'p', 'l', 'e'},
			},
			words: []string{"a", "ap", "app", "appl", "apple", "apples"},
			want:  []string{"a", "ap", "app", "appl", "apple"},
		},
		{
			id:   "edge-single-cell",
			name: "Bảng 1x1 với chữ cái biên 'z'",
			kind: "edge",
			board: [][]byte{
				{'z'},
			},
			words: []string{"z", "zz", "a"},
			want:  []string{"z"},
		},
		{
			id:   "edge-no-reuse-cycle",
			name: "Chặn quay vòng lại ô cũ nhưng vẫn tìm được đường vòng hợp lệ",
			kind: "edge",
			board: [][]byte{
				{'a', 'b', 'c'},
				{'d', 'e', 'f'},
			},
			words: []string{"aba", "abed", "abeda", "cfeba", "adbec"},
			want:  []string{"abed", "cfeba"},
		},
		{
			id:   "hidden-branching-trie",
			name: "Bảng 4x4 nhiều nhánh rẽ chung tiền tố và uốn lượn",
			kind: "hidden",
			board: [][]byte{
				{'c', 'a', 't', 's'},
				{'o', 'r', 'd', 'e'},
				{'d', 'e', 'a', 'r'},
				{'g', 'o', 'd', 's'},
			},
			words: []string{"cat", "cats", "car", "card", "care", "cared", "cart", "dear", "god", "gods", "dog", "ear", "ears", "rate"},
			want:  []string{"cat", "cats", "car", "card", "care", "cared", "dear", "god", "gods", "dog", "ear", "ears"},
		},
		{
			id:   "hidden-overlapping-starts",
			name: "Hai ô khởi đầu giống nhau với nhánh thành công nằm ở ô sau",
			kind: "hidden",
			board: [][]byte{
				{'o', 'a', 'b', 'n'},
				{'o', 't', 'a', 'e'},
				{'a', 'h', 'k', 'r'},
				{'a', 'f', 'l', 'v'},
			},
			words: []string{"oa", "oaa", "oabn", "oat", "oath", "aa", "aaa"},
			want:  []string{"oa", "oaa", "oabn", "oat", "oath", "aa"},
		},
	}

	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("board=%s, words=%s", testkit.MustJSON(boardToStrings(tc.board)), testkit.MustJSON(tc.words)),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := findWords(cloneBoard(tc.board), slices.Clone(tc.words))
			return testkit.MustJSON(got), checkWordSearchII(got, tc.want)
		})
	}

	runPerf(t)
}

func TestCustom(t *testing.T) {
	if os.Getenv("NEEDCODE_CUSTOM_INPUT_FILE") == "" {
		t.Skip("chỉ chạy khi có NEEDCODE_CUSTOM_INPUT_FILE")
	}
	var in struct {
		Board [][]string `json:"board"`
		Words []string   `json:"words"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	board, err := stringsToBoard(in.Board)
	if err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	if len(in.Words) < 1 || len(in.Words) > 30000 {
		t.Fatalf("số lượng words phải nằm trong [1, 30000], nhận %d", len(in.Words))
	}
	for i, w := range in.Words {
		if len(w) < 1 || len(w) > 12 {
			t.Fatalf("words[%d]=%q có độ dài không hợp lệ (cần trong [1, 12])", i, w)
		}
		for j := 0; j < len(w); j++ {
			if w[j] < 'a' || w[j] > 'z' {
				t.Fatalf("words[%d]=%q chỉ được chứa chữ cái thường 'a'..'z'", i, w)
			}
		}
	}

	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := findWords(cloneBoard(board), slices.Clone(in.Words))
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
		InputDisplay:    fmt.Sprintf("board=%s, words=%s", testkit.MustJSON(in.Board), testkit.MustJSON(in.Words)),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := findWords(cloneBoard(board), slices.Clone(in.Words))
		return testkit.MustJSON(got), checkWordSearchII(got, want)
	})
}
