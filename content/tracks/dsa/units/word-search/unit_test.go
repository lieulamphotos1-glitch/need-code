package wordsearch

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {}

func cloneBoard(board [][]byte) [][]byte {
	cp := make([][]byte, len(board))
	for i := range board {
		cp[i] = slices.Clone(board[i])
	}
	return cp
}

func boardToDisplay(board [][]byte) [][]string {
	out := make([][]string, len(board))
	for r := range board {
		out[r] = make([]string, len(board[r]))
		for c := range board[r] {
			out[r][c] = string(board[r][c])
		}
	}
	return out
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func parseStringBoard(raw [][]string) ([][]byte, error) {
	if len(raw) < 1 || len(raw) > 10 {
		return nil, fmt.Errorf("số hàng của board phải nằm trong [1, 10], nhận %d", len(raw))
	}
	cols := len(raw[0])
	if cols < 1 || cols > 10 {
		return nil, fmt.Errorf("số cột của board phải nằm trong [1, 10], nhận %d", cols)
	}
	board := make([][]byte, len(raw))
	for r := range raw {
		if len(raw[r]) != cols {
			return nil, fmt.Errorf("hàng %d có %d cột, không khớp hàng đầu (%d cột)", r, len(raw[r]), cols)
		}
		board[r] = make([]byte, cols)
		for c, cell := range raw[r] {
			if len(cell) != 1 || !isASCIILetter(cell[0]) {
				return nil, fmt.Errorf("ô board[%d][%d] = %q phải là đúng 1 chữ cái ASCII (a-z, A-Z)", r, c, cell)
			}
			board[r][c] = cell[0]
		}
	}
	return board, nil
}

func checkExist(got, want bool) error {
	if got != want {
		return fmt.Errorf("kết quả không khớp: nhận %v, kỳ vọng %v", got, want)
	}
	return nil
}

func TestSample(t *testing.T) {
	sampleBoard := [][]byte{
		{'A', 'B', 'C', 'E'},
		{'S', 'F', 'C', 'S'},
		{'A', 'D', 'E', 'E'},
	}
	cases := []struct {
		id    string
		name  string
		board [][]byte
		word  string
		want  bool
	}{
		{"sample-1", "Ví dụ 1: tìm thấy ABCCED", sampleBoard, "ABCCED", true},
		{"sample-2", "Ví dụ 2: tìm thấy SEE", sampleBoard, "SEE", true},
		{"sample-3", "Ví dụ 3: ABCB không hợp lệ do lặp ô", sampleBoard, "ABCB", false},
	}
	for _, tc := range cases {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            "sample",
			InputDisplay:    fmt.Sprintf("board=%s, word=%q", testkit.MustJSON(boardToDisplay(tc.board)), tc.word),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := exist(cloneBoard(tc.board), tc.word)
			return testkit.MustJSON(got), checkExist(got, tc.want)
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
		word  string
		want  bool
	}{
		{
			"edge-single-match",
			"Lưới 1x1 khớp từ 1 ký tự",
			"edge",
			[][]byte{{'a'}},
			"a",
			true,
		},
		{
			"edge-single-miss",
			"Lưới 1x1 không khớp ký tự",
			"edge",
			[][]byte{{'a'}},
			"b",
			false,
		},
		{
			"edge-word-too-long",
			"Từ dài hơn tổng số ô trên lưới",
			"edge",
			[][]byte{{'A', 'B'}, {'C', 'D'}},
			"ABCDE",
			false,
		},
		{
			"edge-case-sensitive",
			"Phân biệt chữ hoa và chữ thường",
			"edge",
			[][]byte{{'a', 'b'}, {'c', 'd'}},
			"AB",
			false,
		},
		{
			"hidden-unmark-backtrack-aab",
			"Bắt buộc bỏ đánh dấu ô sau khi nhánh đầu thất bại (AAB)",
			"hidden",
			[][]byte{
				{'C', 'A', 'A'},
				{'A', 'A', 'A'},
				{'B', 'C', 'D'},
			},
			"AAB",
			true,
		},
		{
			"hidden-overlap-path",
			"Quay lui nhiều nhánh giao nhau (ABCESEEEFS)",
			"hidden",
			[][]byte{
				{'A', 'B', 'C', 'E'},
				{'S', 'F', 'E', 'S'},
				{'A', 'D', 'E', 'E'},
			},
			"ABCESEEEFS",
			true,
		},
		{
			"hidden-full-board-snake",
			"Đi qua trọn vẹn mọi ô trên lưới 3x3 dạng rắn",
			"hidden",
			[][]byte{
				{'A', 'B', 'C'},
				{'F', 'E', 'D'},
				{'G', 'H', 'I'},
			},
			"ABCDEFGHI",
			true,
		},
		{
			"hidden-no-reuse-center",
			"Không được đi lại ô trung tâm dù có đường xoay vòng",
			"hidden",
			[][]byte{
				{'A', 'B', 'A'},
				{'B', 'C', 'B'},
				{'A', 'B', 'A'},
			},
			"ABCBABC",
			false,
		},
		{
			"hidden-prune-all-same",
			"Lưới nhiều ký tự giống nhau nhưng thiếu ký tự cuối",
			"hidden",
			[][]byte{
				{'A', 'A', 'A', 'A'},
				{'A', 'A', 'A', 'A'},
				{'A', 'A', 'A', 'A'},
			},
			"AAAAAAAAAAB",
			false,
		},
	}
	for _, tc := range hidden {
		testkit.RunCase(t, testkit.CaseSpec{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			InputDisplay:    fmt.Sprintf("board=%s, word=%q", testkit.MustJSON(boardToDisplay(tc.board)), tc.word),
			ExpectedDisplay: testkit.MustJSON(tc.want),
		}, func() (string, error) {
			got := exist(cloneBoard(tc.board), tc.word)
			return testkit.MustJSON(got), checkExist(got, tc.want)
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
		Word  string     `json:"word"`
	}
	if err := testkit.CustomInputJSON(&in); err != nil {
		t.Fatalf("đầu vào tùy chỉnh không hợp lệ: %v", err)
	}
	board, err := parseStringBoard(in.Board)
	if err != nil {
		t.Fatalf("lưới board không hợp lệ: %v", err)
	}
	if len(in.Word) < 1 || len(in.Word) > 20 {
		t.Fatalf("độ dài word phải nằm trong [1, 20], nhận %d", len(in.Word))
	}
	for i := 0; i < len(in.Word); i++ {
		if !isASCIILetter(in.Word[i]) {
			t.Fatalf("word chứa ký tự không hợp lệ %q tại vị trí %d (chỉ chấp nhận a-z, A-Z)", in.Word[i], i)
		}
	}
	if os.Getenv("NEEDCODE_CUSTOM_ORACLE") == "1" {
		ans := exist(cloneBoard(board), in.Word)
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
		InputDisplay:    fmt.Sprintf("board=%s, word=%q", testkit.MustJSON(in.Board), in.Word),
		ExpectedDisplay: testkit.MustJSON(want),
	}, func() (string, error) {
		got := exist(cloneBoard(board), in.Word)
		return testkit.MustJSON(got), checkExist(got, want)
	})
}
