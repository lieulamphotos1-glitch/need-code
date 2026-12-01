//go:build !race

package wordsearchii

import (
	"slices"
	"testing"
	"time"

	"needcode/content/testkit"
)

func runPerf(t *testing.T) {
	// Bảng 12x12 gồm 136 ô 'a' và chuỗi 8 ký tự biên b..i ở hàng cuối (11, 4..11).
	// Từ điển gồm 4,096 từ dùng chung tiền tố "aaaaaa" + 4 ký tự thuộc {'b'..'i'}.
	// Trie chỉ duyệt tiền tố "aaaaaa" đúng 1 lần; brute force chạy DFS độc lập 4,096 lần sẽ TLE.
	const n = 12
	board := make([][]byte, n)
	for r := 0; r < n; r++ {
		board[r] = make([]byte, n)
		for c := 0; c < n; c++ {
			board[r][c] = 'a'
		}
	}
	sentinels := []byte{'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'}
	for i, ch := range sentinels {
		board[n-1][4+i] = ch
	}

	words := make([]string, 0, 8*8*8*8)
	buf := [10]byte{'a', 'a', 'a', 'a', 'a', 'a'}
	for _, c0 := range sentinels {
		buf[6] = c0
		for _, c1 := range sentinels {
			buf[7] = c1
			for _, c2 := range sentinels {
				buf[8] = c2
				for _, c3 := range sentinels {
					buf[9] = c3
					words = append(words, string(buf[:]))
				}
			}
		}
	}

	want := []string{
		"aaaaaabcde", "aaaaaacdef", "aaaaaadefg", "aaaaaaefgh", "aaaaaafghi",
		"aaaaaaedcb", "aaaaaafedc", "aaaaaagfed", "aaaaaahgfe", "aaaaaaihgf",
	}

	testkit.RunPerfCase(t, testkit.CaseSpec{
		ID:              "perf-12x12-shared-prefix",
		Name:            "Hiệu năng: bảng 12x12 với 4,096 từ chung tiền tố \"aaaaaa\"",
		Kind:            "perf",
		InputDisplay:    "board 12x12 (136 ô 'a' + 8 ký tự b..i ở hàng cuối), 4,096 từ độ dài 10",
		ExpectedDisplay: "10 từ hợp lệ trong <= 200ms",
	}, 200*time.Millisecond, func() error {
		got := findWords(cloneBoard(board), slices.Clone(words))
		return checkWordSearchII(got, want)
	})
}
