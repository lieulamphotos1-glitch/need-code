//go:build ignore

package wordsearchii

func findWords(board [][]byte, words []string) []string {
	rows := len(board)
	if rows == 0 || len(board[0]) == 0 || len(words) == 0 {
		return []string{}
	}
	cols := len(board[0])

	var match func(r, c int, word string, idx int) bool
	match = func(r, c int, word string, idx int) bool {
		if board[r][c] != word[idx] {
			return false
		}
		if idx == len(word)-1 {
			return true
		}
		ch := board[r][c]
		board[r][c] = '#'
		found := (r > 0 && board[r-1][c] != '#' && match(r-1, c, word, idx+1)) ||
			(r+1 < rows && board[r+1][c] != '#' && match(r+1, c, word, idx+1)) ||
			(c > 0 && board[r][c-1] != '#' && match(r, c-1, word, idx+1)) ||
			(c+1 < cols && board[r][c+1] != '#' && match(r, c+1, word, idx+1))
		board[r][c] = ch
		return found
	}

	exists := func(word string) bool {
		if len(word) == 0 {
			return false
		}
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if board[r][c] == word[0] && match(r, c, word, 0) {
					return true
				}
			}
		}
		return false
	}

	seen := make(map[string]bool, len(words))
	res := make([]string, 0)
	for _, w := range words {
		if seen[w] {
			continue
		}
		seen[w] = true
		if exists(w) {
			res = append(res, w)
		}
	}
	return res
}
